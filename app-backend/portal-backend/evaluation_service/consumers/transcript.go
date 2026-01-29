package consumers

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apadlab/portal-backend/evaluation_service/evaluation"
)

type transcriptPayload struct {
	TextFormat   string                 `json:"text_format"`
	Problem      map[string]interface{} `json:"problem"`
	FinalCode    string                 `json:"final_code"`
	CodeLanguage string                 `json:"code_language"`
}

func parseTranscript(raw []byte) (*evaluation.TranscriptData, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty transcript payload")
	}

	var payload transcriptPayload
	if err := json.Unmarshal(raw, &payload); err == nil {
		if strings.TrimSpace(payload.TextFormat) != "" {
			return &evaluation.TranscriptData{
				ConversationText: payload.TextFormat,
				Problem:          payload.Problem,
				FinalCode:        payload.FinalCode,
				CodeLanguage:     payload.CodeLanguage,
			}, nil
		}
	}

	var rawMap map[string]interface{}
	if err := json.Unmarshal(raw, &rawMap); err == nil {
		text := firstString(rawMap, "text_format", "transcript", "text", "conversation", "conversationText", "content")
		if text == "" {
			if inner, ok := rawMap["data"].(map[string]interface{}); ok {
				text = firstString(inner, "text_format", "transcript", "text", "conversation", "conversationText", "content")
			}
		}
		if text != "" {
			return &evaluation.TranscriptData{
				ConversationText: text,
				Problem:          asStringMap(rawMap["problem"]),
				FinalCode:        firstString(rawMap, "final_code", "finalCode", "code", "final_code_text"),
				CodeLanguage:     firstString(rawMap, "code_language", "codeLanguage", "language"),
			}, nil
		}
	}

	var rawText string
	if err := json.Unmarshal(raw, &rawText); err == nil && strings.TrimSpace(rawText) != "" {
		return &evaluation.TranscriptData{
			ConversationText: rawText,
		}, nil
	}

	text := strings.TrimSpace(string(raw))
	if text != "" {
		return &evaluation.TranscriptData{
			ConversationText: text,
		}, nil
	}

	return nil, fmt.Errorf("transcript missing conversation text")
}

func firstString(m map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if val, ok := m[key]; ok {
			if str, ok := val.(string); ok {
				if strings.TrimSpace(str) != "" {
					return str
				}
			}
		}
	}
	return ""
}

func asStringMap(v interface{}) map[string]interface{} {
	if v == nil {
		return nil
	}
	if m, ok := v.(map[string]interface{}); ok {
		return m
	}
	return nil
}
