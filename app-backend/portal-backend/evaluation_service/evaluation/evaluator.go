package evaluation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/openai"
	"github.com/apadlab/portal-backend/utils"
	oaiclient "github.com/sashabaranov/go-openai"
)

type Evaluator struct {
	openaiClient *oaiclient.Client
}

func NewEvaluator() *Evaluator {
	return &Evaluator{
		openaiClient: openai.GetClient(),
	}
}

func (e *Evaluator) IsAvailable() bool {
	return e.openaiClient != nil && openai.IsAvailable()
}

type EvaluationResult struct {
	Criteria []CriterionScore `json:"criteria"`
	Summary  string           `json:"summary"`
	// MissingCriteriaNames contains criteria names that were expected but not present in the model response.
	MissingCriteriaNames []string `json:"-"`
}

type Criterion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type CriterionScore struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Score  float64 `json:"score"`
	Reason string  `json:"reason"`
}

type TranscriptData struct {
	ConversationText string                 `json:"text_format"`
	Problem          map[string]interface{} `json:"problem"`
	FinalCode        string                 `json:"final_code,omitempty"`
	CodeLanguage     string                 `json:"code_language,omitempty"`
}

type CriterionHistoryEntry struct {
	RawScore            float64 `json:"raw_score"`
	NormalizedScore0To5 float64 `json:"normalized_score_0_to_5"`
	Reason              string  `json:"reason"`
	ReferenceLog        string  `json:"reference_log,omitempty"`
}

type CriterionHistory struct {
	ID          string                  `json:"id"`
	Name        string                  `json:"name"`
	Description string                  `json:"description,omitempty"`
	Entries     []CriterionHistoryEntry `json:"entries"`
}

func (e *Evaluator) Evaluate(ctx context.Context, transcriptData *TranscriptData, criteria []Criterion) (*EvaluationResult, error) {
	if !e.IsAvailable() {
		return nil, fmt.Errorf("OpenAI client not available")
	}

	conversationText := transcriptData.ConversationText
	if conversationText == "" {
		return nil, fmt.Errorf("no conversation text found in transcript")
	}

	problemData := transcriptData.Problem
	problemTitle := getStringValue(problemData, "title", "Unknown")
	problemDescription := getStringValue(problemData, "description", "")
	problemDifficulty := getStringValue(problemData, "difficulty", "")
	problemConstraints := getStringValue(problemData, "constraints", "")
	finalCode := transcriptData.FinalCode
	codeLanguage := transcriptData.CodeLanguage
	if codeLanguage == "" {
		codeLanguage = "python"
	}

	systemPrompt, userPrompt := buildTranscriptEvaluationPrompts(
		TranscriptEvaluationPromptInput{
			ConversationText:   conversationText,
			ProblemTitle:       problemTitle,
			ProblemDescription: problemDescription,
			ProblemDifficulty:  problemDifficulty,
			ProblemConstraints: problemConstraints,
			FinalCode:          finalCode,
			CodeLanguage:       codeLanguage,
			Criteria:           criteria,
		},
	)
	return e.evaluateWithPrompt(ctx, systemPrompt, userPrompt, criteria)
}

func (e *Evaluator) EvaluateFromCriterionHistory(
	ctx context.Context,
	history []CriterionHistory,
	criteria []Criterion,
) (*EvaluationResult, error) {
	// LLM-based final evaluation from AgentV2 criterion history.
	//
	// This path is used when AgentV2 already produced turn-level rubric evidence.
	// Instead of collapsing history with fixed rules only, we let the evaluator
	// model synthesize all historical signals into:
	// - one final score/reason per configured criterion (0..5),
	// - one overall summary.
	//
	// Prompt contract remains identical to transcript evaluation output shape.
	if !e.IsAvailable() {
		return nil, fmt.Errorf("OpenAI client not available")
	}
	if len(criteria) == 0 {
		return nil, fmt.Errorf("no criteria provided for history evaluation")
	}
	if len(history) == 0 {
		return nil, fmt.Errorf("no criterion history provided")
	}

	historyJSON, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal criterion history: %w", err)
	}

	systemPrompt, userPrompt := buildHistoryEvaluationPrompts(
		HistoryEvaluationPromptInput{
			Criteria:    criteria,
			HistoryJSON: string(historyJSON),
		},
	)
	result, err := e.evaluateWithPrompt(ctx, systemPrompt, userPrompt, criteria)
	if err != nil {
		return nil, err
	}

	// Hard rule: a criterion with zero evidence entries should never receive a
	// mid/neutral score from model speculation. Force low-confidence baseline.
	applyNoEvidenceBaseline(history, result)
	return result, nil
}

