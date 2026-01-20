package auth

import (
	"net/http"
	"strings"
	"time"

	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/workspace"
	httputil "github.com/apadlab/portal-backend/pkg/http"
)

// InviteInfo godoc
// @Summary Get invite details by token
// @Tags Auth
// @Produce json
// @Param token query string true "Invite token"
// @Success 200 {object} inviteInfoResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 410 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/invite [get]
func inviteInfoHandler(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		httputil.RespondError(w, http.StatusBadRequest, "token is required")
		return
	}

	inv, err := invite.FindByToken(r.Context(), token)
	if err != nil {
		if err == invite.ErrInviteNotFound {
			httputil.RespondError(w, http.StatusNotFound, "invite not found")
			return
		}
		httputil.RespondError(w, http.StatusInternalServerError, "failed to fetch invite")
		return
	}

	status := inviteStatus(inv)
	resp := inviteInfoResponse{
		Email:       inv.Email,
		WorkspaceID: inv.WorkspaceID.Hex(),
		Role:        inv.Role,
		ExpiresAt:   inv.ExpiresAt,
		Status:      status,
		AcceptedAt:  inv.AcceptedAt,
	}

	if ws, err := workspace.FindByID(r.Context(), inv.WorkspaceID); err == nil && ws != nil {
		resp.Workspace = ws.Name
	}

	httputil.RespondJSON(w, http.StatusOK, resp)
}

func inviteStatus(inv *invite.Invite) string {
	now := time.Now().UTC()
	if inv.AcceptedAt != nil {
		return invite.StatusAccepted
	}
	if inv.ExpiresAt.Before(now) {
		return invite.StatusExpired
	}
	return invite.StatusPending
}
