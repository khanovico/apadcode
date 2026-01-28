package evaluation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/openai"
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

	prompt := e.buildEvaluationPrompt(conversationText, problemTitle, problemDescription, problemDifficulty, problemConstraints, finalCode, codeLanguage, criteria)

	req := oaiclient.ChatCompletionRequest{
		Model: "gpt-4o",
		Messages: []oaiclient.ChatCompletionMessage{
			{
				Role: oaiclient.ChatMessageRoleSystem,
				Content: "You are an expert technical interviewer evaluator. " +
					"Analyze interview transcripts and provide detailed evaluations with metrics using Chain of Thought reasoning. " +
					"Use <think> tags for your step-by-step analysis and <result> tags for the final JSON output. " +
					"You MUST include all required fields in the JSON output, including all reason fields for each metric.",
			},
			{
				Role:    oaiclient.ChatMessageRoleUser,
				Content: prompt,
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
		score := clamp(item.Score, 0, 5)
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
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("LLM response missing criteria: %s", strings.Join(missing, ", "))
	}

	summary := strings.TrimSpace(result.Summary)
	if summary == "" {
		summary = "No summary provided."
	}

	return &EvaluationResult{
		Criteria:              out,
		Summary:               summary,
		MissingCriteriaNames:  missing,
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

func (e *Evaluator) buildEvaluationPrompt(conversationText, problemTitle, problemDescription, problemDifficulty, problemConstraints, finalCode, codeLanguage string, criteria []Criterion) string {
	descPreview := problemDescription
	if len(descPreview) > 500 {
		descPreview = descPreview[:500] + "..."
	}

	constraintsSection := ""
	if problemConstraints != "" {
		constraintsPreview := problemConstraints
		if len(constraintsPreview) > 500 {
			constraintsPreview = constraintsPreview[:500] + "..."
		}
		constraintsSection = fmt.Sprintf("- Constraints: %s\n", constraintsPreview)
	}

	codeSection := ""
	if finalCode != "" && finalCode != " " {
		codePreview := finalCode
		if len(codePreview) > 2000 {
			codePreview = codePreview[:2000] + "\n... (code truncated)"
		}
		codeSection = fmt.Sprintf("\nFinal Submitted Code (%s):\n```%s\n%s\n```\n", codeLanguage, codeLanguage, codePreview)
	}

	criteriaLines := "None"
	if len(criteria) > 0 {
		lines := make([]string, 0, len(criteria))
		for _, c := range criteria {
			desc := strings.TrimSpace(c.Description)
			if desc == "" {
				desc = "No description provided."
			}
			lines = append(lines, fmt.Sprintf("- %s: %s", c.Name, desc))
		}
		criteriaLines = strings.Join(lines, "\n")
	}

	return fmt.Sprintf(`Analyze the following coding interview transcript and evaluate the candidate's performance.

Problem Information:
- Title: %s
- Difficulty: %s
- Description: %s
%s
Interview Transcript:
%s%s

Use Chain of Thought reasoning to evaluate the candidate step by step.

First, think through your analysis in <think> tags:
- Review the entire conversation and identify key moments
- If final code is provided, analyze it thoroughly for code quality, correctness, and adherence to constraints
- Evaluate ONLY the scoring criteria listed below. For each criterion, identify evidence and assign a score from 0.0 to 5.0, then provide a brief reason.

Scoring Criteria (use these exact names):
%s

Then, provide your final evaluation in <result> tags as a JSON object with this EXACT structure (ALL fields are REQUIRED):
{
    "criteria": [
      {
        "name": "<criteria name from the list above>",
        "score": <float 0-5>,
        "reason": "<brief reason for the rating, 1-2 sentences>"
      }
    ],
    "summary": "<brief summary of the evaluation, 2-3 sentences>"
}

CRITICAL: You MUST include an entry in "criteria" for EVERY criteria name listed above. Use the exact names. Each reason field must contain a brief explanation (1-2 sentences) for why that specific rating was given. Do not omit any fields.

Be thorough and fair in your evaluation. Consider the entire conversation, not just isolated moments. When evaluating code quality, analyze the actual submitted code provided above.`,
		problemTitle,
		problemDifficulty,
		descPreview,
		constraintsSection,
		conversationText,
		codeSection,
		criteriaLines,
	)
}

func getStringValue(m map[string]interface{}, key, defaultValue string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return defaultValue
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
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
