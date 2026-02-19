package evaluation

import (
	"fmt"
	"strings"
)

const (
	transcriptEvaluationSystemPrompt = "You are an expert technical interviewer evaluator. " +
		"Analyze interview transcripts and provide detailed evaluations with metrics using Chain of Thought reasoning. " +
		"Use <think> tags for your step-by-step analysis and <result> tags for the final JSON output. " +
		"You MUST include all required fields in the JSON output, including all reason fields for each metric."

	historyEvaluationSystemPrompt = "You are an expert technical interviewer evaluator. " +
		"You are given structured criterion evaluation history across multiple turns. " +
		"Synthesize the full history into fair final criterion scores and reasons. " +
		"Use <think> tags for analysis and <result> tags for final JSON output."
)

type TranscriptEvaluationPromptInput struct {
	ConversationText   string
	ProblemTitle       string
	ProblemDescription string
	ProblemDifficulty  string
	ProblemConstraints string
	FinalCode          string
	CodeLanguage       string
	Criteria           []Criterion
}

type HistoryEvaluationPromptInput struct {
	Criteria    []Criterion
	HistoryJSON string
}

// buildTranscriptEvaluationPrompts returns both system and user prompts for
// transcript-driven evaluation.
//
// Keeping prompt construction in this dedicated module centralizes all prompt
// copy and formatting rules (truncation limits, criterion formatting, and JSON
// contract wording) in one place, so evaluator execution logic remains focused
// only on orchestration and parsing.
func buildTranscriptEvaluationPrompts(input TranscriptEvaluationPromptInput) (string, string) {
	descPreview := input.ProblemDescription
	if len(descPreview) > 500 {
		descPreview = descPreview[:500] + "..."
	}

	constraintsSection := ""
	if input.ProblemConstraints != "" {
		constraintsPreview := input.ProblemConstraints
		if len(constraintsPreview) > 500 {
			constraintsPreview = constraintsPreview[:500] + "..."
		}
		constraintsSection = fmt.Sprintf("- Constraints: %s\n", constraintsPreview)
	}

	codeSection := ""
	if strings.TrimSpace(input.FinalCode) != "" {
		codePreview := input.FinalCode
		if len(codePreview) > 2000 {
			codePreview = codePreview[:2000] + "\n... (code truncated)"
		}
		codeSection = fmt.Sprintf(
			"\nFinal Submitted Code (%s):\n```%s\n%s\n```\n",
			input.CodeLanguage,
			input.CodeLanguage,
			codePreview,
		)
	}

	userPrompt := fmt.Sprintf(`Analyze the following coding interview transcript and evaluate the candidate's performance.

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
		input.ProblemTitle,
		input.ProblemDifficulty,
		descPreview,
		constraintsSection,
		input.ConversationText,
		codeSection,
		formatCriteriaLines(input.Criteria),
	)
	return transcriptEvaluationSystemPrompt, userPrompt
}

// buildHistoryEvaluationPrompts returns both system and user prompts for
// interview-state-history-driven evaluation.
//
// The caller passes a pre-rendered JSON history payload so this layer remains
// responsible only for prompt wording and output contract consistency.
func buildHistoryEvaluationPrompts(input HistoryEvaluationPromptInput) (string, string) {
	userPrompt := fmt.Sprintf(`You are given criterion evaluation history gathered across multiple interviewer turns.

Each history entry includes:
- raw_score: original score emitted during a turn
- normalized_score_0_to_5: score normalized into 0..5
- reason: short turn-level reason
- reference_log: optional trace id

Use the full history to produce a fair final evaluation.

Scoring Criteria (use these exact names):
%s

Criterion History JSON:
%s

First, think through your synthesis in <think> tags:
- Review trend and consistency for each criterion.
- Resolve conflicting turn-level evidence using recency and evidence quality.
- Assign one final score from 0.0 to 5.0 per criterion.

Then provide your final answer in <result> tags as JSON with EXACT structure:
{
  "criteria": [
    {
      "name": "<criteria name from list above>",
      "score": <float 0-5>,
      "reason": "<final concise criterion explanation, 1-2 sentences>"
    }
  ],
  "summary": "<overall evaluation summary, 2-3 sentences>"
}

CRITICAL:
- Include every criterion exactly once.
- Use criterion names exactly as listed.
- If a criterion has zero entries, set its score to exactly 1.0 (do not use neutral 2.5).
- Do not output markdown outside <think>/<result> sections.`,
		formatCriteriaLines(input.Criteria),
		input.HistoryJSON,
	)
	return historyEvaluationSystemPrompt, userPrompt
}

func formatCriteriaLines(criteria []Criterion) string {
	if len(criteria) == 0 {
		return "None"
	}
	lines := make([]string, 0, len(criteria))
	for _, c := range criteria {
		desc := strings.TrimSpace(c.Description)
		if desc == "" {
			desc = "No description provided."
		}
		lines = append(lines, fmt.Sprintf("- %s: %s", c.Name, desc))
	}
	return strings.Join(lines, "\n")
}
