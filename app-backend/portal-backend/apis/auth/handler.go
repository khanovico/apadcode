package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/middlewares"
	"github.com/apadlab/portal-backend/models/invite"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/permissions"
	"github.com/apadlab/portal-backend/models/user"
	"github.com/apadlab/portal-backend/models/workspace"
	authpkg "github.com/apadlab/portal-backend/pkg/auth"
	emailverification "github.com/apadlab/portal-backend/pkg/auth/email_verification"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
	"github.com/apadlab/portal-backend/pkg/password"
	"github.com/apadlab/portal-backend/pkg/s3"
)

const tokenTTL = 24 * time.Hour

func RegisterRoutes(router *mux.Router) {
	r := router.PathPrefix("/api/v1/auth").Subrouter()
	r.HandleFunc("/signup/verification-code", signupVerificationCodeHandler).Methods("POST")
	r.HandleFunc("/signup", signupHandler).Methods("POST")
	r.HandleFunc("/login", loginHandler).Methods("POST")
	r.HandleFunc("/accept-invite", acceptInviteHandler).Methods("POST")
	r.HandleFunc("/invite", inviteInfoHandler).Methods("GET")

	protected := r.NewRoute().Subrouter()
	protected.Use(middlewares.Auth)
	protected.HandleFunc("/me", meHandler).Methods("GET")
	protected.HandleFunc("/me", updateUserHandler).Methods("PUT")
	protected.HandleFunc("/me/avatar", getUserAvatarHandler).Methods("GET")
	protected.HandleFunc("/me/avatar", uploadUserAvatarHandler).Methods("POST")
	protected.HandleFunc("/me/avatar", deleteUserAvatarHandler).Methods("DELETE")
}

// Signup godoc
// @Summary Create a user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body signupRequest true "Signup payload"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/signup [post]
func signupHandler(w http.ResponseWriter, r *http.Request) {
	var req signupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = emailverification.NormalizeEmail(req.Email)
	req.Name = strings.TrimSpace(req.Name)
	req.VerificationCode = strings.ToUpper(strings.TrimSpace(req.VerificationCode))

	if req.Email == "" || req.Password == "" || req.Name == "" {
		httputil.RespondError(w, http.StatusBadRequest, "name, email, and password are required")
		return
	}
	if !emailverification.IsValidEmailAddress(req.Email) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid email address")
		return
	}
	if len(req.Password) < 8 {
		httputil.RespondError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}
	if req.VerificationCode == "" {
		httputil.RespondError(w, http.StatusBadRequest, "verification code is required")
		return
	}

	ok, err := emailverification.VerifySignupCode(r.Context(), req.Email, req.VerificationCode)
	if err != nil {
		log4v.WithError(err).Error("failed to validate signup verification code")
		httputil.RespondError(w, http.StatusInternalServerError, "could not verify email")
		return
	}
	if !ok {
		httputil.RespondError(w, http.StatusBadRequest, "invalid or expired verification code")
		return
	}

	existing, err := user.FindByEmail(r.Context(), req.Email)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "failed to check user")
		return
	}

	var u *user.User
	if existing != nil {
		u = existing
		if u.PasswordHash != "" {
			if err := password.Check(u.PasswordHash, req.Password); err != nil {
				httputil.RespondError(w, http.StatusUnauthorized, "invalid credentials for existing user")
				return
			}
		} else {
			hash, err := password.Hash(req.Password)
			if err != nil {
				log4v.WithError(err).Error("failed to hash password for existing user")
				httputil.RespondError(w, http.StatusInternalServerError, "could not set password")
				return
			}
			if err := user.UpdatePasswordAndName(r.Context(), u.ID, req.Name, hash); err != nil {
				httputil.RespondError(w, http.StatusInternalServerError, "could not set password")
				return
			}
			u.PasswordHash = hash
			if req.Name != "" {
				u.Name = req.Name
			}
			if err := user.UpdateStatus(r.Context(), u.ID, user.StatusActive); err != nil {
				log4v.WithError(err).Warn("failed to activate existing user during signup")
			}
		}
	} else {
		hash, err := password.Hash(req.Password)
		if err != nil {
			log4v.WithError(err).Error("failed to hash password")
			httputil.RespondError(w, http.StatusInternalServerError, "could not create user")
			return
		}

		u = &user.User{
			Email:        req.Email,
			Name:         req.Name,
			PasswordHash: hash,
			Status:       user.StatusActive,
		}
		if err := user.Create(r.Context(), u); err != nil {
			httputil.RespondError(w, http.StatusInternalServerError, "could not create user")
			return
		}
	}

	memberResp, err := buildWorkspaceMemberships(r.Context(), u.ID)
	if err != nil {
		log4v.WithError(err).Error("failed to list memberships during signup")
		httputil.RespondError(w, http.StatusInternalServerError, "could not load memberships")
		return
	}

	token, err := issueTokenWithWorkspacePerms(u.ID.Hex(), memberResp, tokenTTL)
	if err != nil {
		log4v.WithError(err).Error("failed to sign token")
		httputil.RespondError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httputil.RespondJSON(w, http.StatusCreated, map[string]interface{}{
		"token":       token,
		"user":        u,
		"memberships": memberResp,
	})
}

