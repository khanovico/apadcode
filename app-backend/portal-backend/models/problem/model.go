package problem

import "go.mongodb.org/mongo-driver/bson/primitive"

type Problem struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	Difficulty  string             `bson:"difficulty" json:"difficulty"`
	Constraints string             `bson:"constraints" json:"constraints"`
	Examples    []Example          `bson:"examples" json:"examples"`
	Languages   []LanguageData     `bson:"languages" json:"languages"`
}

type Example struct {
	Input       string `bson:"input" json:"input"`
	Output      string `bson:"output" json:"output"`
	Explanation string `bson:"explanation,omitempty" json:"explanation,omitempty"`
}

type LanguageData struct {
	Language string     `bson:"language" json:"language"`
	Code     string     `bson:"code" json:"code"`
	TestCases []TestCase `bson:"test_cases" json:"test_cases"`
}

type TestCase struct {
	Input    string `bson:"input" json:"input"`
	Expected string `bson:"expected" json:"expected"`
}
