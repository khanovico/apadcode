package tests

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/utils"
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
	if req.ProblemCount <= 0 {
		httputil.RespondError(w, http.StatusBadRequest, "problemCount is required")
		return
	}
	if req.DurationMinutes <= 0 {
		httputil.RespondError(w, http.StatusBadRequest, "durationMinutes is required")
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

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = testtemplate.StatusDraft
	}
	if status != testtemplate.StatusActive && status != testtemplate.StatusDraft {
		httputil.RespondError(w, http.StatusBadRequest, "invalid status")
		return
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
		ProblemCount:           req.ProblemCount,
		DurationMinutes:        req.DurationMinutes,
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
// @Param sort query string false "Sort field: name, problemCount, durationMinutes, updatedAt"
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
			testtemplate.StatusActive: true,
		})
	}

	tracks, err := parseObjectIDList(utils.ParseCommaList(r.URL.Query().Get("track")))
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid track id")
		return
	}

	allowedSort := map[string]string{
		"name":            "name",
		"problemcount":    "problemCount",
		"durationminutes": "durationMinutes",
		"updatedat":       "updatedAt",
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
	if req.ProblemCount <= 0 {
		httputil.RespondError(w, http.StatusBadRequest, "problemCount is required")
		return
	}
	if req.DurationMinutes <= 0 {
		httputil.RespondError(w, http.StatusBadRequest, "durationMinutes is required")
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

	status := strings.ToLower(strings.TrimSpace(req.Status))
	if status == "" {
		status = testtemplate.StatusDraft
	}
	if status != testtemplate.StatusActive && status != testtemplate.StatusDraft {
		httputil.RespondError(w, http.StatusBadRequest, "invalid status")
		return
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
		"problemCount":            req.ProblemCount,
		"durationMinutes":         req.DurationMinutes,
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
		ProblemCount:           t.ProblemCount,
		DurationMinutes:        t.DurationMinutes,
		AIVoice:                t.AIVoiceID,
		Instructions:           t.Instructions,
		ScoringAgenda:          t.ScoringAgendaID,
		ScoringCriteria:        t.ScoringCriteriaIDs,
		AllowInterviewerResult: t.AllowInterviewerResult,
		Status:                 t.Status,
		UpdatedAtUnix:          t.UpdatedAt.Unix(),
		CreatedAtUnix:          t.CreatedAt.Unix(),
	}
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
