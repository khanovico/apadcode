package problem

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"

	"github.com/apadlab/portal-backend/pkg/mongo"
)

func GetCollection() *mongodriver.Collection {
	return mongo.GetDatabase().Collection(CollectionName)
}

func Create(ctx context.Context, p *Problem) (*primitive.ObjectID, error) {
	if p.ID.IsZero() {
		p.ID = primitive.NewObjectID()
	}

	collection := GetCollection()
	result, err := collection.InsertOne(ctx, p)
	if err != nil {
		return nil, err
	}

	id := result.InsertedID.(primitive.ObjectID)
	return &id, nil
}

func GetByID(ctx context.Context, id primitive.ObjectID) (*Problem, error) {
	var problem Problem
	collection := GetCollection()
	err := collection.FindOne(ctx, bson.M{FieldID: id}).Decode(&problem)
	if err != nil {
		return nil, err
	}
	return &problem, nil
}

func GetAll(ctx context.Context) ([]Problem, error) {
	var problems []Problem
	collection := GetCollection()
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err := cursor.All(ctx, &problems); err != nil {
		return nil, err
	}
	return problems, nil
}

func Update(ctx context.Context, id primitive.ObjectID, p *Problem) error {
	collection := GetCollection()
	_, err := collection.UpdateOne(
		ctx,
		bson.M{FieldID: id},
		bson.M{"$set": p},
	)
	return err
}

func Delete(ctx context.Context, id primitive.ObjectID) error {
	collection := GetCollection()
	_, err := collection.DeleteOne(ctx, bson.M{FieldID: id})
	return err
}

func GetCodeByLanguage(p *Problem, language string) (string, bool) {
	for _, langData := range p.Languages {
		if langData.Language == language {
			return langData.Code, true
		}
	}
	return "", false
}

func GetTestCasesByLanguage(p *Problem, language string) ([]TestCase, bool) {
	for _, langData := range p.Languages {
		if langData.Language == language {
			return langData.TestCases, true
		}
	}
	return nil, false
}

func GetRandom(ctx context.Context) (*Problem, error) {
	collection := GetCollection()
	
	pipeline := []bson.M{
		{"$sample": bson.M{"size": 1}},
	}
	
	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	
	if !cursor.Next(ctx) {
		return nil, mongodriver.ErrNoDocuments
	}
	
	var problem Problem
	if err := cursor.Decode(&problem); err != nil {
		return nil, err
	}
	
	return &problem, nil
}

