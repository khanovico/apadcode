package members

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/permissions"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/s3"
	"github.com/apadlab/portal-backend/utils"
)

// ListMembers godoc
// @Summary List members in a workspace (paginated)
// @Tags Members
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param page query int false "Page number (starting at 1)"
// @Param pageSize query int false "Page size (max 100)"
// @Param q query string false "Search by name or email (case-insensitive)"
// @Param roles query string false "Comma separated roles"
// @Param statuses query string false "Comma separated statuses (active,invited)"
// @Param sort query string false "Sort field: name, email, joinedAt"
// @Param dir query string false "Sort direction: asc or desc"
// @Success 200 {object} paginatedMembersResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/members [get]
func listMembersHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	page := int64(1)
	pageSize := int64(10)
	sortBy := r.URL.Query().Get("sort")
	sortDir := strings.ToLower(r.URL.Query().Get("dir"))
	search := strings.TrimSpace(r.URL.Query().Get("q"))

	if p := r.URL.Query().Get("page"); p != "" {
		if val, err := strconv.ParseInt(p, 10, 64); err == nil && val > 0 {
			page = val
		}
	}
	if ps := r.URL.Query().Get("pageSize"); ps != "" {
		if val, err := strconv.ParseInt(ps, 10, 64); err == nil && val > 0 && val <= 100 {
			pageSize = val
		}
	}

	roles := utils.ParseCommaList(r.URL.Query().Get("roles"))
	statuses := utils.ParseCommaList(r.URL.Query().Get("statuses"))

	validRoles := make(map[string]bool, len(permissions.Roles()))
	for _, role := range permissions.Roles() {
		validRoles[role] = true
	}
	roles = utils.FilterList(roles, validRoles)

	validStatuses := map[string]bool{
		user.StatusActive:  true,
		user.StatusInvited: true,
	}
	statuses = utils.FilterList(statuses, validStatuses)

	if sortBy != "name" && sortBy != "email" && sortBy != "joinedAt" {
		sortBy = "name"
	}
	dirVal := 1
	if sortDir == "desc" {
		dirVal = -1
	}

	skip := (page - 1) * pageSize

	query := membership.MembersQuery{
		Roles:    roles,
		Statuses: statuses,
		Search:   search,
		SortBy:   sortBy,
		SortDir:  dirVal,
		Skip:     skip,
		Limit:    pageSize,
	}

	members, total, err := membership.ListByWorkspaceWithUsers(r.Context(), authCtx.WorkspaceID, query)
	if err != nil {
		log4v.WithError(err).Error("failed to list members")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list members")
		return
	}

	items := make([]memberResponse, 0, len(members))
	for _, m := range members {
		avatarURL := ""
		if m.User.AvatarURL != "" {
			// Convert avatarUrl (S3 key) to presigned URL
			presignedURL, err := s3.GeneratePresignedURL(r.Context(), m.User.AvatarURL, 1*time.Hour)
			if err != nil {
				log4v.WithError(err).Warn("failed to generate presigned URL for user avatar")
			} else {
				avatarURL = presignedURL
			}
		}
		items = append(items, memberResponse{
			ID:           m.ID.Hex(),
			WorkspaceID:  m.WorkspaceID.Hex(),
			UserID:       m.UserID.Hex(),
			UserName:     m.User.Name,
			UserEmail:    m.User.Email,
			AvatarURL:    avatarURL,
			UserStatus:   m.User.Status,
			Role:         m.Role,
			JoinedAtUnix: m.CreatedAt.Unix(),
		})
	}

	totalPages := int64(0)
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	httputil.RespondJSON(w, http.StatusOK, paginatedMembersResponse{
		Items:      items,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	})
}

// ListMemberRoles godoc
// @Summary List supported workspace roles
// @Tags Members
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {object} memberRolesResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/members/roles [get]
func listMemberRolesHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, memberRolesResponse{
		Roles:           permissions.Roles(),
		AssignableRoles: permissions.AssignableRoles(),
	})
}

