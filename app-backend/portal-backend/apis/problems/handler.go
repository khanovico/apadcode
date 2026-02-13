package problems

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
	"github.com/apadlab/portal-backend/utils"
)

// CreateProblem godoc
// @Summary Create a problem in a workspace
// @Tags Workspaces
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param payload body problemRequest true "Problem payload"
// @Success 200 {object} problemResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems [post]
func createProblemHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req problemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		httputil.RespondError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.TimeLimit <= 0 {
		req.TimeLimit = 60
	}

	status := strings.ToLower(req.Status)
	if status != problem.StatusPublished {
		status = problem.StatusDraft
	}
	if status == problem.StatusPublished && !hasValidSamplePair(req.Samples) {
		httputil.RespondError(w, http.StatusBadRequest, "at least one input/output sample is required to publish")
		return
	}

	p := &problem.Problem{
		WorkspaceID: authCtx.WorkspaceID,
		Status:      status,
		Version:     1,
		Title:       req.Title,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		TimeLimit:   req.TimeLimit,
		Description: req.Description,
		InputSpec:   req.InputSpec,
		OutputSpec:  req.OutputSpec,
		Constraints: req.Constraints,
		CreatedBy:   authCtx.UserID,
		Samples:     make([]problem.Sample, 0, len(req.Samples)),
		Languages:   normalizeProblemLanguages(req.Languages),
	}
	for _, s := range req.Samples {
		p.Samples = append(p.Samples, problem.Sample{Input: s["input"], Output: s["output"]})
	}

	if err := problem.Create(r.Context(), p); err != nil {
		log4v.WithError(err).Error("failed to create problem")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create problem")
		return
	}

	respondProblem(w, p)
}

// ListProblems godoc
// @Summary List problems in a workspace (paginated)
// @Tags Problems
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param page query int false "Page number (starting at 1)"
// @Param pageSize query int false "Page size (max 100)"
// @Param q query string false "Search by title (case-insensitive)"
// @Param tags query string false "Comma separated tags"
// @Param difficulty query string false "Comma separated difficulty"
// @Param status query string false "Comma separated status (draft,published)"
// @Param sort query string false "Sort field: title, difficulty, status, timeLimitMinutes, updatedAt"
// @Param dir query string false "Sort direction: asc or desc"
// @Param latest query bool false "Only return latest version per root problem"
// @Success 200 {object} paginatedProblemsResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems [get]
func listProblemsHandler(w http.ResponseWriter, r *http.Request) {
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
			problem.StatusDraft:     true,
			problem.StatusPublished: true,
		})
	}

	allowedSort := map[string]string{
		"title":            "title",
		"difficulty":       "difficulty",
		"status":           "status",
		"timelimitminutes": "timeLimitMinutes",
		"updatedat":        "updatedAt",
	}
	sortField := "updatedAt"
	if sortBy != "" {
		if mapped, ok := allowedSort[strings.ToLower(sortBy)]; ok {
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

	params := problem.ListParams{
		WorkspaceID: authCtx.WorkspaceID,
		Search:      strings.TrimSpace(r.URL.Query().Get("q")),
		Tags:        utils.ParseCommaList(r.URL.Query().Get("tags")),
		Difficulty:  utils.ParseCommaList(r.URL.Query().Get("difficulty")),
		Statuses:    statuses,
		Skip:        skip,
		Limit:       pageSize,
		Sort:        bson.D{{Key: sortField, Value: dirVal}},
	}

	latestOnly := strings.ToLower(r.URL.Query().Get("latest"))
	var items []problem.Problem
	var total int64
	var err error
	if latestOnly == "1" || latestOnly == "true" {
		items, total, err = problem.ListLatest(r.Context(), params)
	} else {
		items, total, err = problem.List(r.Context(), params)
	}
	if err != nil {
		log4v.WithError(err).Error("failed to list problems")
		httputil.RespondError(w, http.StatusInternalServerError, "could not list problems")
		return
	}

	resp := make([]problemResponse, 0, len(items))
	for _, p := range items {
		resp = append(resp, toProblemResponse(&p))
	}

	totalPages := int64(0)
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}

	httputil.RespondJSON(w, http.StatusOK, paginatedProblemsResponse{
		Items:      resp,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	})
}

