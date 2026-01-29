package evaluation

import (
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/testtemplate"
)

func ComputeOverallScore(criteria []CriterionScore) float64 {
	if len(criteria) == 0 {
		return 0
	}
	total := 0.0
	count := 0.0
	for _, c := range criteria {
		total += c.Score
		count++
	}
	if count == 0 {
		return 0
	}
	return total / count
}

func BuildEvaluationCriteria(test *testtemplate.TestTemplate, cfg *testconfig.TestConfig) []Criterion {
	if cfg == nil || len(cfg.ScoringCriteria) == 0 {
		return nil
	}

	selected := map[primitive.ObjectID]bool{}
	for _, id := range test.ScoringCriteriaIDs {
		selected[id] = true
	}

	criteria := make([]Criterion, 0, len(cfg.ScoringCriteria))
	for _, option := range cfg.ScoringCriteria {
		if len(selected) == 0 || selected[option.ID] {
			criteria = append(criteria, Criterion{
				ID:          option.ID.Hex(),
				Name:        option.Name,
				Description: option.Description,
			})
		}
	}

	return criteria
}
