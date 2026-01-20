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
	Metrics EvaluationMetrics `json:"metrics"`
	Summary string            `json:"summary"`
}

type EvaluationMetrics struct {
	ProblemUnderstanding       float64 `json:"problem_understanding"`
	CodeQuality                float64 `json:"code_quality"`
	Communication              float64 `json:"communication"`
	ProblemSolving             float64 `json:"problem_solving"`
	TechnicalKnowledge         float64 `json:"technical_knowledge"`
	ProblemUnderstandingReason string  `json:"problem_understanding_reason,omitempty"`
	CodeQualityReason          string  `json:"code_quality_reason,omitempty"`
	CommunicationReason        string  `json:"communication_reason,omitempty"`
	ProblemSolvingReason       string  `json:"problem_solving_reason,omitempty"`
	TechnicalKnowledgeReason   string  `json:"technical_knowledge_reason,omitempty"`
}

type TranscriptData struct {
	ConversationText string                 `json:"text_format"`
	Problem          map[string]interface{} `json:"problem"`
	FinalCode        string                 `json:"final_code,omitempty"`
	CodeLanguage     string                 `json:"code_language,omitempty"`
}

func (e *Evaluator) Evaluate(ctx context.Context, transcriptData *TranscriptData) (*EvaluationResult, error) {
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

	prompt := e.buildEvaluationPrompt(conversationText, problemTitle, problemDescription, problemDifficulty, problemConstraints, finalCode, codeLanguage)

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
		ProblemUnderstanding       float64 `json:"problem_understanding"`
		CodeQuality                float64 `json:"code_quality"`
		Communication              float64 `json:"communication"`
		ProblemSolving             float64 `json:"problem_solving"`
		TechnicalKnowledge         float64 `json:"technical_knowledge"`
		ProblemUnderstandingReason string  `json:"problem_understanding_reason"`
		CodeQualityReason          string  `json:"code_quality_reason"`
		CommunicationReason        string  `json:"communication_reason"`
		ProblemSolvingReason       string  `json:"problem_solving_reason"`
		TechnicalKnowledgeReason   string  `json:"technical_knowledge_reason"`
		Summary                    string  `json:"summary"`
	}

	if err := json.Unmarshal([]byte(resultContent), &result); err != nil {
		log4v.WithError(err).WithField("content", resultContent).Error("Failed to parse OpenAI response as JSON")
		return nil, fmt.Errorf("failed to parse OpenAI response: %w", err)
	}

	// Validate that reason fields are present
	missingReasons := []string{}
	if result.ProblemUnderstandingReason == "" {
		missingReasons = append(missingReasons, "problem_understanding_reason")
	}
	if result.CodeQualityReason == "" {
		missingReasons = append(missingReasons, "code_quality_reason")
	}
	if result.CommunicationReason == "" {
		missingReasons = append(missingReasons, "communication_reason")
	}
	if result.ProblemSolvingReason == "" {
		missingReasons = append(missingReasons, "problem_solving_reason")
	}
	if result.TechnicalKnowledgeReason == "" {
		missingReasons = append(missingReasons, "technical_knowledge_reason")
	}

	if len(missingReasons) > 0 {
		log4v.WithField("missing_reasons", missingReasons).Warn("Some reason fields are missing from LLM response")
	}

	log4v.WithFields(map[string]interface{}{
		"problem_understanding_reason": result.ProblemUnderstandingReason,
		"code_quality_reason":          result.CodeQualityReason,
		"communication_reason":         result.CommunicationReason,
		"problem_solving_reason":       result.ProblemSolvingReason,
		"technical_knowledge_reason":   result.TechnicalKnowledgeReason,
	}).Debug("Parsed evaluation result with reasons")

	return &EvaluationResult{
		Metrics: EvaluationMetrics{
			ProblemUnderstanding:       clamp(result.ProblemUnderstanding, 0, 5),
			CodeQuality:                clamp(result.CodeQuality, 0, 5),
			Communication:              clamp(result.Communication, 0, 5),
			ProblemSolving:             clamp(result.ProblemSolving, 0, 5),
			TechnicalKnowledge:         clamp(result.TechnicalKnowledge, 0, 5),
			ProblemUnderstandingReason: result.ProblemUnderstandingReason,
			CodeQualityReason:          result.CodeQualityReason,
			CommunicationReason:        result.CommunicationReason,
			ProblemSolvingReason:       result.ProblemSolvingReason,
			TechnicalKnowledgeReason:   result.TechnicalKnowledgeReason,
		},
		Summary: result.Summary,
	}, nil
}

func (e *Evaluator) buildEvaluationPrompt(conversationText, problemTitle, problemDescription, problemDifficulty, problemConstraints, finalCode, codeLanguage string) string {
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
- Analyze each metric systematically:
  1. **Problem Understanding**: Did they ask clarifying questions? Did they identify key requirements and constraints? Did they understand the problem correctly?
  2. **Code Quality**: How clean, readable, and well-structured was their code? Did they follow best practices? Is the code maintainable? Analyze the actual submitted code if provided.
  3. **Communication**: How clearly did they communicate? Did they explain their approach well? Were they collaborative?
  4. **Problem Solving**: How effective was their approach? Did they break down the problem logically? Did they consider edge cases? Did their solution handle constraints properly?
  5. **Technical Knowledge**: Did they demonstrate understanding of algorithms, data structures, and language features? Was their code implementation technically sound?
- For each metric, identify specific evidence from the transcript and code (if provided)
- Determine appropriate ratings (0.0 to 5.0) based on evidence
- Formulate brief, to-the-point reasons for each rating

Then, provide your final evaluation in <result> tags as a JSON object with this EXACT structure (ALL fields are REQUIRED):
{
    "problem_understanding": <float 0-5>,
    "code_quality": <float 0-5>,
    "communication": <float 0-5>,
    "problem_solving": <float 0-5>,
    "technical_knowledge": <float 0-5>,
    "problem_understanding_reason": "<brief reason for the rating, 1-2 sentences>",
    "code_quality_reason": "<brief reason for the rating, 1-2 sentences>",
    "communication_reason": "<brief reason for the rating, 1-2 sentences>",
    "problem_solving_reason": "<brief reason for the rating, 1-2 sentences>",
    "technical_knowledge_reason": "<brief reason for the rating, 1-2 sentences>",
    "summary": "<brief summary of the evaluation, 2-3 sentences>"
}

CRITICAL: You MUST include ALL fields including all reason fields. Each reason field must contain a brief explanation (1-2 sentences) for why that specific rating was given. Do not omit any fields.

Be thorough and fair in your evaluation. Consider the entire conversation, not just isolated moments. When evaluating code quality, analyze the actual submitted code provided above.`,
		problemTitle,
		problemDifficulty,
		descPreview,
		constraintsSection,
		conversationText,
		codeSection,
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