// GetProblem godoc
// @Summary Get a problem by ID
// @Tags Problems
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Success 200 {object} problemResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId} [get]
func getProblemHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	p, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to get problem")
		httputil.RespondError(w, http.StatusInternalServerError, "could not get problem")
		return
	}
	if p == nil {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	respondProblem(w, p)
}

// GetProblemDeletionGuard godoc
// @Summary Check whether a problem can be deleted
// @Tags Problems
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Success 200 {object} deletionGuardResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId}/delete-check [get]
func getProblemDeleteGuardHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	guard, err := problem.GetDeleteGuard(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to resolve problem delete guard")
		httputil.RespondError(w, http.StatusInternalServerError, "could not check delete guard")
		return
	}
	if !guard.Found {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	response := deletionGuardResponse{
		CanDelete:         guard.PendingCandidates == 0,
		PendingCandidates: guard.PendingCandidates,
	}
	if guard.PendingCandidates > 0 {
		response.Message = problemDeleteBlockedMessage(guard.PendingCandidates, guard.PendingTests)
	}

	httputil.RespondJSON(w, http.StatusOK, response)
}

// UpdateProblem godoc
// @Summary Update a problem by ID
// @Tags Problems
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Param payload body problemRequest true "Problem payload"
// @Success 200 {object} problemResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId} [put]
func updateProblemHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	var req problemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		httputil.RespondError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.TimeLimit <= 0 {
		req.TimeLimit = 60
	}

	current, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch problem for update")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update problem")
		return
	}
	if current == nil {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	update := bson.M{
		"title":            req.Title,
		"difficulty":       req.Difficulty,
		"tags":             req.Tags,
		"timeLimitMinutes": req.TimeLimit,
		"description":      req.Description,
		"inputSpec":        req.InputSpec,
		"outputSpec":       req.OutputSpec,
		"constraints":      req.Constraints,
		"samples":          req.Samples,
	}
	if req.Languages != nil {
		update["languages"] = normalizeProblemLanguages(req.Languages)
	}

	if req.Status != "" {
		status := strings.ToLower(req.Status)
		if status != problem.StatusDraft && status != problem.StatusPublished {
			httputil.RespondError(w, http.StatusBadRequest, "invalid status")
			return
		}
		if status == problem.StatusPublished && !hasValidSamplePair(req.Samples) {
			httputil.RespondError(w, http.StatusBadRequest, "at least one input/output sample is required to publish")
			return
		}
		update["status"] = status
		if status == problem.StatusPublished && current.Version == 0 {
			update["version"] = 1
		}
	}

	if err := problem.Update(r.Context(), problemID, authCtx.WorkspaceID, update); err != nil {
		log4v.WithError(err).Error("failed to update problem")
		httputil.RespondError(w, http.StatusInternalServerError, "could not update problem")
		return
	}

	p, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil || p == nil {
		httputil.RespondError(w, http.StatusInternalServerError, "problem updated but could not fetch")
		return
	}

	respondProblem(w, p)
}

