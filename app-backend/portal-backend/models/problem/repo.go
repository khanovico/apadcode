package problem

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

const collection = "problems"

var terminalInviteStatuses = []string{
	candidateinvite.StatusFinished,
	candidateinvite.StatusFailed,
	candidateinvite.StatusCancelled,
}

type DeleteGuardPendingTest struct {
	ID                primitive.ObjectID `bson:"_id"`
	Name              string             `bson:"name"`
	PendingCandidates int64              `bson:"pendingCandidates"`
}

type DeleteGuard struct {
	Found             bool
	PendingCandidates int64
	PendingTests      []DeleteGuardPendingTest
}

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "title", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "updatedAt", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "tags", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "status", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, p *Problem) error {
	now := time.Now().UTC()
	if p.Status == "" {
		p.Status = StatusDraft
	}
	if p.Version == 0 {
		p.Version = 1
	}
	p.CreatedAt = now
	p.UpdatedAt = now
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, p)
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			p.ID = id
		}
	}
	return err
}

func Update(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, update bson.M) error {
	update["updatedAt"] = time.Now().UTC()
	if samples, ok := update["samples"]; ok {
		if list, ok2 := samples.([]map[string]string); ok2 {
			converted := make([]Sample, 0, len(list))
			for _, s := range list {
				converted = append(converted, Sample{Input: s["input"], Output: s["output"]})
			}
			update["samples"] = converted
		}
	}
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}, bson.M{"$set": update})
	return err
}

type ListParams struct {
	WorkspaceID primitive.ObjectID
	Search      string
	Tags        []string
	Difficulty  []string
	Statuses    []string
	Skip        int64
	Limit       int64
	Sort        bson.D
}

type WorkspaceSummary struct {
	Total     int64
	Draft     int64
	Published int64
	Easy      int64
	Medium    int64
	Hard      int64
}

// GetWorkspaceSummary aggregates problem counts for a workspace.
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
			"difficulty": []bson.M{
				{"$group": bson.M{
					"_id":   "$difficulty",
					"count": bson.M{"$sum": 1},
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
	type facetResult struct {
		Total      []totalCount  `bson:"total"`
		Status     []bucketCount `bson:"status"`
		Difficulty []bucketCount `bson:"difficulty"`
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

	for _, status := range results[0].Status {
		switch strings.ToLower(strings.TrimSpace(status.ID)) {
		case StatusDraft:
			summary.Draft = status.Count
		case StatusPublished:
			summary.Published = status.Count
		}
	}

	for _, level := range results[0].Difficulty {
		switch strings.ToLower(strings.TrimSpace(level.ID)) {
		case "easy":
			summary.Easy = level.Count
		case "medium":
			summary.Medium = level.Count
		case "hard":
			summary.Hard = level.Count
		}
	}

	return summary, nil
}

func buildMatch(params ListParams) bson.M {
	match := bson.M{"workspaceId": params.WorkspaceID}
	if params.Search != "" {
		rx := primitive.Regex{Pattern: ".*" + strings.ReplaceAll(params.Search, ".", "\\.") + ".*", Options: "i"}
		match["title"] = rx
	}
	if len(params.Tags) > 0 {
		match["tags"] = bson.M{"$in": params.Tags}
	}
	if len(params.Difficulty) > 0 {
		match["difficulty"] = bson.M{"$in": params.Difficulty}
	}
	if len(params.Statuses) > 0 {
		match["status"] = bson.M{"$in": params.Statuses}
	}
	return match
}

func List(ctx context.Context, params ListParams) ([]Problem, int64, error) {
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

	var problems []Problem
	if err := cur.All(ctx, &problems); err != nil {
		return nil, 0, err
	}

	return problems, total, nil
}

func ListLatest(ctx context.Context, params ListParams) ([]Problem, int64, error) {
	match := buildMatch(params)
	coll := dbmongo.GetDatabase().Collection(collection)

	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$addFields", Value: bson.M{"rootId": bson.M{"$ifNull": []interface{}{"$parentId", "$_id"}}}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "version", Value: -1}, {Key: "updatedAt", Value: -1}}}},
		bson.D{{Key: "$group", Value: bson.M{"_id": "$rootId", "doc": bson.M{"$first": "$$ROOT"}}}},
		bson.D{{Key: "$replaceRoot", Value: bson.M{"newRoot": "$doc"}}},
	}

	sort := params.Sort
	if len(sort) == 0 {
		sort = bson.D{{Key: "updatedAt", Value: -1}}
	}
	pipeline = append(pipeline, bson.D{{Key: "$sort", Value: sort}})
	if params.Skip > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$skip", Value: params.Skip}})
	}
	if params.Limit > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$limit", Value: params.Limit}})
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var problems []Problem
	if err := cur.All(ctx, &problems); err != nil {
		return nil, 0, err
	}

	countPipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: match}},
		bson.D{{Key: "$addFields", Value: bson.M{"rootId": bson.M{"$ifNull": []interface{}{"$parentId", "$_id"}}}}},
		bson.D{{Key: "$group", Value: bson.M{"_id": "$rootId"}}},
		bson.D{{Key: "$count", Value: "total"}},
	}

	countCur, err := coll.Aggregate(ctx, countPipeline)
	if err != nil {
		return nil, 0, err
	}
	defer countCur.Close(ctx)

	total := int64(0)
	var countRes []bson.M
	if err := countCur.All(ctx, &countRes); err != nil {
		return nil, 0, err
	}
	if len(countRes) > 0 {
		switch v := countRes[0]["total"].(type) {
		case int32:
			total = int64(v)
		case int64:
			total = v
		case float64:
			total = int64(v)
		}
	}

	return problems, total, nil
}

