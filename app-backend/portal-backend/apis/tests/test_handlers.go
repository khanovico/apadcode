package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/utils"
)

const (
    maxProblemPerTestEnvKey  = "MAX_PROBLEM_PER_TEST"
    maxCriteriaPerTestEnvKey = "MAX_CRITERIA_PER_TEST"
)

var (
	maxProblemsPerTestOnce sync.Once
	maxProblemsPerTest     int

	maxCriteriaPerTestOnce sync.Once
	maxCriteriaPerTest     int
)

// CreateTest godoc
// @Summary Create a test template in a workspace
// @Tags Tests
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param payload body testRequest true "Test payload"
// @Success 200 {object} testResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests [post]
func createTestHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req testRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		httputil.RespondError(w, http.StatusBadRequest, "name is required")
		return
	}

	trackID, err := parseObjectID(req.Track)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid track id")
		return
	}
	aiVoiceID, err := parseOptionalObjectID(req.AIVoice)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid ai voice id")
		return
	}
	scoringAgendaID, err := parseOptionalObjectID(req.ScoringAgenda)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid scoring agenda id")
		return
	}
	scoringCriteriaIDs, err := parseObjectIDList(req.ScoringCriteria)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid scoring criteria id")
		return
	}
	if err := validateCriteriaCount(scoringCriteriaIDs); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	problemIDs, err := parseObjectIDList(req.ProblemIDs)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problem id")
		return
	}
	if len(problemIDs) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "problemIds is required")
		return
	}
	if err := validateProblemCount(problemIDs); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = testtemplate.StatusDraft
	}
	if status != testtemplate.StatusPublic && status != testtemplate.StatusDraft && status != testtemplate.StatusActive {
		httputil.RespondError(w, http.StatusBadRequest, "invalid status")
		return
	}
	if status == testtemplate.StatusActive {
		status = testtemplate.StatusPublic
	}

	allowResults := true
	if req.AllowInterviewerResult != nil {
		allowResults = *req.AllowInterviewerResult
	}

	t := &testtemplate.TestTemplate{
		WorkspaceID:            authCtx.WorkspaceID,
		Name:                   req.Name,
		Description:            strings.TrimSpace(req.Description),
		Tags:                   req.Tags,
		TrackID:                trackID,
		ProblemIDs:             problemIDs,
		AIVoiceID:              aiVoiceID,
		Instructions:           strings.TrimSpace(req.Instructions),
		ScoringAgendaID:        scoringAgendaID,
		ScoringCriteriaIDs:     scoringCriteriaIDs,
		AllowInterviewerResult: allowResults,
		Status:                 status,
	}

	if err := testtemplate.Create(r.Context(), t); err != nil {
		log4v.WithError(err).Error("failed to create test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create test")
		return
	}

	respondTest(w, t)
}

