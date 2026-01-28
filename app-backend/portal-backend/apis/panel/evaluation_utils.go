package panel

import (
	"reflect"
	"strings"

	"github.com/apadlab/portal-backend/pkg/evaluation"
	"github.com/apadlab/portal-backend/utils"
)

func mergeCriteriaWithScores(criteria []evaluation.Criterion, scores []evaluation.CriterionScore) []EvaluationCriterion {
	byID := make(map[string]evaluation.CriterionScore, len(scores))
	for _, score := range scores {
		byID[score.ID] = score
	}

	out := make([]EvaluationCriterion, 0, len(criteria))
	for _, c := range criteria {
		score, ok := byID[c.ID]
		if !ok {
			score = evaluation.CriterionScore{
				ID:     c.ID,
				Name:   c.Name,
				Score:  0,
				Reason: "No evaluation provided.",
			}
		}
		name := score.Name
		if strings.TrimSpace(name) == "" {
			name = c.Name
		}
		reason := score.Reason
		if strings.TrimSpace(reason) == "" {
			reason = "No reason provided."
		}
		out = append(out, EvaluationCriterion{
			ID:          c.ID,
			Name:        name,
			Description: c.Description,
			Score:       score.Score,
			Reason:      reason,
		})
	}
	return out
}

func tryBuildEvaluationResponse(result map[string]interface{}) (EvaluationResponse, bool) {
	var resp EvaluationResponse
	rawCriteria, ok := result["criteria"]
	if !ok {
		return resp, false
	}

	rv := reflect.ValueOf(rawCriteria)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return resp, false
	}

	resp.Criteria = make([]EvaluationCriterion, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i).Interface()
		m, ok := asStringInterfaceMap(item)
		if !ok {
			continue
		}
		resp.Criteria = append(resp.Criteria, EvaluationCriterion{
			ID:          utils.ToString(m["id"]),
			Name:        utils.ToString(m["name"]),
			Description: utils.ToString(m["description"]),
			Score:       utils.ToFloat64(m["score"]),
			Reason:      utils.ToString(m["reason"]),
		})
	}

	resp.Summary = utils.ToString(result["summary"])
	resp.OverallScore = utils.ToFloat64(result["overall_score"])
	return resp, true
}

func asStringInterfaceMap(v interface{}) (map[string]interface{}, bool) {
	if m, ok := v.(map[string]interface{}); ok {
		return m, true
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Map {
		return nil, false
	}
	if rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}

	out := make(map[string]interface{}, rv.Len())
	iter := rv.MapRange()
	for iter.Next() {
		out[iter.Key().String()] = iter.Value().Interface()
	}
	return out, true
}
