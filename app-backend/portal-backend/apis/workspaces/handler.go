package workspaces

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/testconfig"
	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/s3"
)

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
		
		// Convert logoUrl (S3 key) to presigned URL if it exists
		logoURL := ""
		if ws.LogoURL != "" {
			presignedURL, err := s3.GeneratePresignedURL(r.Context(), ws.LogoURL, 1*time.Hour)
			if err != nil {
				log4v.WithError(err).Warn("failed to generate presigned URL for workspace logo")
				// Continue without logo URL rather than failing the request
			} else {
				logoURL = presignedURL
			}
		}
		
		resp = append(resp, workspaceMembershipResponse{
			WorkspaceID:   ws.ID.Hex(),
			WorkspaceName: ws.Name,
			WorkspaceSlug: ws.Slug,
			Role:          m.Role,
			LogoURL:       logoURL,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, resp)
}

// GetWorkspace godoc
// @Summary Get workspace details
// @Tags Workspaces
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {object} workspace.Workspace
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId} [get]
func getWorkspaceHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	ws, err := workspace.FindByID(r.Context(), authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch workspace")
		return
	}
	if ws == nil {
		httputil.RespondError(w, http.StatusNotFound, "workspace not found")
		return
	}

	// Convert logoUrl (S3 key) to presigned URL if it exists
	if ws.LogoURL != "" {
		presignedURL, err := s3.GeneratePresignedURL(r.Context(), ws.LogoURL, 1*time.Hour)
		if err != nil {
			log4v.WithError(err).Warn("failed to generate presigned URL for workspace logo")
			// Continue without logo URL rather than failing the request
		} else {
			ws.LogoURL = presignedURL
		}
	}

	httputil.RespondJSON(w, http.StatusOK, ws)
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

	cfg := testconfig.DefaultConfig(ws.ID)
	if err := testconfig.Create(r.Context(), cfg); err != nil && !errors.Is(err, testconfig.ErrConfigExists) {
		log4v.WithError(err).Error("failed to create test config for workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create workspace test config")
		return
	}

	httputil.RespondJSON(w, http.StatusCreated, map[string]interface{}{
		"workspace": ws,
		"role":      m.Role,
	})
}

// UpdateWorkspace godoc
// @Summary Update workspace settings
// @Tags Workspaces
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param payload body updateWorkspaceRequest true "Update payload"
// @Success 200 {object} workspace.Workspace
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId} [put]
func updateWorkspaceHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req updateWorkspaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	ws, err := workspace.FindByID(r.Context(), authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch workspace")
		return
	}
	if ws == nil {
		httputil.RespondError(w, http.StatusNotFound, "workspace not found")
		return
	}

	update := bson.M{}
	if req.Name != "" {
		update["name"] = strings.TrimSpace(req.Name)
	}
	if req.Slug != "" {
		slug := strings.TrimSpace(req.Slug)
		slug = strings.ToLower(slug)
		slug = strings.ReplaceAll(slug, " ", "-")
		update["slug"] = slug
	}
	if req.LogoURL != "" {
		update["logoUrl"] = strings.TrimSpace(req.LogoURL)
	}

	if len(update) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	if err := workspace.Update(r.Context(), authCtx.WorkspaceID, update); err != nil {
		log4v.WithError(err).Error("failed to update workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update workspace")
		return
	}

	updated, err := workspace.FindByID(r.Context(), authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch updated workspace")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch updated workspace")
		return
	}

	// Convert logoUrl (S3 key) to presigned URL if it exists
	if updated.LogoURL != "" {
		presignedURL, err := s3.GeneratePresignedURL(r.Context(), updated.LogoURL, 1*time.Hour)
		if err != nil {
			log4v.WithError(err).Warn("failed to generate presigned URL for workspace logo")
			// Continue without logo URL rather than failing the request
		} else {
			updated.LogoURL = presignedURL
		}
	}

	httputil.RespondJSON(w, http.StatusOK, updated)
}
