package membership

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const membershipCollection = "memberships"

var ErrMembershipExists = errors.New("membership already exists")

func EnsureIndexes(ctx context.Context) error {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	_, err := coll.Indexes().CreateMany(ctx, []mongodriver.IndexModel{
		{
			Keys:    bson.D{{Key: "workspaceId", Value: 1}, {Key: "userId", Value: 1}},
			Options: options.Index().SetUnique(true),
		},
		{
			Keys: bson.D{{Key: "workspaceId", Value: 1}, {Key: "role", Value: 1}},
		},
	})
	return err
}

func Create(ctx context.Context, m *Membership) error {
	now := time.Now().UTC()
	m.CreatedAt = now

	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	res, err := coll.InsertOne(ctx, m)
	if mongodriver.IsDuplicateKeyError(err) {
		return ErrMembershipExists
	}
	if err == nil {
		if id, ok := res.InsertedID.(primitive.ObjectID); ok {
			m.ID = id
		}
	}
	return err
}

func FindByUserAndWorkspace(ctx context.Context, userID, workspaceID interface{}) (*Membership, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	var m Membership
	if err := coll.FindOne(ctx, bson.M{
		"userId":      userID,
		"workspaceId": workspaceID,
	}).Decode(&m); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func FindByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (*Membership, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	var m Membership
	if err := coll.FindOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}).Decode(&m); err != nil {
		if errors.Is(err, mongodriver.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func ListUserWorkspaces(ctx context.Context, userID interface{}) ([]Membership, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	cur, err := coll.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var memberships []Membership
	if err := cur.All(ctx, &memberships); err != nil {
		return nil, err
	}
	return memberships, nil
}

func CountByWorkspace(ctx context.Context, workspaceID primitive.ObjectID) (int64, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	return coll.CountDocuments(ctx, bson.M{"workspaceId": workspaceID})
}

func CountByWorkspaceAndRole(ctx context.Context, workspaceID primitive.ObjectID, role string) (int64, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	return coll.CountDocuments(ctx, bson.M{"workspaceId": workspaceID, "role": role})
}

type WorkspaceSummary struct {
	Total   int64
	Owners  int64
	Admins  int64
	Members int64
	Active  int64
	Invited int64
}

// GetWorkspaceSummary aggregates member role and user status counts for a workspace.
// Pipeline starts with workspace match to enforce tenant isolation.
func GetWorkspaceSummary(ctx context.Context, workspaceID primitive.ObjectID) (WorkspaceSummary, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"workspaceId": workspaceID}}},
		{{Key: "$facet", Value: bson.M{
			"total": []bson.M{
				{"$count": "count"},
			},
			"roles": []bson.M{
				{"$group": bson.M{
					"_id":   "$role",
					"count": bson.M{"$sum": 1},
				}},
			},
			"statuses": []bson.M{
				{"$lookup": bson.M{
					"from": "users",
					"let":  bson.M{"uid": "$userId"},
					"pipeline": []bson.M{
						{
							"$match": bson.M{
								"$expr": bson.M{"$eq": []interface{}{"$_id", "$$uid"}},
							},
						},
						{
							"$project": bson.M{
								"_id":    0,
								"status": 1,
							},
						},
					},
					"as": "user",
				}},
				{"$unwind": "$user"},
				{"$group": bson.M{
					"_id":   "$user.status",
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
		Total    []totalCount  `bson:"total"`
		Roles    []bucketCount `bson:"roles"`
		Statuses []bucketCount `bson:"statuses"`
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

	for _, role := range results[0].Roles {
		switch strings.ToLower(strings.TrimSpace(role.ID)) {
		case RoleOwner:
			summary.Owners = role.Count
		case RoleAdmin:
			summary.Admins = role.Count
		case RoleMember:
			summary.Members = role.Count
		}
	}

	for _, status := range results[0].Statuses {
		switch strings.ToLower(strings.TrimSpace(status.ID)) {
		case "active":
			summary.Active = status.Count
		case "invited":
			summary.Invited = status.Count
		}
	}

	return summary, nil
}

func UpdateRole(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID, role string) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	res, err := coll.UpdateOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	}, bson.M{
		"$set": bson.M{
			"role": role,
		},
	})
	if err != nil {
		return false, err
	}
	return res.MatchedCount > 0, nil
}

func DeleteByID(ctx context.Context, id primitive.ObjectID, workspaceID primitive.ObjectID) (bool, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	res, err := coll.DeleteOne(ctx, bson.M{
		"_id":         id,
		"workspaceId": workspaceID,
	})
	if err != nil {
		return false, err
	}
	return res.DeletedCount > 0, nil
}

func ListByWorkspace(ctx context.Context, workspaceID primitive.ObjectID, skip, limit int64) ([]Membership, error) {
	opts := options.Find().SetSkip(skip).SetLimit(limit).SetSort(bson.M{"createdAt": -1})
	coll := dbmongo.GetDatabase().Collection(membershipCollection)
	cur, err := coll.Find(ctx, bson.M{"workspaceId": workspaceID}, opts)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var memberships []Membership
	if err := cur.All(ctx, &memberships); err != nil {
		return nil, err
	}
	return memberships, nil
}

type MembersQuery struct {
	Roles    []string
	Statuses []string
	Search   string
	SortBy   string
	SortDir  int
	Skip     int64
	Limit    int64
}

type MemberWithUser struct {
	ID          primitive.ObjectID `bson:"_id"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId"`
	UserID      primitive.ObjectID `bson:"userId"`
	Role        string             `bson:"role"`
	CreatedAt   time.Time          `bson:"createdAt"`
	User        struct {
		ID        primitive.ObjectID `bson:"_id"`
		Name      string             `bson:"name"`
		Email     string             `bson:"email"`
		AvatarURL string             `bson:"avatarUrl,omitempty"`
		Status    string             `bson:"status"`
		CreatedAt time.Time          `bson:"createdAt"`
	} `bson:"user"`
}

// ListByWorkspaceWithUsers returns members joined with user data with filtering/sorting.
// Aggregation starts with workspace match to respect tenant boundaries.
func ListByWorkspaceWithUsers(ctx context.Context, workspaceID primitive.ObjectID, params MembersQuery) ([]MemberWithUser, int64, error) {
	coll := dbmongo.GetDatabase().Collection(membershipCollection)

	match := bson.M{
		"workspaceId": workspaceID,
	}
	if len(params.Roles) > 0 {
		match["role"] = bson.M{"$in": params.Roles}
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: match}},
		{
			{Key: "$lookup", Value: bson.M{
				"from":         "users",
				"localField":   "userId",
				"foreignField": "_id",
				"as":           "user",
			}},
		},
		{{Key: "$unwind", Value: "$user"}},
	}

	userMatch := bson.M{}
	if len(params.Statuses) > 0 {
		userMatch["user.status"] = bson.M{"$in": params.Statuses}
	}
	if params.Search != "" {
		pattern := ".*" + strings.ReplaceAll(params.Search, ".", "\\.") + ".*"
		reg := primitive.Regex{Pattern: pattern, Options: "i"}
		userMatch["$or"] = []bson.M{
			{"user.name": reg},
			{"user.email": reg},
		}
	}
	if len(userMatch) > 0 {
		pipeline = append(pipeline, bson.D{{Key: "$match", Value: userMatch}})
	}

	sortField := "createdAt"
	switch params.SortBy {
	case "name":
		sortField = "user.name"
	case "email":
		sortField = "user.email"
	case "joinedAt":
		sortField = "createdAt"
	}
	sortDir := params.SortDir
	if sortDir != 1 && sortDir != -1 {
		sortDir = 1
	}

	pipeline = append(pipeline,
		bson.D{{Key: "$sort", Value: bson.D{{Key: sortField, Value: sortDir}}}},
		bson.D{{Key: "$facet", Value: bson.M{
			"items": []bson.M{
				{"$skip": params.Skip},
				{"$limit": params.Limit},
			},
			"total": []bson.M{{"$count": "count"}},
		}}},
	)

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, err
	}
	defer cur.Close(ctx)

	type facetResult struct {
		Items []MemberWithUser `bson:"items"`
		Total []struct {
			Count int64 `bson:"count"`
		} `bson:"total"`
	}

	var results []facetResult
	if err := cur.All(ctx, &results); err != nil {
		return nil, 0, err
	}
	if len(results) == 0 {
		return []MemberWithUser{}, 0, nil
	}

	total := int64(0)
	if len(results[0].Total) > 0 {
		total = results[0].Total[0].Count
	}
	return results[0].Items, total, nil
}
