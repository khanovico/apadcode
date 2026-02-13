package testtemplate

import (
	"context"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const collection = "tests"

var terminalInviteStatuses = []string{
	candidateinvite.StatusFinished,
	candidateinvite.StatusFailed,
	candidateinvite.StatusCancelled,
}

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "updatedAt", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "trackId", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "name", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "problemIds", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, t *TestTemplate) error {
	now := time.Now().UTC()
	if t.Status == "" {
		t.Status = StatusDraft
	}
	t.CreatedAt = now
	t.UpdatedAt = now
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, t)
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			t.ID = id
		}
	}
	return err
}

func Update(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now().UTC()
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}, bson.M{"$set": update})
	return err
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*TestTemplate, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var t TestTemplate
	if err := coll.FindOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}).Decode(&t); err != nil {
		if err == mongodriver.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func GetDeleteGuard(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, int64, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"_id":         id,
			"workspaceId": workspaceID,
		}}},
		bson.D{{Key: "$limit", Value: 1}},
		bson.D{{Key: "$lookup", Value: bson.M{
			"from": "candidate_invites",
			"let": bson.M{
				"workspaceId": "$workspaceId",
				"testId":      "$_id",
			},
			"pipeline": mongodriver.Pipeline{
				bson.D{{Key: "$match", Value: bson.M{
					"status": bson.M{"$nin": terminalInviteStatuses},
					"$expr": bson.M{"$and": []interface{}{
						bson.M{"$eq": []interface{}{"$workspaceId", "$$workspaceId"}},
						bson.M{"$eq": []interface{}{"$testId", "$$testId"}},
					}},
				}}},
				bson.D{{Key: "$count", Value: "pendingCandidates"}},
			},
			"as": "pendingInviteStats",
		}}},
		bson.D{{Key: "$project", Value: bson.M{
			"pendingCandidates": bson.M{"$ifNull": []interface{}{
				bson.M{"$arrayElemAt": []interface{}{"$pendingInviteStats.pendingCandidates", 0}},
				0,
			}},
		}}},
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return false, 0, err
	}
	defer cur.Close(ctx)

	type deleteGuardDoc struct {
		PendingCandidates int64 `bson:"pendingCandidates"`
	}

	if !cur.Next(ctx) {
		if err := cur.Err(); err != nil {
			return false, 0, err
		}
		return false, 0, nil
	}

	var doc deleteGuardDoc
	if err := cur.Decode(&doc); err != nil {
		return false, 0, err
	}
	if err := cur.Err(); err != nil {
		return false, 0, err
	}

	return true, doc.PendingCandidates, nil
}

func FindByIDs(ctx context.Context, ids []primitive.ObjectID, workspaceID primitive.ObjectID) ([]TestTemplate, error) {
	if len(ids) == 0 {
		return []TestTemplate{}, nil
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"_id":         bson.M{"$in": ids},
		"workspaceId": workspaceID,
	}
	findOpts := options.Find().SetProjection(bson.M{"_id": 1, "name": 1})

	cur, err := coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var tests []TestTemplate
	if err := cur.All(ctx, &tests); err != nil {
		return nil, err
	}
	return tests, nil
}