// SignupVerificationCode godoc
// @Summary Send signup email verification code
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body signupVerificationCodeRequest true "Verification request"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/signup/verification-code [post]
func signupVerificationCodeHandler(w http.ResponseWriter, r *http.Request) {
	var req signupVerificationCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = emailverification.NormalizeEmail(req.Email)
	if req.Email == "" {
		httputil.RespondError(w, http.StatusBadRequest, "email is required")
		return
	}
	if !emailverification.IsValidEmailAddress(req.Email) {
		httputil.RespondError(w, http.StatusBadRequest, "invalid email address")
		return
	}

	meta, err := emailverification.SendSignupCode(r.Context(), req.Email)
	if err != nil {
		log4v.WithError(err).Error("failed to send signup verification code")
		httputil.RespondError(w, http.StatusInternalServerError, "could not send verification code")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"message":          "verification code sent",
		"expiresInSeconds": int(meta.CodeTTL.Seconds()),
		"codeLength":       meta.CodeLength,
	})
}

// Login godoc
// @Summary Authenticate a user
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body loginRequest true "Login payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Router /api/v1/auth/login [post]
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	if req.Email == "" || req.Password == "" {
		httputil.RespondError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	u, err := user.FindByEmail(r.Context(), req.Email)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}
	if u == nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	if u.Status != user.StatusActive {
		httputil.RespondError(w, http.StatusUnauthorized, "account not active")
		return
	}

	if err := password.Check(u.PasswordHash, req.Password); err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	memberResp, err := buildWorkspaceMemberships(r.Context(), u.ID)
	if err != nil {
		log4v.WithError(err).Error("failed to list memberships during login")
		httputil.RespondError(w, http.StatusInternalServerError, "failed to load memberships")
		return
	}

	token, err := issueTokenWithWorkspacePerms(u.ID.Hex(), memberResp, tokenTTL)
	if err != nil {
		log4v.WithError(err).Error("failed to sign token")
		httputil.RespondError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"token":       token,
		"user":        u,
		"memberships": memberResp,
	})
}

