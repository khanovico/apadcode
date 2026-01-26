package auth

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/s3"
)

// UploadUserAvatar godoc
// @Summary Upload user avatar
// @Tags Auth
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Avatar image file"
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/me/avatar [post]
func uploadUserAvatarHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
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
	key := fmt.Sprintf("users/%s/avatar_%d%s", authCtx.UserID.Hex(), timestamp, ext)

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
		log4v.WithError(err).Error("failed to upload user avatar to S3")
		httputil.RespondError(w, http.StatusInternalServerError, "could not upload avatar")
		return
	}

	// Store the S3 key in the user (we'll serve it through a proxy endpoint)
	coll := dbmongo.GetDatabase().Collection("users")
	update := bson.M{"avatarUrl": key, "updatedAt": time.Now().UTC()}
	_, err = coll.UpdateByID(r.Context(), authCtx.UserID, bson.M{"$set": update})
	if err != nil {
		log4v.WithError(err).Error("failed to update user with avatar URL")
		// Don't fail the request, the file is already uploaded
	}

	// Return clean URL
	cleanURL := "/api/v1/auth/me/avatar"
	httputil.RespondJSON(w, http.StatusOK, map[string]string{
		"url": cleanURL,
		"key": key,
	})
}

// GetUserAvatar godoc
// @Summary Get user avatar (returns presigned URL)
// @Tags Auth
// @Produce text/plain
// @Security BearerAuth
// @Success 200 {string} string "Presigned URL"
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/me/avatar [get]
func getUserAvatarHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	u, err := user.FindByID(r.Context(), authCtx.UserID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch user")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch user")
		return
	}
	if u == nil {
		httputil.RespondError(w, http.StatusUnauthorized, "user not found")
		return
	}

	if u.AvatarURL == "" {
		httputil.RespondError(w, http.StatusNotFound, "avatar not found")
		return
	}

	// u.AvatarURL contains the S3 key - generate presigned URL and return it as plain text
	presignedURL, err := s3.GeneratePresignedURL(r.Context(), u.AvatarURL, 1*time.Hour)
	if err != nil {
		log4v.WithError(err).Error("failed to generate presigned URL for user avatar")
		httputil.RespondError(w, http.StatusInternalServerError, "could not generate avatar URL")
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(presignedURL))
}

// DeleteUserAvatar godoc
// @Summary Delete user avatar
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/me/avatar [delete]
func deleteUserAvatarHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	// Clear avatar URL
	coll := dbmongo.GetDatabase().Collection("users")
	update := bson.M{"avatarUrl": "", "updatedAt": time.Now().UTC()}
	_, err := coll.UpdateByID(r.Context(), authCtx.UserID, bson.M{"$set": update})
	if err != nil {
		log4v.WithError(err).Error("failed to delete user avatar")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete avatar")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]string{"message": "avatar deleted"})
}