func FindIDsByProblemID(ctx context.Context, workspaceID primitive.ObjectID, problemID primitive.ObjectID) ([]primitive.ObjectID, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"workspaceId": workspaceID,
		"problemIds":  problemID,
	}
	findOpts := options.Find().SetProjection(bson.M{"_id": 1})

	cur, err := coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	type idDoc struct {
		ID primitive.ObjectID `bson:"_id"`
	}
	ids := make([]primitive.ObjectID, 0)
	for cur.Next(ctx) {
		var doc idDoc
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		ids = append(ids, doc.ID)
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func Delete(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.DeleteOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

type ListParams struct {
	WorkspaceID primitive.ObjectID
	Search      string
	TrackIDs    []primitive.ObjectID
	Statuses    []string
	Skip        int64
	Limit       int64
	Sort        bson.D
}

type WorkspaceSummary struct {
	Total              int64
	Draft              int64
	Public             int64
	WithoutProblems    int64
	AvgProblemsPerTest float64
}

// GetWorkspaceSummary aggregates test counts for a workspace.
// Pipeline starts with workspace match to enforce tenant isolation.
func GetWorkspaceSummary(ctx context.Context, workspaceID primitive.ObjectID) (WorkspaceSummary, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{"workspaceId": workspaceID}}},
		bson.D{{Key: "$facet", Value: bson.M{
			"total": []bson.M{
				{"$count": "count"},
			},
			"status": []bson.M{
				{"$group": bson.M{
					"_id":   "$status",
					"count": bson.M{"$sum": 1},
				}},
			},
			"withoutProblems": []bson.M{
				{"$project": bson.M{
					"problemCount": bson.M{"$size": bson.M{"$ifNull": []interface{}{"$problemIds", []interface{}{}}}},
				}},
				{"$match": bson.M{"problemCount": 0}},
				{"$count": "count"},
			},
			"problemStats": []bson.M{
				{"$project": bson.M{
					"problemCount": bson.M{"$size": bson.M{"$ifNull": []interface{}{"$problemIds", []interface{}{}}}},
				}},
				{"$group": bson.M{
					"_id":           nil,
					"totalProblems": bson.M{"$sum": "$problemCount"},
					"testCount":     bson.M{"$sum": 1},
				}},
			},
		}}},
	}

	type bucketCount struct {
		ID    string `bson:"_id"`
		Count int64  `bson:"count"`
	}
	type totalCount struct {
		Count int64 `bson:"count"`
	}
	type problemStats struct {
		TotalProblems int64 `bson:"totalProblems"`
		TestCount     int64 `bson:"testCount"`
	}
	type facetResult struct {
		Total           []totalCount   `bson:"total"`
		Status          []bucketCount  `bson:"status"`
		WithoutProblems []totalCount   `bson:"withoutProblems"`
		ProblemStats    []problemStats `bson:"problemStats"`
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return WorkspaceSummary{}, err
	}
	defer cur.Close(ctx)

	results := make([]facetResult, 0, 1)
	if err := cur.All(ctx, &results); err != nil {
		return WorkspaceSummary{}, err
	}
	if len(results) == 0 {
		return WorkspaceSummary{}, nil
	}

	summary := WorkspaceSummary{}
	if len(results[0].Total) > 0 {
		summary.Total = results[0].Total[0].Count
	}
	if len(results[0].WithoutProblems) > 0 {
		summary.WithoutProblems = results[0].WithoutProblems[0].Count
	}

	for _, status := range results[0].Status {
		switch strings.ToLower(strings.TrimSpace(status.ID)) {
		case StatusDraft:
			summary.Draft = status.Count
		case StatusPublic, StatusActive:
			summary.Public += status.Count
		}
	}

	if len(results[0].ProblemStats) > 0 {
		stats := results[0].ProblemStats[0]
		if stats.TestCount > 0 {
			summary.AvgProblemsPerTest = float64(stats.TotalProblems) / float64(stats.TestCount)
		}
	}

	return summary, nil
}

func buildMatch(params ListParams) bson.M {
	match := bson.M{"workspaceId": params.WorkspaceID}
	if params.Search != "" {
		rx := primitive.Regex{Pattern: ".*" + strings.ReplaceAll(params.Search, ".", "\\.") + ".*", Options: "i"}
		match["name"] = rx
	}
	if len(params.TrackIDs) > 0 {
		match["trackId"] = bson.M{"$in": params.TrackIDs}
	}
	if len(params.Statuses) > 0 {
		match["status"] = bson.M{"$in": params.Statuses}
	}
	return match
}

func List(ctx context.Context, params ListParams) ([]TestTemplate, int64, error) {
	match := buildMatch(params)

	coll := dbmongo.GetDatabase().Collection(collection)
	total, err := coll.CountDocuments(ctx, match)
	if err != nil {
		return nil, 0, err
	}

	findOpts := options.Find().SetSkip(params.Skip).SetLimit(params.Limit)
	if len(params.Sort) > 0 {
		findOpts.SetSort(params.Sort)
	} else {
		findOpts.SetSort(bson.D{{Key: "updatedAt", Value: -1}})
	}

	cur, err := coll.Find(ctx, match, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var tests []TestTemplate
	if err := cur.All(ctx, &tests); err != nil {
		return nil, 0, err
	}

	return tests, total, nil
}
