package workspaces

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/permissions"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/mail"
)

const defaultInviteTTL = 7 * 24 * time.Hour

func RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/api/v1/workspaces").Subrouter()
	r.Use(middlewares.Auth)
	r.HandleFunc("", listWorkspacesHandler).Methods("GET")
	r.HandleFunc("", createWorkspaceHandler).Methods("POST")

	withWorkspace := r.PathPrefix("/{workspaceId}").Subrouter()
	withWorkspace.Use(middlewares.RequireWorkspace("workspaceId"))
	withWorkspace.Handle("/invites", middlewares.RequirePermission(permissions.MemberInvite)(http.HandlerFunc(createInviteHandler))).Methods("POST")
	withWorkspace.HandleFunc("/members", listMembersHandler).Methods("GET")
}

// ListWorkspaces godoc
// @Summary List workspaces the current user can access
// @Tags Workspaces
// @Produce json
// @Security BearerAuth
// @Success 200 {array} workspaceMembershipResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces [get]
func listWorkspacesHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	memberships, err := membership.ListUserWorkspaces(r.Context(), authCtx.UserID)
	if err != nil {
		log4v.WithError(err).Error("failed to list memberships")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list workspaces")
		return
	}
	if len(memberships) == 0 {
		httputil.RespondJSON(w, http.StatusOK, []workspaceMembershipResponse{})
		return
	}

	workspaceIDs := make([]primitive.ObjectID, 0, len(memberships))
	seen := make(map[primitive.ObjectID]struct{})
	for _, m := range memberships {
		if _, exists := seen[m.WorkspaceID]; exists {
			continue
		}
		seen[m.WorkspaceID] = struct{}{}
		workspaceIDs = append(workspaceIDs, m.WorkspaceID)
	}

	wsMap, err := workspace.FindByIDs(r.Context(), workspaceIDs)
	if err != nil {
		log4v.WithError(err).Error("failed to load workspaces for memberships")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list workspaces")
		return
	}

	resp := make([]workspaceMembershipResponse, 0, len(memberships))
	for _, m := range memberships {
		ws := wsMap[m.WorkspaceID]
		if ws == nil {
			continue
		}
		resp = append(resp, workspaceMembershipResponse{
			WorkspaceID:   ws.ID.Hex(),
			WorkspaceName: ws.Name,
			WorkspaceSlug: ws.Slug,
			Role:          m.Role,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, resp)
}

// CreateWorkspace godoc
// @Summary Create a workspace and owner membership
// @Tags Workspaces
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body createWorkspaceRequest true "Workspace payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces [post]
func createWorkspaceHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req createWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		httputil.RespondError(w, http.StatusBadRequest, "workspace name is required")
		return
	}

	ws := &workspace.Workspace{
		Name:    req.Name,
		Slug:    workspace.NormalizeSlug(req.Name),
		OwnerID: authCtx.UserID,
	}

	if err := workspace.Create(r.Context(), ws); err != nil {
		if errors.Is(err, workspace.ErrWorkspaceExists) {
			httputil.RespondError(w, http.StatusConflict, "workspace already exists")
			return
		}
		log4v.WithError(err).Error("failed to create workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create workspace")
		return
	}

	m := &membership.Membership{
		WorkspaceID: ws.ID,
		UserID:      authCtx.UserID,
		Role:        membership.RoleOwner,
	}
	if err := membership.Create(r.Context(), m); err != nil && !errors.Is(err, membership.ErrMembershipExists) {
		log4v.WithError(err).Warn("failed to create owner membership for workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create workspace membership")
		return
	}

	httputil.RespondJSON(w, http.StatusCreated, map[string]interface{}{
		"workspace": ws,
		"role":      m.Role,
	})
}

// ListMembers godoc
// @Summary List members in a workspace (paginated)
// @Tags Workspaces
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param page query int false "Page number (starting at 1)"
// @Param pageSize query int false "Page size (max 100)"
// @Param q query string false "Search by name or email (case-insensitive)"
// @Param roles query string false "Comma separated roles (owner,admin,member)"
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

	roles := parseCommaList(r.URL.Query().Get("roles"))
	statuses := parseCommaList(r.URL.Query().Get("statuses"))

	validRoles := map[string]bool{
		membership.RoleOwner: true,
		membership.RoleAdmin: true,
		membership.RoleMember: true,
	}
	roles = filterList(roles, validRoles)

	validStatuses := map[string]bool{
		user.StatusActive:  true,
		user.StatusInvited: true,
	}
	statuses = filterList(statuses, validStatuses)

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
		items = append(items, memberResponse{
			ID:           m.ID.Hex(),
			WorkspaceID:  m.WorkspaceID.Hex(),
			UserID:       m.UserID.Hex(),
			UserName:     m.User.Name,
			UserEmail:    m.User.Email,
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

	// create membership placeholder so invited users surface in member list
	if err := membership.Create(r.Context(), &membership.Membership{
		WorkspaceID: authCtx.WorkspaceID,
		UserID:      invitee.ID,
		Role:        role,
	}); err != nil && !errors.Is(err, membership.ErrMembershipExists) {
		log4v.WithError(err).Warn("failed to create membership for invitee")
	}

	if err := sendInviteEmail(inv.Email, inv.Token, req.Role); err != nil {
		log4v.WithError(err).Error("failed to send invite email")
		httputil.RespondError(w, http.StatusInternalServerError, "could not send invite email")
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

func parseCommaList(val string) []string {
	val = strings.TrimSpace(val)
	if val == "" {
		return []string{}
	}
	parts := strings.Split(val, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func filterList(list []string, allowed map[string]bool) []string {
	if len(list) == 0 {
		return list
	}
	out := make([]string, 0, len(list))
	for _, val := range list {
		if allowed[val] {
			out = append(out, val)
		}
	}
	return out
}

func sendInviteEmail(email, token, role string) error {
	host := os.Getenv("SMTP_SERVER")
	portStr := os.Getenv("SMTP_PORT")
	username := os.Getenv("EMAIL_SENDER")
	password := os.Getenv("EMAIL_PWD")
	from := username

	port, _ := strconv.Atoi(portStr)

	client, err := mail.NewClient(mail.Config{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	})
	if err != nil {
		return err
	}

	subject := "APADCode portal invite"
	body := fmt.Sprintf("You have been invited to APADCode portal as %s.\n\nUse this link to accept: %s\n", role, token)
	return client.Send([]string{email}, subject, body)
}