// CreateProblemVersion godoc
// @Summary Create a new version of a problem
// @Tags Problems
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Param status query string false "Target status: draft or published"
// @Param payload body problemRequest true "Problem payload"
// @Success 200 {object} problemResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId}/versions [post]
func createProblemVersionHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	current, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch problem for version")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create version")
		return
	}
	if current == nil {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	var req problemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		httputil.RespondError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.TimeLimit <= 0 {
		req.TimeLimit = 60
	}

	status := strings.ToLower(r.URL.Query().Get("status"))
	if status != problem.StatusPublished {
		status = problem.StatusDraft
	}
	if status == problem.StatusPublished && !hasValidSamplePair(req.Samples) {
		httputil.RespondError(w, http.StatusBadRequest, "at least one input/output sample is required to publish")
		return
	}

	rootID := current.ID
	if current.ParentID != nil {
		rootID = *current.ParentID
	}

	nextVersion, err := problem.NextVersion(r.Context(), authCtx.WorkspaceID, rootID)
	if err != nil {
		log4v.WithError(err).Error("failed to compute next version")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create version")
		return
	}

	newProblem := &problem.Problem{
		WorkspaceID: authCtx.WorkspaceID,
		ParentID:    &rootID,
		Status:      status,
		Version:     nextVersion,
		Title:       req.Title,
		Difficulty:  req.Difficulty,
		Tags:        req.Tags,
		TimeLimit:   req.TimeLimit,
		Description: req.Description,
		InputSpec:   req.InputSpec,
		OutputSpec:  req.OutputSpec,
		Constraints: req.Constraints,
		CreatedBy:   authCtx.UserID,
		Samples:     make([]problem.Sample, 0, len(req.Samples)),
		Languages:   normalizeProblemLanguages(req.Languages),
	}
	for _, s := range req.Samples {
		newProblem.Samples = append(newProblem.Samples, problem.Sample{Input: s["input"], Output: s["output"]})
	}

	if err := problem.Create(r.Context(), newProblem); err != nil {
		log4v.WithError(err).Error("failed to create problem version")
		httputil.RespondError(w, http.StatusInternalServerError, "could not create version")
		return
	}

	respondProblem(w, newProblem)
}

// PublishProblem godoc
// @Summary Publish a draft problem
// @Tags Problems
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Success 200 {object} problemResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId}/publish [put]
func publishProblemHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	current, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch problem for publish")
		httputil.RespondError(w, http.StatusInternalServerError, "could not publish problem")
		return
	}
	if current == nil {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}
	if current.Status == problem.StatusPublished {
		respondProblem(w, current)
		return
	}
	if !hasValidSampleModel(current.Samples) {
		httputil.RespondError(w, http.StatusBadRequest, "at least one input/output sample is required to publish")
		return
	}

	update := bson.M{"status": problem.StatusPublished}
	if current.Version == 0 {
		update["version"] = 1
	}
	if err := problem.Update(r.Context(), problemID, authCtx.WorkspaceID, update); err != nil {
		log4v.WithError(err).Error("failed to publish problem")
		httputil.RespondError(w, http.StatusInternalServerError, "could not publish problem")
		return
	}

	p, err := problem.FindByID(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil || p == nil {
		httputil.RespondError(w, http.StatusInternalServerError, "problem published but could not fetch")
		return
	}

	respondProblem(w, p)
}

