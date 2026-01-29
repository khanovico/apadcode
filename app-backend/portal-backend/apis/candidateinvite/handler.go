package candidateinvite

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/queues"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/pkg/rmq"
)

// CreateCandidateInvites godoc
// @Summary Create candidate invites for a test
// @Tags Candidate Invites
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Param payload body createCandidateInvitesRequest true "Candidate invites payload"
// @Success 200 {object} createCandidateInvitesResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId}/invites [post]
func CreateCandidateInvitesHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idHex := mux.Vars(r)["testId"]
	testID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid test id")
		return
	}

	// Verify test exists and belongs to workspace
	test, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	var req createCandidateInvitesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if len(req.Emails) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "emails are required")
		return
	}

	// Normalize emails and remove duplicates
	emailSet := make(map[string]bool)
	normalizedEmails := make([]string, 0, len(req.Emails))
	for _, email := range req.Emails {
		email = strings.TrimSpace(strings.ToLower(email))
		if email == "" {
			continue
		}
		if !emailSet[email] {
			emailSet[email] = true
			normalizedEmails = append(normalizedEmails, email)
		}
	}

	if len(normalizedEmails) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "at least one valid email is required")
		return
	}

	if err := ensureCandidateInviteEmailQueue(); err != nil {
		log4v.WithError(err).Error("failed to prepare candidate invite email queue")
		httputil.RespondError(w, http.StatusInternalServerError, "could not queue candidate invites")
		return
	}

	// Create invites with unique invite codes
	invites := make([]*candidateinvite.CandidateInvite, 0, len(normalizedEmails))
	for _, email := range normalizedEmails {
		inviteCode := candidateinvite.GenerateInviteCode(authCtx.WorkspaceID)
		allowResults := test.AllowInterviewerResult
		invites = append(invites, &candidateinvite.CandidateInvite{
			WorkspaceID:            authCtx.WorkspaceID,
			TestID:                 testID,
			CandidateEmail:         email,
			InviteCode:             inviteCode,
			Status:                 candidateinvite.StatusQueued,
			AllowInterviewerResults: &allowResults,
			CreatedBy:              authCtx.UserID,
		})
	}

	// Try to create all invites
	// If there are duplicates, we'll handle them gracefully
	err = candidateinvite.CreateMany(r.Context(), invites)
	if err != nil && err != candidateinvite.ErrCandidateInviteExists {
		log4v.WithError(err).Error("failed to create candidate invites")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create invites")
		return
	}

	// If there were duplicates, try creating them one by one to get partial success
	if err == candidateinvite.ErrCandidateInviteExists {
		created := 0
		failed := 0
		createdInvites := make([]*candidateinvite.CandidateInvite, 0)

		for _, inv := range invites {
			// Check for active invite and regenerate invite code if needed
			existing, checkErr := candidateinvite.FindActiveByTestAndEmail(r.Context(), inv.WorkspaceID, inv.TestID, inv.CandidateEmail)
			if checkErr != nil {
				log4v.WithError(checkErr).Error("failed to check for existing invite")
				failed++
				continue
			}
			if existing != nil {
				failed++
				continue
			}

			// Generate new invite code for retry
			inv.InviteCode = candidateinvite.GenerateInviteCode(authCtx.WorkspaceID)
			err := candidateinvite.Create(r.Context(), inv)
			if err != nil {
				if err == candidateinvite.ErrCandidateInviteExists {
					failed++
				} else if mongodriver.IsDuplicateKeyError(err) {
					// Invite code collision, try once more with new code
					inv.InviteCode = candidateinvite.GenerateInviteCode(authCtx.WorkspaceID)
					err = candidateinvite.Create(r.Context(), inv)
					if err != nil {
						log4v.WithError(err).Error("failed to create candidate invite after retry")
						failed++
					} else {
						created++
						createdInvites = append(createdInvites, inv)
					}
				} else {
					log4v.WithError(err).Error("failed to create candidate invite")
					failed++
				}
			} else {
				created++
				createdInvites = append(createdInvites, inv)
			}
		}

		response := createCandidateInvitesResponse{
			Invites: make([]candidateInviteResponse, 0, len(createdInvites)),
			Created: created,
			Failed:  failed,
		}

		for _, inv := range createdInvites {
			if err := publishCandidateInviteEmail(r.Context(), inv); err != nil {
				log4v.WithError(err).WithField("inviteId", inv.ID.Hex()).Warn("failed to queue candidate invite email")
				_ = candidateinvite.UpdateStatus(r.Context(), inv.ID, inv.WorkspaceID, candidateinvite.StatusFailed)
				response.Failed++
				response.Created--
				continue
			}
			response.Invites = append(response.Invites, candidateInviteResponse{
				ID:             inv.ID,
				WorkspaceID:    inv.WorkspaceID,
				TestID:         inv.TestID,
				CandidateEmail: inv.CandidateEmail,
				InviteCode:     inv.InviteCode,
				Status:         inv.Status,
				CreatedAtUnix:  inv.CreatedAt.Unix(),
				UpdatedAtUnix:  inv.UpdatedAt.Unix(),
			})
		}

		httputil.RespondJSON(w, http.StatusOK, response)
		return
	}

	// All invites created successfully
	response := createCandidateInvitesResponse{
		Invites: make([]candidateInviteResponse, 0, len(invites)),
		Created: len(invites),
		Failed:  0,
	}

	for _, inv := range invites {
		if err := publishCandidateInviteEmail(r.Context(), inv); err != nil {
			log4v.WithError(err).WithField("inviteId", inv.ID.Hex()).Warn("failed to queue candidate invite email")
			_ = candidateinvite.UpdateStatus(r.Context(), inv.ID, inv.WorkspaceID, candidateinvite.StatusFailed)
			response.Failed++
			response.Created--
			continue
		}
		response.Invites = append(response.Invites, candidateInviteResponse{
			ID:             inv.ID,
			WorkspaceID:    inv.WorkspaceID,
			TestID:         inv.TestID,
			CandidateEmail: inv.CandidateEmail,
			InviteCode:     inv.InviteCode,
			Status:         inv.Status,
			CreatedAtUnix:  inv.CreatedAt.Unix(),
			UpdatedAtUnix:  inv.UpdatedAt.Unix(),
		})
	}

	httputil.RespondJSON(w, http.StatusOK, response)
}

