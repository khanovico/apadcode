package invites

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

const defaultInviteTTL = 7 * 24 * time.Hour

// CreateInvite godoc
// @Summary Create a workspace invite
// @Tags Invites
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
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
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

	// prevent duplicate membership
	existingMembership, err := membership.FindByUserAndWorkspace(r.Context(), invitee.ID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to check existing membership")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create invite")
		return
	}
	if existingMembership != nil {
		httputil.RespondError(w, http.StatusConflict, "user is already a member of this workspace")
		return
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
		Status:      invite.StatusQueued,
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

	if err := ensureInviteEmailQueue(); err != nil {
		log4v.WithError(err).Error("failed to prepare invite email queue")
		if delErr := invite.Delete(r.Context(), inv.ID, authCtx.WorkspaceID); delErr != nil {
			log4v.WithError(delErr).Warn("failed to rollback invite after queue failure")
		}
		httputil.RespondError(w, http.StatusInternalServerError, "could not queue invite email")
		return
	}

	payload, err := json.Marshal(queues.InviteEmailJob{
		InviteID:    inv.ID.Hex(),
		WorkspaceID: authCtx.WorkspaceID.Hex(),
	})
	if err != nil {
		log4v.WithError(err).Error("failed to serialize invite email job")
		if delErr := invite.Delete(r.Context(), inv.ID, authCtx.WorkspaceID); delErr != nil {
			log4v.WithError(delErr).Warn("failed to rollback invite after queue failure")
		}
		httputil.RespondError(w, http.StatusInternalServerError, "could not queue invite email")
		return
	}

	if err := rmq.Publish(r.Context(), payload, rmq.PublishOptions{
		Exchange:   "",
		RoutingKey: queues.InviteEmailQueue,
	}); err != nil {
		log4v.WithError(err).Error("failed to publish invite email job")
		if delErr := invite.Delete(r.Context(), inv.ID, authCtx.WorkspaceID); delErr != nil {
			log4v.WithError(delErr).Warn("failed to rollback invite after queue failure")
		}
		httputil.RespondError(w, http.StatusInternalServerError, "could not queue invite email")
		return
	}

	// create membership placeholder so invited users surface in member list
	if err := membership.Create(r.Context(), &membership.Membership{
		WorkspaceID: authCtx.WorkspaceID,
		UserID:      invitee.ID,
		Role:        role,
	}); err != nil && !errors.Is(err, membership.ErrMembershipExists) {
		log4v.WithError(err).Warn("failed to create membership for invitee")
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

func ensureInviteEmailQueue() error {
	ch, err := rmq.GetChannel()
	if err != nil {
		return err
	}
	defer rmq.CloseChannel(ch)

	_, err = rmq.DeclareQueue(ch, queues.InviteEmailQueue, true, false, false, false, nil)
	return err
}
