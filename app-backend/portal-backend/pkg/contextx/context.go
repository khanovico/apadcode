package contextx

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type contextKey string

const (
	authContextKey contextKey = "portal-auth-context"
)

// AuthContext carries the authenticated user and optional workspace scope.
type AuthContext struct {
	UserID      primitive.ObjectID
	WorkspaceID primitive.ObjectID
	Role        string
}

func WithAuth(ctx context.Context, auth AuthContext) context.Context {
	return context.WithValue(ctx, authContextKey, auth)
}

func GetAuth(ctx context.Context) (AuthContext, bool) {
	val := ctx.Value(authContextKey)
	if val == nil {
		return AuthContext{}, false
	}

	auth, ok := val.(AuthContext)
	return auth, ok
}