// ListCandidateInvites godoc
// @Summary List candidate invites for a test (paginated)
// @Tags Candidate Invites
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Param page query int false "Page number (starting at 1)"
// @Param pageSize query int false "Page size (max 100)"
// @Param statuses query string false "Comma separated statuses (queued,pending,sent,in_progress,evaluating,finished,failed,cancelled)"
// @Param sort query string false "Sort field: candidateEmail, status, createdAt"
// @Param dir query string false "Sort direction: asc or desc"
// @Success 200 {object} paginatedCandidateInvitesResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId}/invites [get]
func ListCandidateInvitesHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	idHex := mux.Vars(r)["testId"]
	testID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid test id")
		return
	}

	// Verify test exists and belongs to workspace
	test, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	// Parse pagination parameters
	page := int64(1)
	pageSize := int64(20)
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
	skip := (page - 1) * pageSize

	// Parse status filters
	statuses := []string{}
	if statusParam := r.URL.Query().Get("statuses"); statusParam != "" {
		statusList := strings.Split(statusParam, ",")
		validStatuses := map[string]bool{
			candidateinvite.StatusPending:    true,
			candidateinvite.StatusQueued:     true,
			candidateinvite.StatusSent:       true,
			candidateinvite.StatusInProgress: true,
			candidateinvite.StatusEvaluating: true,
			candidateinvite.StatusFinished:   true,
			candidateinvite.StatusFailed:     true,
			candidateinvite.StatusCancelled:  true,
		}
		for _, s := range statusList {
			s = strings.TrimSpace(s)
			if validStatuses[s] {
				statuses = append(statuses, s)
			}
		}
	}

	// Parse sorting
	sortBy := strings.ToLower(r.URL.Query().Get("sort"))
	sortDir := strings.ToLower(r.URL.Query().Get("dir"))
	allowedSort := map[string]string{
		"candidateemail": "candidateEmail",
		"status":         "status",
		"createdat":      "createdAt",
	}
	sortField := "createdAt"
	if sortBy != "" {
		if mapped, ok := allowedSort[sortBy]; ok {
			sortField = mapped
		}
	}
	dirVal := -1
	if sortField != "createdAt" {
		dirVal = 1
	}
	if sortDir == "desc" {
		dirVal = -1
	}
	if sortDir == "asc" {
		dirVal = 1
	}

	params := candidateinvite.ListParams{
		WorkspaceID: authCtx.WorkspaceID,
		TestID:      &testID,
		Statuses:    statuses,
		Skip:        skip,
		Limit:       pageSize,
		Sort:        bson.D{{Key: sortField, Value: dirVal}},
	}

	invites, total, err := candidateinvite.ListByWorkspacePaginated(r.Context(), params)
	if err != nil {
		log4v.WithError(err).Error("failed to list candidate invites")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list invites")
		return
	}

	response := make([]candidateInviteResponse, 0, len(invites))
	for _, inv := range invites {
		response = append(response, candidateInviteResponse{
			ID:             inv.ID,
			WorkspaceID:    inv.WorkspaceID,
			TestID:         inv.TestID,
			CandidateEmail: inv.CandidateEmail,
			InviteCode:     inv.InviteCode,
			Status:         inv.Status,
			Result:         inv.Result,
			Transcript:     inv.Transcript,
			CreatedAtUnix:  inv.CreatedAt.Unix(),
			UpdatedAtUnix:  inv.UpdatedAt.Unix(),
		})
	}

	totalPages := int64(0)
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	httputil.RespondJSON(w, http.StatusOK, paginatedCandidateInvitesResponse{
		Items:      response,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	})
}

