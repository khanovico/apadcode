package candidateinvite

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const collection = "candidate_invites"

var (
	ErrCandidateInviteExists = errors.New("candidate invite already exists for this email and test")
)

var terminalStatuses = []string{StatusFinished, StatusFailed, StatusCancelled}

func activeStatusFilter() bson.M {
	return bson.M{"$nin": terminalStatuses}
}

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "inviteCode", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "testId", Value: 1}, {Key: "candidateEmail", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "testId", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "testId", Value: 1}, {Key: "status", Value: 1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "createdAt", Value: -1}},
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "interviewStartedAt", Value: -1}},
		},
	})
	return err
}

func FindActiveByTestAndEmail(ctx context.Context, workspaceID primitive.ObjectID, testID primitive.ObjectID, candidateEmail string) (*CandidateInvite, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var inv CandidateInvite
	err := coll.FindOne(ctx, bson.M{
		"workspaceId":    workspaceID,
		"testId":         testID,
		"candidateEmail": candidateEmail,
		"status":         activeStatusFilter(),
	}).Decode(&inv)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func Create(ctx context.Context, inv *CandidateInvite) error {
	// Check if there's an active invite (not finished or failed)
	existing, err := FindActiveByTestAndEmail(ctx, inv.WorkspaceID, inv.TestID, inv.CandidateEmail)
	if err != nil {
		return err
	}
	if existing != nil {
		return ErrCandidateInviteExists
	}

	now := time.Now().UTC()
	if inv.Status == "" {
		inv.Status = StatusPending
	}
	inv.CreatedAt = now
	inv.UpdatedAt = now

	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertOne(ctx, inv)
	if mongodriver.IsDuplicateKeyError(err) {
		// This could be inviteCode duplicate, check again for active invite
		existing, checkErr := FindActiveByTestAndEmail(ctx, inv.WorkspaceID, inv.TestID, inv.CandidateEmail)
		if checkErr != nil {
			return checkErr
		}
		if existing != nil {
			return ErrCandidateInviteExists
		}
		// If no active invite found, it's an inviteCode collision, return the error as-is
		return err
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			inv.ID = id
		}
	}
	return err
}

func CreateMany(ctx context.Context, invites []*CandidateInvite) error {
	if len(invites) == 0 {
		return nil
	}

	// Check for active invites before attempting to create
	for _, inv := range invites {
		existing, err := FindActiveByTestAndEmail(ctx, inv.WorkspaceID, inv.TestID, inv.CandidateEmail)
		if err != nil {
			return err
		}
		if existing != nil {
			return ErrCandidateInviteExists
		}
	}

	now := time.Now().UTC()
	docs := make([]interface{}, 0, len(invites))
	for _, inv := range invites {
		if inv.Status == "" {
			inv.Status = StatusPending
		}
		inv.CreatedAt = now
		inv.UpdatedAt = now
		docs = append(docs, inv)
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.InsertMany(ctx, docs)
	if mongodriver.IsDuplicateKeyError(err) {
		// Could be inviteCode collision, return error to handle individually
		return ErrCandidateInviteExists
	}
	if err == nil && res != nil {
		for i, insertedID := range res.InsertedIDs {
			if id, ok := insertedID.(primitive.ObjectID); ok && i < len(invites) {
				invites[i].ID = id
			}
		}
	}
	return err
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*CandidateInvite, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var inv CandidateInvite
	err := coll.FindOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}).Decode(&inv)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func FindByInviteCode(ctx context.Context, inviteCode string, workspaceID primitive.ObjectID) (*CandidateInvite, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	var inv CandidateInvite
	err := coll.FindOne(ctx, bson.M{
		"inviteCode":  inviteCode,
		"workspaceId": workspaceID,
	}).Decode(&inv)
	if errors.Is(err, mongodriver.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func ListByWorkspace(ctx context.Context, workspaceID primitive.ObjectID, testID *primitive.ObjectID) ([]CandidateInvite, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{"workspaceId": workspaceID}
	if testID != nil && !testID.IsZero() {
		filter["testId"] = *testID
	}

	cur, err := coll.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var invites []CandidateInvite
	if err := cur.All(ctx, &invites); err != nil {
		return nil, err
	}
	return invites, nil
}

type ListParams struct {
	WorkspaceID primitive.ObjectID
	TestID      *primitive.ObjectID
	Statuses    []string
	Skip        int64
	Limit       int64
	Sort        bson.D
}

func ListByWorkspacePaginated(ctx context.Context, params ListParams) ([]CandidateInvite, int64, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{"workspaceId": params.WorkspaceID}
	if params.TestID != nil && !params.TestID.IsZero() {
		filter["testId"] = *params.TestID
	}
	if len(params.Statuses) > 0 {
		filter["status"] = bson.M{"$in": params.Statuses}
	}

	// Get total count
	total, err := coll.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	sort := params.Sort
	if len(sort) == 0 {
		sort = bson.D{{Key: "createdAt", Value: -1}}
	}
	findOpts := options.Find().SetSort(sort).SetSkip(params.Skip).SetLimit(params.Limit)
	cur, err := coll.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	var invites []CandidateInvite
	if err := cur.All(ctx, &invites); err != nil {
		return nil, 0, err
	}
	return invites, total, nil
}

func CountByWorkspace(ctx context.Context, workspaceID primitive.ObjectID) (int64, error) {
	if workspaceID.IsZero() {
		return 0, errors.New("workspace id is required")
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	return coll.CountDocuments(ctx, bson.M{"workspaceId": workspaceID})
}

func DeleteByWorkspace(ctx context.Context, workspaceID primitive.ObjectID) (int64, error) {
	if workspaceID.IsZero() {
		return 0, errors.New("workspace id is required")
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	res, err := coll.DeleteMany(ctx, bson.M{"workspaceId": workspaceID})
	if err != nil {
		return 0, err
	}
	return res.DeletedCount, nil
}

func CountActiveByTestID(ctx context.Context, workspaceID primitive.ObjectID, testID primitive.ObjectID) (int64, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"workspaceId": workspaceID,
		"testId":      testID,
		"status":      activeStatusFilter(),
	}
	return coll.CountDocuments(ctx, filter)
}

func CountActiveByTestIDs(ctx context.Context, workspaceID primitive.ObjectID, testIDs []primitive.ObjectID) (int64, error) {
	if len(testIDs) == 0 {
		return 0, nil
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	filter := bson.M{
		"workspaceId": workspaceID,
		"testId":      bson.M{"$in": testIDs},
		"status":      activeStatusFilter(),
	}
	return coll.CountDocuments(ctx, filter)
}

func CountActiveByTestIDsGrouped(ctx context.Context, workspaceID primitive.ObjectID, testIDs []primitive.ObjectID) (map[primitive.ObjectID]int64, int64, error) {
	if len(testIDs) == 0 {
		return map[primitive.ObjectID]int64{}, 0, nil
	}

	coll := dbmongo.GetDatabase().Collection(collection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"workspaceId": workspaceID,
			"testId":      bson.M{"$in": testIDs},
			"status":      activeStatusFilter(),
		}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id":               "$testId",
			"pendingCandidates": bson.M{"$sum": 1},
		}}},
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	type groupedCount struct {
		TestID            primitive.ObjectID `bson:"_id"`
		PendingCandidates int64              `bson:"pendingCandidates"`
	}

	result := make(map[primitive.ObjectID]int64)
	total := int64(0)
	for cur.Next(ctx) {
		var row groupedCount
		if err := cur.Decode(&row); err != nil {
			return nil, 0, err
		}
		if row.PendingCandidates <= 0 {
			continue
		}
		result[row.TestID] = row.PendingCandidates
		total += row.PendingCandidates
	}
	if err := cur.Err(); err != nil {
		return nil, 0, err
	}

	return result, total, nil
}

func UpdateStatus(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, status string) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	now := time.Now().UTC()
	_, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": bson.M{
			"status":    status,
			"updatedAt": now,
		},
	})
	if err != nil {
		return err
	}

	if status != StatusInProgress {
		return nil
	}

	_, err = coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
		"$or": []bson.M{
			{"interviewStartedAt": bson.M{"$exists": false}},
			{"interviewStartedAt": nil},
		},
	}, bson.M{
		"$set": bson.M{
			"interviewStartedAt": now,
		},
	})
	return err
}

