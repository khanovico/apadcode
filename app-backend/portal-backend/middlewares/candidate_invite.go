package middlewares

import (
	"net/http"
	"strings"

	"github.com/apadlab/portal-backend/pkg/auth"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

// RequireCandidateInvite validates the candidate invite JWT and attaches it to the context.
func RequireCandidateInvite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		if header == "" {
			httputil.RespondError(w, http.StatusUnauthorized, "missing Authorization header")
			return
		}

		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			httputil.RespondError(w, http.StatusUnauthorized, "invalid Authorization header")
			return
		}

		claims, err := auth.ParseCandidateInviteToken(parts[1])
		if err != nil {
			log4v.WithError(err).Warn("candidate invite token parsing failed")
			httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		ctx := contextx.WithCandidateInvite(r.Context(), contextx.CandidateInviteContext{
			InviteID:       claims.InviteID,
			WorkspaceID:    claims.WorkspaceID,
			TestID:         claims.TestID,
			CandidateEmail: claims.CandidateEmail,
			CandidateName:  claims.CandidateName,
		})

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
