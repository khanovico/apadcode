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

// CandidateInviteContext carries the authenticated candidate invite token claims.
type CandidateInviteContext struct {
	InviteID       string
	WorkspaceID    string
	TestID         string
	CandidateEmail string
	CandidateName  string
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

func WithCandidateInvite(ctx context.Context, invite CandidateInviteContext) context.Context {
	return context.WithValue(ctx, contextKey("portal-candidate-invite"), invite)
}

func GetCandidateInvite(ctx context.Context) (CandidateInviteContext, bool) {
	val := ctx.Value(contextKey("portal-candidate-invite"))
	if val == nil {
		return CandidateInviteContext{}, false
	}

	invite, ok := val.(CandidateInviteContext)
	return invite, ok
}
