package workspaces

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/permissions"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

const defaultInviteTTL = 7 * 24 * time.Hour

func RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/api/v1/workspaces").Subrouter()
	r.Use(middlewares.Auth)
	r.Handle("/{workspaceId}/invites", middlewares.RequirePermission(permissions.MemberInvite)(http.HandlerFunc(createInviteHandler))).Methods("POST")
}

// CreateInvite godoc
// @Summary Create a workspace invite
// @Tags Workspaces
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param payload body createInviteRequest true "Invite payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/invites [post]
func createInviteHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	pathWorkspaceID := vars["workspaceId"]
	if pathWorkspaceID == "" || authCtx.WorkspaceID.Hex() != pathWorkspaceID {
		httputil.RespondError(w, http.StatusForbidden, "workspace mismatch")
		return
	}

	var req createInviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" {
		httputil.RespondError(w, http.StatusBadRequest, "email is required")
		return
	}

	role := req.Role
	if role == "" {
		role = membership.RoleMember
	}
	if role != membership.RoleMember && role != membership.RoleAdmin {
		httputil.RespondError(w, http.StatusBadRequest, "role must be member or admin")
		return
	}

	invitee, err := user.FindByEmail(r.Context(), req.Email)
	if err != nil {
		log4v.WithError(err).Error("failed to lookup invitee user")
		httputil.RespondError(w, http.StatusInternalServerError, "could not prepare invite")
		return
	}
	if invitee == nil {
		inviteeName := strings.Split(req.Email, "@")[0]
		invitee = &user.User{
			Email:        req.Email,
			Name:         inviteeName,
			PasswordHash: "",
			Status:       user.StatusInvited,
		}
		if err := user.Create(r.Context(), invitee); err != nil {
			log4v.WithError(err).Error("failed to pre-create invitee user")
			httputil.RespondError(w, http.StatusInternalServerError, "could not prepare invite")
			return
		}
	}

	ttl := defaultInviteTTL
	if req.ExpiresInHours > 0 {
		ttl = time.Duration(req.ExpiresInHours) * time.Hour
	}

	inv := &invite.Invite{
		WorkspaceID: authCtx.WorkspaceID,
		Email:       req.Email,
		Role:        role,
		Token:       uuid.NewString(),
		ExpiresAt:   time.Now().UTC().Add(ttl),
		CreatedBy:   authCtx.UserID,
	}

	if err := invite.Create(r.Context(), inv); err != nil {
		if err == invite.ErrInviteExists {
			httputil.RespondError(w, http.StatusConflict, "invite already exists for this email")
			return
		}
		log4v.WithError(err).Error("failed to create invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create invite")
		return
	}

	httputil.RespondJSON(w, http.StatusCreated, map[string]interface{}{
		"inviteId":    inv.ID.Hex(),
		"token":       inv.Token,
		"workspaceId": inv.WorkspaceID.Hex(),
		"role":        inv.Role,
		"email":       inv.Email,
		"expiresAt":   inv.ExpiresAt,
		"userId":      invitee.ID.Hex(),
	})
}