// ListTests godoc
// @Summary List test templates in a workspace (paginated)
// @Tags Tests
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param page query int false "Page number (starting at 1)"
// @Param pageSize query int false "Page size (max 100)"
// @Param q query string false "Search by name (case-insensitive)"
// @Param track query string false "Comma separated track IDs"
// @Param status query string false "Comma separated status (draft,active)"
// @Param sort query string false "Sort field: name, updatedAt"
// @Param dir query string false "Sort direction: asc or desc"
// @Success 200 {object} paginatedTestsResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests [get]
func listTestsHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	page := int64(1)
	pageSize := int64(20)
	sortBy := strings.ToLower(r.URL.Query().Get("sort"))
	sortDir := strings.ToLower(r.URL.Query().Get("dir"))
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

	statuses := utils.ParseCommaList(r.URL.Query().Get("status"))
	if len(statuses) > 0 {
		statuses = utils.FilterList(statuses, map[string]bool{
			testtemplate.StatusDraft:  true,
			testtemplate.StatusPublic: true,
			testtemplate.StatusActive: true,
		})
	}

	if len(statuses) > 0 {
		hasPublic := false
		hasActive := false
		for _, status := range statuses {
			if status == testtemplate.StatusPublic {
				hasPublic = true
			}
			if status == testtemplate.StatusActive {
				hasActive = true
			}
		}
		if hasPublic {
			statuses = append(statuses, testtemplate.StatusActive)
		}
		if hasActive {
			statuses = append(statuses, testtemplate.StatusPublic)
		}
	}

	tracks, err := parseObjectIDList(utils.ParseCommaList(r.URL.Query().Get("track")))
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	allowedSort := map[string]string{
		"name":      "name",
		"updatedat": "updatedAt",
	}
	sortField := "updatedAt"
	if sortBy != "" {
		if mapped, ok := allowedSort[sortBy]; ok {
			sortField = mapped
		}
	}
	dirVal := -1
	if sortField != "updatedAt" {
		dirVal = 1
	}
	if sortDir == "desc" {
		dirVal = -1
	}
	if sortDir == "asc" {
		dirVal = 1
	}

	tests, total, err := testtemplate.List(r.Context(), testtemplate.ListParams{
		WorkspaceID: authCtx.WorkspaceID,
		Search:      strings.TrimSpace(r.URL.Query().Get("q")),
		TrackIDs:    tracks,
		Statuses:    statuses,
		Skip:        skip,
		Limit:       pageSize,
		Sort:        bson.D{{Key: sortField, Value: dirVal}},
	})
	if err != nil {
		log4v.WithError(err).Error("failed to list tests")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list tests")
		return
	}

	respItems := make([]testResponse, 0, len(tests))
	for _, t := range tests {
		respItems = append(respItems, toTestResponse(&t))
	}

	totalPages := int64(1)
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	httputil.RespondJSON(w, http.StatusOK, paginatedTestsResponse{
		Items:      respItems,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetTest godoc
// @Summary Get a test template in a workspace
// @Tags Tests
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Success 200 {object} testResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId} [get]
func getTestHandler(w http.ResponseWriter, r *http.Request) {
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

	t, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if t == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	respondTest(w, t)
}

// UpdateTest godoc
// @Summary Update a test template in a workspace
// @Tags Tests
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Param payload body testRequest true "Test payload"
// @Success 200 {object} testResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId} [put]
func updateTestHandler(w http.ResponseWriter, r *http.Request) {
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

	var req testRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		httputil.RespondError(w, http.StatusBadRequest, "name is required")
		return
	}

	trackID, err := parseObjectID(req.Track)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid track id")
		return
	}
	aiVoiceID, err := parseOptionalObjectID(req.AIVoice)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid ai voice id")
		return
	}
	scoringAgendaID, err := parseOptionalObjectID(req.ScoringAgenda)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid scoring agenda id")
		return
	}
	scoringCriteriaIDs, err := parseObjectIDList(req.ScoringCriteria)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid scoring criteria id")
		return
	}
	if err := validateCriteriaCount(scoringCriteriaIDs); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}
	problemIDs, err := parseObjectIDList(req.ProblemIDs)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problem id")
		return
	}
	if len(problemIDs) == 0 {
		httputil.RespondError(w, http.StatusBadRequest, "problemIds is required")
		return
	}
	if err := validateProblemCount(problemIDs); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = testtemplate.StatusDraft
	}
	if status != testtemplate.StatusPublic && status != testtemplate.StatusDraft && status != testtemplate.StatusActive {
		httputil.RespondError(w, http.StatusBadRequest, "invalid status")
		return
	}
	if status == testtemplate.StatusActive {
		status = testtemplate.StatusPublic
	}

	allowResults := true
	if req.AllowInterviewerResult != nil {
		allowResults = *req.AllowInterviewerResult
	}

	update := bson.M{
		"name":                    req.Name,
		"description":             strings.TrimSpace(req.Description),
		"tags":                    req.Tags,
		"trackId":                 trackID,
		"problemIds":              problemIDs,
		"aiVoiceId":               aiVoiceID,
		"instructions":            strings.TrimSpace(req.Instructions),
		"scoringAgendaId":         scoringAgendaID,
		"scoringCriteriaIds":      scoringCriteriaIDs,
		"allowInterviewerResults": allowResults,
		"status":                  status,
	}

	if err := testtemplate.Update(r.Context(), testID, authCtx.WorkspaceID, update); err != nil {
		log4v.WithError(err).Error("failed to update test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update test")
		return
	}

	t, err := testtemplate.FindByID(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to load updated test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if t == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	respondTest(w, t)
}

