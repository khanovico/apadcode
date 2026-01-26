package workspaces

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/apadlab/portal-backend/models/workspace"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/s3"
)

// UploadWorkspaceLogo godoc
// @Summary Upload workspace logo
// @Tags Workspaces
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param file formData file true "Logo image file"
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/logo [post]
func uploadWorkspaceLogoHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Parse multipart form (max 10MB)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "file is required")
		return
	}
	defer file.Close()

	// Validate file type
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
	if !allowedExts[ext] {
		httputil.RespondError(w, http.StatusBadRequest, "invalid file type. Only images are allowed")
		return
	}

	// Validate file size (max 5MB)
	if header.Size > 5<<20 {
		httputil.RespondError(w, http.StatusBadRequest, "file too large. Maximum size is 5MB")
		return
	}

	// Generate S3 key
	timestamp := time.Now().Unix()
	key := fmt.Sprintf("workspaces/%s/logo_%d%s", authCtx.WorkspaceID.Hex(), timestamp, ext)

	// Determine content type
	contentType := "image/jpeg"
	if ext == ".png" {
		contentType = "image/png"
	} else if ext == ".gif" {
		contentType = "image/gif"
	} else if ext == ".webp" {
		contentType = "image/webp"
	}

	// Upload to S3
	err = s3.UploadFile(r.Context(), key, file, contentType)
	if err != nil {
		log4v.WithError(err).Error("failed to upload workspace logo to S3")
		httputil.RespondError(w, http.StatusInternalServerError, "could not upload logo")
		return
	}

	// Store the S3 key in the workspace (we'll serve it through a proxy endpoint)
	update := bson.M{"logoUrl": key}
	err = workspace.Update(r.Context(), authCtx.WorkspaceID, update)
	if err != nil {
		log4v.WithError(err).Error("failed to update workspace with logo URL")
		// Don't fail the request, the file is already uploaded
	}

	// Return clean URL
	cleanURL := fmt.Sprintf("/api/v1/workspaces/%s/logo", authCtx.WorkspaceID.Hex())
	httputil.RespondJSON(w, http.StatusOK, map[string]string{
		"url": cleanURL,
		"key": key,
	})
}

// GetWorkspaceLogo godoc
// @Summary Get workspace logo (returns presigned URL)
// @Tags Workspaces
// @Produce text/plain
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {string} string "Presigned URL"
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/logo [get]
func getWorkspaceLogoHandler(w http.ResponseWriter, r *http.Request) {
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

	if ws.LogoURL == "" {
		httputil.RespondError(w, http.StatusNotFound, "logo not found")
		return
	}

	// ws.LogoURL contains the S3 key - generate presigned URL and return it as plain text
	presignedURL, err := s3.GeneratePresignedURL(r.Context(), ws.LogoURL, 1*time.Hour)
	if err != nil {
		log4v.WithError(err).Error("failed to generate presigned URL for workspace logo")
		httputil.RespondError(w, http.StatusInternalServerError, "could not generate logo URL")
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(presignedURL))
}

// DeleteWorkspaceLogo godoc
// @Summary Delete workspace logo
// @Tags Workspaces
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/logo [delete]
func deleteWorkspaceLogoHandler(w http.ResponseWriter, r *http.Request) {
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

	// Extract S3 key from logo URL if it exists
	if ws.LogoURL != "" {
		// Try to extract key from presigned URL or direct URL
		// For now, we'll just clear the logoUrl field
		// In production, you might want to parse the URL to get the key
	}

	// Clear logo URL
	update := bson.M{"logoUrl": ""}
	err = workspace.Update(r.Context(), authCtx.WorkspaceID, update)
	if err != nil {
		log4v.WithError(err).Error("failed to delete workspace logo")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete logo")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"message": "logo deleted"})
}