func (e *Evaluator) evaluateWithPrompt(
	ctx context.Context,
	systemPrompt string,
	userPrompt string,
	criteria []Criterion,
) (*EvaluationResult, error) {
	req := oaiclient.ChatCompletionRequest{
		Model: "gpt-4o",
		Messages: []oaiclient.ChatCompletionMessage{
			{
				Role:    oaiclient.ChatMessageRoleSystem,
				Content: systemPrompt,
			},
			{
				Role:    oaiclient.ChatMessageRoleUser,
				Content: userPrompt,
			},
		},
		Temperature:      0.3,
		MaxTokens:        4000,
		TopP:             1,
		FrequencyPenalty: 0,
		PresencePenalty:  0,
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	resp, err := e.openaiClient.CreateChatCompletion(ctx, req)
	if err != nil {
		log4v.WithError(err).Error("Failed to create chat completion")
		return nil, fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("empty response from OpenAI")
	}

	content := resp.Choices[0].Message.Content
	if content == "" {
		return nil, fmt.Errorf("empty content in OpenAI response")
	}

	return parseEvaluationResultContent(content, criteria)
}

func parseEvaluationResultContent(content string, criteria []Criterion) (*EvaluationResult, error) {
	// Extract content from <result> tags (CoT output)
	resultContent := extractResultContent(content)
	if resultContent == "" {
		log4v.WithField("content", content).Warn("No <result> tag found, trying to parse entire content as JSON")
		resultContent = content
	}

	log4v.WithField("resultContent", resultContent).Debug("Extracted result content for parsing")

	var result struct {
		Criteria []struct {
			Name   string  `json:"name"`
			Score  float64 `json:"score"`
			Reason string  `json:"reason"`
		} `json:"criteria"`
		Summary string `json:"summary"`
	}

	if err := json.Unmarshal([]byte(resultContent), &result); err != nil {
		log4v.WithError(err).WithField("content", resultContent).Error("Failed to parse OpenAI response as JSON")
		return nil, fmt.Errorf("failed to parse OpenAI response: %w", err)
	}

	byName := make(map[string]CriterionScore, len(result.Criteria))
	for _, item := range result.Criteria {
		name := strings.TrimSpace(item.Name)
		if name == "" {
			continue
		}
		score := utils.ClampFloat64(item.Score, 0, 5)
		reason := strings.TrimSpace(item.Reason)
		if reason == "" {
			reason = "No reason provided."
		}
		key := normalizeCriterionName(name)
		byName[key] = CriterionScore{
			Name:   name,
			Score:  score,
			Reason: reason,
		}
	}

	out := make([]CriterionScore, 0, len(criteria))
	missing := make([]string, 0)
	for _, c := range criteria {
		if c.ID == "" {
			continue
		}
		if item, ok := byName[normalizeCriterionName(c.Name)]; ok {
			out = append(out, CriterionScore{
				ID:     c.ID,
				Name:   c.Name,
				Score:  item.Score,
				Reason: item.Reason,
			})
		} else {
			missing = append(missing, c.Name)
			out = append(out, CriterionScore{
				ID:     c.ID,
				Name:   c.Name,
				Score:  0,
				Reason: "No evaluation provided.",
			})
		}
	}

	if len(missing) > 0 {
		log4v.WithField("missing_criteria", missing).Warn("Some criteria were missing from LLM response")
		return nil, fmt.Errorf("LLM response missing criteria: %s", strings.Join(missing, ", "))
	}

	summary := strings.TrimSpace(result.Summary)
	if summary == "" {
		summary = "No summary provided."
	}

	return &EvaluationResult{
		Criteria:             out,
		Summary:              summary,
		MissingCriteriaNames: missing,
	}, nil
}

func normalizeCriterionName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	fields := strings.Fields(name)
	return strings.ToLower(strings.Join(fields, " "))
}

func applyNoEvidenceBaseline(history []CriterionHistory, result *EvaluationResult) {
	if result == nil || len(result.Criteria) == 0 || len(history) == 0 {
		return
	}

	noEvidence := make(map[string]struct{}, len(history))
	for _, h := range history {
		if len(h.Entries) == 0 {
			noEvidence[normalizeCriterionName(h.Name)] = struct{}{}
		}
	}
	if len(noEvidence) == 0 {
		return
	}

	for idx := range result.Criteria {
		key := normalizeCriterionName(result.Criteria[idx].Name)
		if _, ok := noEvidence[key]; !ok {
			continue
		}
		result.Criteria[idx].Score = 1.0
		if strings.TrimSpace(result.Criteria[idx].Reason) == "" ||
			strings.EqualFold(strings.TrimSpace(result.Criteria[idx].Reason), "No reason provided.") {
			result.Criteria[idx].Reason = "No evaluated interview evidence was captured for this criterion; assigned baseline 1.0/5.0."
		}
	}
}

func getStringValue(m map[string]interface{}, key, defaultValue string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}

func extractResultContent(content string) string {
	// Look for <result>...</result> tags (case-insensitive)
	contentLower := strings.ToLower(content)
	startTag := "<result>"
	endTag := "</result>"

	// Find opening tag (case-insensitive)
	startIdx := -1
	for i := 0; i <= len(contentLower)-len(startTag); i++ {
		if contentLower[i:i+len(startTag)] == startTag {
			startIdx = i + len(startTag)
			break
		}
	}

	if startIdx == -1 {
		return ""
	}

	// Find closing tag (case-insensitive)
	endIdx := -1
	for i := startIdx; i <= len(contentLower)-len(endTag); i++ {
		if contentLower[i:i+len(endTag)] == endTag {
			endIdx = i
			break
		}
	}

	if endIdx == -1 {
		return ""
	}

	// Extract from original content (preserve case)
	result := content[startIdx:endIdx]
	// Trim whitespace
	result = strings.TrimSpace(result)

	return result
}
