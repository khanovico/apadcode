package middlewares

import (
	"net/http"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/permissions"
	"github.com/apadlab/portal-backend/pkg/auth"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

// Auth validates the JWT and attaches the user to the context.
func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			httputil.RespondError(w, http.StatusUnauthorized, "missing Authorization header")
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httputil.RespondError(w, http.StatusUnauthorized, "invalid Authorization header")
			return
		}

		claims, err := auth.ParseToken(parts[1])
		if err != nil {
			log4v.WithError(err).Warn("token parsing failed")
			httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		userID, err := primitive.ObjectIDFromHex(claims.UserID)
		if err != nil {
			httputil.RespondError(w, http.StatusUnauthorized, "invalid user id")
			return
		}

		ctx := contextx.WithAuth(r.Context(), contextx.AuthContext{
			UserID: userID,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireWorkspace loads workspace membership from the path and attaches scoped context.
func RequireWorkspace(pathParam string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authCtx, ok := contextx.GetAuth(r.Context())
			if !ok || authCtx.UserID.IsZero() {
				httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			vars := mux.Vars(r)
			pathWorkspaceID := vars[pathParam]
			if pathWorkspaceID == "" {
				httputil.RespondError(w, http.StatusBadRequest, "workspaceId is required")
				return
			}

			workspaceID, err := primitive.ObjectIDFromHex(pathWorkspaceID)
			if err != nil {
				httputil.RespondError(w, http.StatusBadRequest, "invalid workspace id")
				return
			}

			m, err := membership.FindByUserAndWorkspace(r.Context(), authCtx.UserID, workspaceID)
			if err != nil {
				log4v.WithError(err).Error("membership lookup failed")
				httputil.RespondError(w, http.StatusInternalServerError, "failed to verify membership")
				return
			}
			if m == nil {
				httputil.RespondError(w, http.StatusForbidden, "not a member of this workspace")
				return
			}

			authCtx.WorkspaceID = workspaceID
			authCtx.Role = m.Role
			ctx := contextx.WithAuth(r.Context(), authCtx)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole ensures the caller has an allowed role (owner/admin/member).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[r] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authCtx, ok := contextx.GetAuth(r.Context())
			if !ok {
				httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			if authCtx.WorkspaceID.IsZero() || authCtx.Role == "" {
				httputil.RespondError(w, http.StatusForbidden, "workspace context required")
				return
			}

			if _, allowed := roleSet[authCtx.Role]; !allowed {
				httputil.RespondError(w, http.StatusForbidden, "insufficient role")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission ensures the caller has at least one of the provided permissions.
func RequirePermission(perms ...string) func(http.Handler) http.Handler {
	permSet := make(map[string]struct{}, len(perms))
	for _, p := range perms {
		permSet[p] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authCtx, ok := contextx.GetAuth(r.Context())
			if !ok {
				httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			if authCtx.WorkspaceID.IsZero() || authCtx.Role == "" {
				httputil.RespondError(w, http.StatusForbidden, "workspace context required")
				return
			}

			hasPerm := false
			for p := range permSet {
				if permissions.Has(authCtx.Role, p) {
					hasPerm = true
					break
				}
			}

			if !hasPerm {
				httputil.RespondError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