// AcceptInvite godoc
// @Summary Accept a workspace invite (create account if needed)
// @Tags Auth
// @Accept json
// @Produce json
// @Param payload body acceptInviteRequest true "Accept invite payload"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 410 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/accept-invite [post]
func acceptInviteHandler(w http.ResponseWriter, r *http.Request) {
	var req acceptInviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Token = strings.TrimSpace(req.Token)
	req.Name = strings.TrimSpace(req.Name)

	if req.Token == "" || req.Password == "" {
		httputil.RespondError(w, http.StatusBadRequest, "token and password are required")
		return
	}

	inv, err := invite.FindByToken(r.Context(), req.Token)
	if err != nil {
		if errors.Is(err, invite.ErrInviteNotFound) {
			httputil.RespondError(w, http.StatusNotFound, "invite not found")
			return
		}
		httputil.RespondError(w, http.StatusInternalServerError, "failed to fetch invite")
		return
	}

	if time.Now().UTC().After(inv.ExpiresAt) {
		httputil.RespondError(w, http.StatusGone, "invite expired")
		return
	}

	if inv.AcceptedAt != nil {
		httputil.RespondError(w, http.StatusConflict, "invite already accepted")
		return
	}

	var u *user.User
	u, err = user.FindByEmail(r.Context(), inv.Email)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}

	if u == nil {
		if req.Name == "" {
			httputil.RespondError(w, http.StatusBadRequest, "name is required to accept invite")
			return
		}
		// Fallback path: user should have been created during invite issuance.
		hash, err := password.Hash(req.Password)
		if err != nil {
			log4v.WithError(err).Error("failed to hash password for invite acceptance")
			httputil.RespondError(w, http.StatusInternalServerError, "could not create account")
			return
		}
		u = &user.User{
			Email:        inv.Email,
			Name:         req.Name,
			PasswordHash: hash,
			Status:       user.StatusActive,
		}
		if err := user.Create(r.Context(), u); err != nil {
			httputil.RespondError(w, http.StatusInternalServerError, "could not create account")
			return
		}
	} else {
		if u.PasswordHash == "" {
			if req.Password == "" {
				httputil.RespondError(w, http.StatusBadRequest, "password is required")
				return
			}
			hash, err := password.Hash(req.Password)
			if err != nil {
				httputil.RespondError(w, http.StatusInternalServerError, "could not set password")
				return
			}
			if err := user.UpdatePasswordAndName(r.Context(), u.ID, req.Name, hash); err != nil {
				httputil.RespondError(w, http.StatusInternalServerError, "could not set password")
				return
			}
			if err := user.UpdateStatus(r.Context(), u.ID, user.StatusActive); err != nil {
				log4v.WithError(err).Warn("failed to update user status to active")
			}
			u.PasswordHash = hash
			if req.Name != "" {
				u.Name = req.Name
			}
		} else {
			if err := password.Check(u.PasswordHash, req.Password); err != nil {
				httputil.RespondError(w, http.StatusUnauthorized, "invalid credentials for invite")
				return
			}
		}
	}

	m, err := membership.FindByUserAndWorkspace(r.Context(), u.ID, inv.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "failed to check membership")
		return
	}

	if m == nil {
		m = &membership.Membership{
			WorkspaceID: inv.WorkspaceID,
			UserID:      u.ID,
			Role:        inv.Role,
		}
		if err := membership.Create(r.Context(), m); err != nil && !errors.Is(err, membership.ErrMembershipExists) {
			httputil.RespondError(w, http.StatusInternalServerError, "could not add membership")
			return
		}
	}

	if err := invite.MarkAccepted(r.Context(), inv.ID); err != nil {
		log4v.WithError(err).Warn("failed to mark invite accepted")
	}

	// Ensure status is active after acceptance.
	if u.Status != user.StatusActive {
		if err := user.UpdateStatus(r.Context(), u.ID, user.StatusActive); err != nil {
			log4v.WithError(err).Warn("failed to mark user active after invite acceptance")
		} else {
			u.Status = user.StatusActive
		}
	}

	ws, err := workspace.FindByID(r.Context(), inv.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch workspace for invite acceptance")
		httputil.RespondError(w, http.StatusInternalServerError, "could not load workspace")
		return
	}
	if ws == nil {
		httputil.RespondError(w, http.StatusGone, "workspace no longer exists")
		return
	}

	memberResp, _ := buildWorkspaceMemberships(r.Context(), u.ID)
	token, err := issueTokenWithWorkspacePerms(u.ID.Hex(), memberResp, tokenTTL)
	if err != nil {
		log4v.WithError(err).Error("failed to sign token")
		httputil.RespondError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, map[string]interface{}{
		"token":     token,
		"user":      u,
		"workspace": ws,
		"role":      m.Role,
	})
}