// GetTestDeletionGuard godoc
// @Summary Check whether a test can be deleted
// @Tags Tests
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Success 200 {object} deletionGuardResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId}/delete-check [get]
func getTestDeleteGuardHandler(w http.ResponseWriter, r *http.Request) {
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

	found, pendingCandidates, err := testtemplate.GetDeleteGuard(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to resolve test delete guard")
		httputil.RespondError(w, http.StatusInternalServerError, "could not check delete guard")
		return
	}
	if !found {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	response := deletionGuardResponse{
		CanDelete:         pendingCandidates == 0,
		PendingCandidates: pendingCandidates,
	}
	if pendingCandidates > 0 {
		response.Message = testDeleteBlockedMessage(pendingCandidates)
	}

	httputil.RespondJSON(w, http.StatusOK, response)
}

// DeleteTest godoc
// @Summary Delete a test template in a workspace
// @Tags Tests
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param testId path string true "Test ID"
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/tests/{testId} [delete]
func deleteTestHandler(w http.ResponseWriter, r *http.Request) {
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

	found, pendingCandidates, err := testtemplate.GetDeleteGuard(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to resolve test delete guard")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete test")
		return
	}
	if !found {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}
	if pendingCandidates > 0 {
		httputil.RespondError(w, http.StatusConflict, testDeleteBlockedMessage(pendingCandidates))
		return
	}

	deleted, err := testtemplate.Delete(r.Context(), testID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to delete test")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete test")
		return
	}
	if !deleted {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondTest(w http.ResponseWriter, t *testtemplate.TestTemplate) {
	httputil.RespondJSON(w, http.StatusOK, toTestResponse(t))
}

func toTestResponse(t *testtemplate.TestTemplate) testResponse {
	return testResponse{
		ID:                     t.ID,
		WorkspaceID:            t.WorkspaceID,
		Name:                   t.Name,
		Description:            t.Description,
		Tags:                   t.Tags,
		Track:                  t.TrackID,
		ProblemIDs:             t.ProblemIDs,
		AIVoice:                t.AIVoiceID,
		Instructions:           t.Instructions,
		ScoringAgenda:          t.ScoringAgendaID,
		ScoringCriteria:        t.ScoringCriteriaIDs,
		AllowInterviewerResult: t.AllowInterviewerResult,
		Status:                 normalizeStatus(t.Status),
		UpdatedAtUnix:          t.UpdatedAt.Unix(),
		CreatedAtUnix:          t.CreatedAt.Unix(),
	}
}

func normalizeStatus(status string) string {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == testtemplate.StatusActive {
		return testtemplate.StatusPublic
	}
	return status
}

func maxProblemsPerTestLimit() int {
	maxProblemsPerTestOnce.Do(func() {
		raw := strings.TrimSpace(os.Getenv(maxProblemPerTestEnvKey))
		if raw == "" {
			maxProblemsPerTest = 0
			return
		}

		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			log4v.WithField("env", maxProblemPerTestEnvKey).
				WithField("value", raw).
				Warn("Invalid MAX_PROBLEM_PER_TEST; problem limit check is disabled")
			maxProblemsPerTest = 0
			return
		}

		maxProblemsPerTest = limit
	})

	return maxProblemsPerTest
}

func maxCriteriaPerTestLimit() int {
	maxCriteriaPerTestOnce.Do(func() {
		raw := strings.TrimSpace(os.Getenv(maxCriteriaPerTestEnvKey))
		if raw == "" {
			maxCriteriaPerTest = 0
			return
		}

		limit, err := strconv.Atoi(raw)
		if err != nil || limit <= 0 {
			log4v.WithField("env", maxCriteriaPerTestEnvKey).
				WithField("value", raw).
				Warn("Invalid MAX_CRITERIA_PER_TEST; scoring criteria limit check is disabled")
			maxCriteriaPerTest = 0
			return
		}

		maxCriteriaPerTest = limit
	})

	return maxCriteriaPerTest
}

func validateProblemCount(problemIDs []primitive.ObjectID) error {
	limit := maxProblemsPerTestLimit()
	if limit <= 0 {
		return nil
	}
	if len(problemIDs) <= limit {
		return nil
	}
	return fmt.Errorf("a test can include at most %d problems", limit)
}

func validateCriteriaCount(criteriaIDs []primitive.ObjectID) error {
	limit := maxCriteriaPerTestLimit()
	if limit <= 0 {
		return nil
	}
	if len(criteriaIDs) <= limit {
		return nil
	}
	return fmt.Errorf("a test can include at most %d scoring criteria", limit)
}

func parseObjectID(value string) (primitive.ObjectID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return primitive.NilObjectID, primitive.ErrInvalidHex
	}
	return primitive.ObjectIDFromHex(value)
}

func parseOptionalObjectID(value string) (primitive.ObjectID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return primitive.NilObjectID, nil
	}
	return primitive.ObjectIDFromHex(value)
}

func parseObjectIDList(values []string) ([]primitive.ObjectID, error) {
	out := make([]primitive.ObjectID, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		id, err := primitive.ObjectIDFromHex(value)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func testDeleteBlockedMessage(pendingCandidates int64) string {
	if pendingCandidates == 1 {
		return "cannot delete this test while 1 candidate is still pending or in progress"
	}
	return fmt.Sprintf("cannot delete this test while %d candidates are still pending or in progress", pendingCandidates)
}