// UpdateMemberRole godoc
// @Summary Update a workspace member role
// @Tags Members
// @Accept json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param memberId path string true "Membership ID"
// @Param payload body updateMemberRoleRequest true "Role payload"
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/members/{memberId}/role [put]
func updateMemberRoleHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	memberID, ok := parseMemberID(w, r)
	if !ok {
		return
	}

	var req updateMemberRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	nextRole := strings.ToLower(strings.TrimSpace(req.Role))
	if nextRole == "" {
		httputil.RespondError(w, http.StatusBadRequest, "role is required")
		return
	}
	if !permissions.IsAssignableRole(nextRole) {
		httputil.RespondError(w, http.StatusBadRequest, "role is not assignable")
		return
	}

	target, err := membership.FindByID(r.Context(), memberID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to load membership for role update")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update member role")
		return
	}
	if target == nil {
		httputil.RespondError(w, http.StatusNotFound, "member not found")
		return
	}
	if target.UserID == authCtx.UserID {
		httputil.RespondError(w, http.StatusBadRequest, "cannot change your own role")
		return
	}
	if target.Role == membership.RoleOwner {
		httputil.RespondError(w, http.StatusBadRequest, "cannot change owner role")
		return
	}
	if target.Role == nextRole {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	updated, err := membership.UpdateRole(r.Context(), memberID, authCtx.WorkspaceID, nextRole)
	if err != nil {
		log4v.WithError(err).Error("failed to update membership role")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update member role")
		return
	}
	if !updated {
		httputil.RespondError(w, http.StatusNotFound, "member not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// UpdateMemberStatus godoc
// @Summary Update a workspace member status
// @Tags Members
// @Accept json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param memberId path string true "Membership ID"
// @Param payload body updateMemberStatusRequest true "Status payload"
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/members/{memberId}/status [put]
func updateMemberStatusHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	memberID, ok := parseMemberID(w, r)
	if !ok {
		return
	}

	var req updateMemberStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	nextStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if nextStatus != user.StatusActive && nextStatus != user.StatusInvited {
		httputil.RespondError(w, http.StatusBadRequest, "status must be active or invited")
		return
	}

	target, err := membership.FindByID(r.Context(), memberID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to load membership for status update")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update member status")
		return
	}
	if target == nil {
		httputil.RespondError(w, http.StatusNotFound, "member not found")
		return
	}
	if target.UserID == authCtx.UserID {
		httputil.RespondError(w, http.StatusBadRequest, "cannot change your own status")
		return
	}
	if target.Role == membership.RoleOwner {
		httputil.RespondError(w, http.StatusBadRequest, "cannot change owner status")
		return
	}

	targetUser, err := user.FindByID(r.Context(), target.UserID)
	if err != nil {
		log4v.WithError(err).Error("failed to load user for status update")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update member status")
		return
	}
	if targetUser == nil {
		httputil.RespondError(w, http.StatusNotFound, "user not found")
		return
	}
	if targetUser.Status == nextStatus {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := user.UpdateStatus(r.Context(), target.UserID, nextStatus); err != nil {
		log4v.WithError(err).Error("failed to update user status")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update member status")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RemoveMember godoc
// @Summary Remove a workspace member
// @Tags Members
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param memberId path string true "Membership ID"
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/members/{memberId} [delete]
func removeMemberHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	memberID, ok := parseMemberID(w, r)
	if !ok {
		return
	}

	target, err := membership.FindByID(r.Context(), memberID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to load membership for removal")
		httputil.RespondError(w, http.StatusInternalServerError, "could not remove member")
		return
	}
	if target == nil {
		httputil.RespondError(w, http.StatusNotFound, "member not found")
		return
	}
	if target.UserID == authCtx.UserID {
		httputil.RespondError(w, http.StatusBadRequest, "cannot remove yourself")
		return
	}
	if target.Role == membership.RoleOwner {
		httputil.RespondError(w, http.StatusBadRequest, "cannot remove workspace owner")
		return
	}

	deleted, err := membership.DeleteByID(r.Context(), memberID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to delete membership")
		httputil.RespondError(w, http.StatusInternalServerError, "could not remove member")
		return
	}
	if !deleted {
		httputil.RespondError(w, http.StatusNotFound, "member not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseMemberID(w http.ResponseWriter, r *http.Request) (primitive.ObjectID, bool) {
	memberIDHex := strings.TrimSpace(mux.Vars(r)["memberId"])
	if memberIDHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "memberId is required")
		return primitive.NilObjectID, false
	}

	memberID, err := primitive.ObjectIDFromHex(memberIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid memberId")
		return primitive.NilObjectID, false
	}

	return memberID, true
}