func NextVersion(ctx context.Context, workspaceID primitive.ObjectID, rootID primitive.ObjectID) (int, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"workspaceId": workspaceID,
		"$or": []bson.M{
			{"_id": rootID},
			{"parentId": rootID},
		},
	}
	opts := options.FindOne().SetSort(bson.D{{Key: "version", Value: -1}})
	var p Problem
	if err := coll.FindOne(ctx, filter, opts).Decode(&p); err != nil {
		if err == mongodriver.ErrNoDocuments {
			return 1, nil
		}
		return 0, err
	}
	if p.Version <= 0 {
		return 2, nil
	}
	return p.Version + 1, nil
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*Problem, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var p Problem
	if err := coll.FindOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID}).Decode(&p); err != nil {
		if err == mongodriver.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func FindByIDs(ctx context.Context, ids []primitive.ObjectID, workspaceID primitive.ObjectID) ([]Problem, error) {
	if len(ids) == 0 {
		return []Problem{}, nil
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"_id":         bson.M{"$in": ids},
		"workspaceId": workspaceID,
	}

	cur, err := coll.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var problems []Problem
	if err := cur.All(ctx, &problems); err != nil {
		return nil, err
	}
	return problems, nil
}

func Delete(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.DeleteOne(ctx, bson.M{"_id": id, "workspaceId": workspaceID})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

func GetDeleteGuard(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*DeleteGuard, error) {
	coll := dbmongo.GetDatabase().Collection(collection)

	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"_id":         id,
			"workspaceId": workspaceID,
		}}},
		bson.D{{Key: "$limit", Value: 1}},
		bson.D{{Key: "$lookup", Value: bson.M{
			"from": "tests",
			"let": bson.M{
				"workspaceId": "$workspaceId",
				"problemId":   "$_id",
			},
			"pipeline": mongodriver.Pipeline{
				bson.D{{Key: "$match", Value: bson.M{
					"$expr": bson.M{"$and": []interface{}{
						bson.M{"$eq": []interface{}{"$workspaceId", "$$workspaceId"}},
						bson.M{"$in": []interface{}{"$$problemId", "$problemIds"}},
					}},
				}}},
				bson.D{{Key: "$project", Value: bson.M{
					"_id":         1,
					"name":        1,
					"workspaceId": 1,
				}}},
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
				bson.D{{Key: "$addFields", Value: bson.M{
					"pendingCandidates": bson.M{"$ifNull": []interface{}{
						bson.M{"$arrayElemAt": []interface{}{"$pendingInviteStats.pendingCandidates", 0}},
						0,
					}},
				}}},
				bson.D{{Key: "$match", Value: bson.M{
					"pendingCandidates": bson.M{"$gt": 0},
				}}},
				bson.D{{Key: "$project", Value: bson.M{
					"_id":               1,
					"name":              1,
					"pendingCandidates": 1,
				}}},
			},
			"as": "pendingTests",
		}}},
		bson.D{{Key: "$project", Value: bson.M{
			"pendingTests": 1,
			"pendingCandidates": bson.M{
				"$reduce": bson.M{
					"input":        "$pendingTests",
					"initialValue": 0,
					"in":           bson.M{"$add": []interface{}{"$$value", "$$this.pendingCandidates"}},
				},
			},
		}}},
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	type guardDoc struct {
		PendingCandidates int64                    `bson:"pendingCandidates"`
		PendingTests      []DeleteGuardPendingTest `bson:"pendingTests"`
	}

	if !cur.Next(ctx) {
		if err := cur.Err(); err != nil {
			return nil, err
		}
		return &DeleteGuard{
			Found:             false,
			PendingCandidates: 0,
			PendingTests:      []DeleteGuardPendingTest{},
		}, nil
	}

	var doc guardDoc
	if err := cur.Decode(&doc); err != nil {
		return nil, err
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}

	return &DeleteGuard{
		Found:             true,
		PendingCandidates: doc.PendingCandidates,
		PendingTests:      doc.PendingTests,
	}, nil
}