func ensureCandidateInviteEmailQueue() error {
	ch, err := rmq.GetChannel()
	if err != nil {
		return err
	}
	defer rmq.CloseChannel(ch)

	_, err = rmq.DeclareQueue(ch, queues.CandidateInviteEmailQueue, true, false, false, false, nil)
	return err
}

func publishCandidateInviteEmail(ctx context.Context, inv *candidateinvite.CandidateInvite) error {
	payload, err := json.Marshal(queues.CandidateInviteEmailJob{
		InviteID:    inv.ID.Hex(),
		WorkspaceID: inv.WorkspaceID.Hex(),
	})
	if err != nil {
		return err
	}
	return rmq.Publish(ctx, payload, rmq.PublishOptions{
		Exchange:   "",
		RoutingKey: queues.CandidateInviteEmailQueue,
	})
}

// CancelCandidateInvite godoc
// @Summary Cancel a candidate invite
// @Tags Candidate Invites
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Param inviteId path string true "Invite ID"
// @Success 200 {object} candidateInviteResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId}/invites/{inviteId}/cancel [post]
func CancelCandidateInviteHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	testIDHex := vars["testId"]
	inviteIDHex := vars["inviteId"]

	testID, err := primitive.ObjectIDFromHex(testIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid test id")
		return
	}

	inviteID, err := primitive.ObjectIDFromHex(inviteIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid invite id")
		return
	}

	// Verify test exists and belongs to workspace
	test, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	// Verify invite exists and belongs to workspace and test
	invite, err := candidateinvite.FindByID(r.Context(), inviteID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return
	}
	if invite == nil {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}
	if invite.TestID != testID {
		httputil.RespondError(w, http.StatusBadRequest, "invite does not belong to this test")
		return
	}

	// Update status to cancelled
	err = candidateinvite.UpdateStatus(r.Context(), inviteID, authCtx.WorkspaceID, candidateinvite.StatusCancelled)
	if err != nil {
		log4v.WithError(err).Error("failed to cancel invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not cancel invite")
		return
	}

	// Fetch updated invite
	updatedInvite, err := candidateinvite.FindByID(r.Context(), inviteID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get updated invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch updated invite")
		return
	}

	response := candidateInviteResponse{
		ID:             updatedInvite.ID,
		WorkspaceID:    updatedInvite.WorkspaceID,
		TestID:         updatedInvite.TestID,
		CandidateEmail: updatedInvite.CandidateEmail,
		InviteCode:     updatedInvite.InviteCode,
		Status:         updatedInvite.Status,
		CreatedAtUnix:  updatedInvite.CreatedAt.Unix(),
		UpdatedAtUnix:  updatedInvite.UpdatedAt.Unix(),
	}

	httputil.RespondJSON(w, http.StatusOK, response)
}