// DeleteProblem godoc
// @Summary Delete a problem by ID
// @Tags Problems
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param problemId path string true "Problem ID"
// @Success 204
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 403 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 409 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/problems/{problemId} [delete]
func deleteProblemHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	idHex := vars["problemId"]
	if idHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}
	problemID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problemId")
		return
	}

	guard, err := problem.GetDeleteGuard(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to resolve problem delete guard")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete problem")
		return
	}
	if !guard.Found {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}
	if guard.PendingCandidates > 0 {
		httputil.RespondError(w, http.StatusConflict, problemDeleteBlockedMessage(guard.PendingCandidates, guard.PendingTests))
		return
	}

	deleted, err := problem.Delete(r.Context(), problemID, authCtx.WorkspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to delete problem")
		httputil.RespondError(w, http.StatusInternalServerError, "could not delete problem")
		return
	}
	if !deleted {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func respondProblem(w http.ResponseWriter, p *problem.Problem) {
	httputil.RespondJSON(w, http.StatusOK, toProblemResponse(p))
}

func toProblemResponse(p *problem.Problem) problemResponse {
	samples := make([]map[string]string, 0, len(p.Samples))
	for _, s := range p.Samples {
		samples = append(samples, map[string]string{"input": s.Input, "output": s.Output})
	}
	languages := make([]problemLanguageResponse, 0, len(p.Languages))
	for _, lang := range p.Languages {
		if strings.TrimSpace(lang.Language) == "" || strings.TrimSpace(lang.Code) == "" {
			continue
		}
		languages = append(languages, problemLanguageResponse{
			Language: lang.Language,
			Code:     lang.Code,
		})
	}
	parentID := ""
	if p.ParentID != nil {
		parentID = p.ParentID.Hex()
	}
	status := p.Status
	if status == "" {
		status = problem.StatusDraft
	}
	version := p.Version
	if version == 0 {
		version = 1
	}
	return problemResponse{
		ID:            p.ID.Hex(),
		WorkspaceID:   p.WorkspaceID.Hex(),
		ParentID:      parentID,
		Title:         p.Title,
		Status:        status,
		Version:       version,
		Difficulty:    p.Difficulty,
		Tags:          p.Tags,
		TimeLimit:     p.TimeLimit,
		Description:   p.Description,
		InputSpec:     p.InputSpec,
		OutputSpec:    p.OutputSpec,
		Constraints:   p.Constraints,
		Samples:       samples,
		Languages:     languages,
		UpdatedAtUnix: p.UpdatedAt.Unix(),
		CreatedAtUnix: p.CreatedAt.Unix(),
	}
}

func hasValidSamplePair(samples []map[string]string) bool {
	for _, sample := range samples {
		if strings.TrimSpace(sample["input"]) != "" && strings.TrimSpace(sample["output"]) != "" {
			return true
		}
	}
	return false
}

func hasValidSampleModel(samples []problem.Sample) bool {
	for _, sample := range samples {
		if strings.TrimSpace(sample.Input) != "" && strings.TrimSpace(sample.Output) != "" {
			return true
		}
	}
	return false
}

func normalizeProblemLanguages(items []problemLanguageRequest) []problem.ProblemLanguage {
	if len(items) == 0 {
		return []problem.ProblemLanguage{}
	}

	out := make([]problem.ProblemLanguage, 0, len(items))
	seen := make(map[string]int, len(items))
	for _, item := range items {
		lang := strings.ToLower(strings.TrimSpace(item.Language))
		if lang == "" || strings.TrimSpace(item.Code) == "" {
			continue
		}
		if idx, ok := seen[lang]; ok {
			out[idx].Language = lang
			out[idx].Code = item.Code
			continue
		}
		seen[lang] = len(out)
		out = append(out, problem.ProblemLanguage{
			Language: lang,
			Code:     item.Code,
		})
	}

	return out
}

func problemDeleteBlockedMessage(
	pendingCandidates int64,
	tests []problem.DeleteGuardPendingTest,
) string {
	if pendingCandidates <= 0 {
		return "cannot delete this problem while candidates are still pending or in progress"
	}

	type blockedTest struct {
		Name string
	}

	blocked := make([]blockedTest, 0, len(tests))
	for _, test := range tests {
		if test.PendingCandidates <= 0 {
			continue
		}
		name := strings.TrimSpace(test.Name)
		if name == "" {
			name = test.ID.Hex()
		}
		blocked = append(blocked, blockedTest{
			Name: name,
		})
	}

	if len(blocked) == 0 {
		if pendingCandidates == 1 {
			return "Cannot delete this problem while 1 candidate is still pending or in progress"
		}
		return fmt.Sprintf("Cannot delete this problem while %d candidates are still pending or in progress", pendingCandidates)
	}

	sort.Slice(blocked, func(i, j int) bool {
		return blocked[i].Name < blocked[j].Name
	})

	limit := 3
	if len(blocked) < limit {
		limit = len(blocked)
	}
	testNames := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		testNames = append(testNames, blocked[i].Name)
	}
	testNamesPart := strings.Join(testNames, ", ")
	if len(blocked) > limit {
		testNamesPart = fmt.Sprintf("%s and %d more", testNamesPart, len(blocked)-limit)
	}

	if pendingCandidates == 1 {
		return fmt.Sprintf("Cannot delete this problem while 1 candidate is still pending or in progress in test: %s", testNamesPart)
	}
	return fmt.Sprintf(
		"Cannot delete this problem while %d candidates are still pending or in progress in tests: %s",
		pendingCandidates,
		testNamesPart,
	)
}