// Me godoc
// @Summary Get the current authenticated user and workspace context
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} httputil.ErrorResponse
// @Router /api/v1/auth/me [get]
func meHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	u, err := user.FindByID(r.Context(), authCtx.UserID)
	if err != nil {
		httputil.RespondError(w, http.StatusInternalServerError, "failed to fetch user")
		return
	}
	if u == nil {
		httputil.RespondError(w, http.StatusUnauthorized, "user not found")
		return
	}

	// Convert avatarUrl (S3 key) to presigned URL if it exists
	if u.AvatarURL != "" {
		presignedURL, err := s3.GeneratePresignedURL(r.Context(), u.AvatarURL, 1*time.Hour)
		if err != nil {
			log4v.WithError(err).Warn("failed to generate presigned URL for user avatar")
			// Continue without avatar URL rather than failing the request
		} else {
			u.AvatarURL = presignedURL
		}
	}

	resp := map[string]interface{}{
		"user": u,
	}
	if !authCtx.WorkspaceID.IsZero() {
		resp["workspaceId"] = authCtx.WorkspaceID.Hex()
		resp["role"] = authCtx.Role
	}

	httputil.RespondJSON(w, http.StatusOK, resp)
}

func buildWorkspaceMemberships(ctx context.Context, userID primitive.ObjectID) ([]workspaceMembershipResponse, error) {
	memberships, err := membership.ListUserWorkspaces(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(memberships) == 0 {
		return []workspaceMembershipResponse{}, nil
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

	wsMap, err := workspace.FindByIDs(ctx, workspaceIDs)
	if err != nil {
		return nil, err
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

	return resp, nil
}

// UpdateUser godoc
// @Summary Update current user profile
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payload body updateUserRequest true "Update payload"
// @Success 200 {object} user.User
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/auth/me [put]
func updateUserHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.UserID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req updateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	u, err := user.FindByID(r.Context(), authCtx.UserID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch user")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch user")
		return
	}
	if u == nil {
		httputil.RespondError(w, http.StatusNotFound, "user not found")
		return
	}

	update := bson.M{}
	if req.Name != "" {
		update["name"] = strings.TrimSpace(req.Name)
	}
	if req.AvatarURL != "" {
		update["avatarUrl"] = strings.TrimSpace(req.AvatarURL)
	}
	if req.Password != "" {
		if len(req.Password) < 8 {
			httputil.RespondError(w, http.StatusBadRequest, "password must be at least 8 characters")
			return
		}
		hash, err := password.Hash(req.Password)
		if err != nil {
			log4v.WithError(err).Error("failed to hash password")
			httputil.RespondError(w, http.StatusInternalServerError, "could not update password")
			return
		}
		update["passwordHash"] = hash
	}

	if len(update) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	// Handle password separately using UpdatePasswordAndName
	name := ""
	passHash := ""
	if n, ok := update["name"].(string); ok {
		name = n
		delete(update, "name")
	}
	if p, ok := update["passwordHash"].(string); ok {
		passHash = p
		delete(update, "passwordHash")
	}

	// Update password and/or name if provided
	if name != "" || passHash != "" {
		if err := user.UpdatePasswordAndName(r.Context(), authCtx.UserID, name, passHash); err != nil {
			log4v.WithError(err).Error("failed to update user password/name")
			httputil.RespondError(w, http.StatusInternalServerError, "could not update user")
			return
		}
	}

	// Update other fields (avatar) directly
	if len(update) > 0 {
		coll := dbmongo.GetDatabase().Collection("users")
		update["updatedAt"] = time.Now().UTC()
		_, err := coll.UpdateByID(r.Context(), authCtx.UserID, bson.M{"$set": update})
		if err != nil {
			log4v.WithError(err).Error("failed to update user")
			httputil.RespondError(w, http.StatusInternalServerError, "could not update user")
			return
		}
	}

	updated, err := user.FindByID(r.Context(), authCtx.UserID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch updated user")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch updated user")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, updated)
}

func issueTokenWithWorkspacePerms(userID string, memberships []workspaceMembershipResponse, ttl time.Duration) (string, error) {
	workspacePerms := make([]authpkg.WorkspacePermClaim, 0, len(memberships))
	for _, m := range memberships {
		perms := permissions.List(m.Role)
		workspacePerms = append(workspacePerms, authpkg.WorkspacePermClaim{
			WorkspaceID: m.WorkspaceID,
			Perms:       perms,
		})
	}
	return authpkg.GenerateToken(userID, []string{}, workspacePerms, ttl)
}