func TryMarkInProgressFromPending(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	now := time.Now().UTC()

	update := bson.M{
		"status":    StatusInProgress,
		"updatedAt": now,
	}

	res, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
		"status":      StatusPending,
	}, bson.M{
		"$set": update,
	})
	if err != nil {
		return false, err
	}

	if res.ModifiedCount == 0 {
		return false, nil
	}

	_, err = coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
		"$or": []bson.M{
			{"interviewStartedAt": bson.M{"$exists": false}},
			{"interviewStartedAt": nil},
		},
	}, bson.M{
		"$set": bson.M{
			"interviewStartedAt": now,
		},
	})
	if err != nil {
		return false, err
	}

	return true, nil
}

func UpdateResultAndStatus(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, result map[string]interface{}, status string) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	update := bson.M{
		"updatedAt": time.Now().UTC(),
	}
	if status != "" {
		update["status"] = status
	}
	if result != nil {
		update["result"] = result
	}
	_, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": update,
	})
	return err
}

func UpdateTranscript(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, transcript string) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": bson.M{
			"transcript": transcript,
			"updatedAt":  time.Now().UTC(),
		},
	})
	return err
}

func UpdateRoomName(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, roomName string) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	_, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": bson.M{
			"roomName":  roomName,
			"updatedAt": time.Now().UTC(),
		},
	})
	return err
}

func TryStartEvaluation(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, roomName string) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(collection)
	now := time.Now().UTC()
	res, err := coll.UpdateOne(ctx, bson.M{
		"_id":              id,
		"workspaceId":      workspaceID,
		"status":           StatusEvaluating,
		"evaluationStatus": bson.M{"$nin": []string{EvaluationStatusRunning, EvaluationStatusSucceeded}},
	}, bson.M{
		"$set": bson.M{
			"evaluationStatus":    EvaluationStatusRunning,
			"evaluationRoomName":  roomName,
			"evaluationStartedAt": now,
			"updatedAt":           now,
		},
	})
	if err != nil {
		return false, err
	}
	return res.ModifiedCount > 0, nil
}

func UpdateResultStatusAndEvaluation(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, result map[string]interface{}, inviteStatus string, evaluationStatus string) error {
	coll := dbmongo.GetDatabase().Collection(collection)
	update := bson.M{
		"updatedAt": time.Now().UTC(),
	}
	if inviteStatus != "" {
		update["status"] = inviteStatus
	}
	if evaluationStatus != "" {
		update["evaluationStatus"] = evaluationStatus
	}
	if result != nil {
		update["result"] = result
	}
	_, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": update,
	})
	return err
}
