package problems

import (
	"encoding/json"
	"net/http"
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

	p := &problem.Problem{
		WorkspaceID: authCtx.WorkspaceID,
		Status:      problem.StatusDraft,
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

	params := problem.ListParams{
		WorkspaceID: authCtx.WorkspaceID,
		Search:      strings.TrimSpace(r.URL.Query().Get("q")),
		Tags:        utils.ParseCommaList(r.URL.Query().Get("tags")),
		Difficulty:  utils.ParseCommaList(r.URL.Query().Get("difficulty")),
		Statuses:    statuses,
		Skip:        skip,
		Limit:       pageSize,
		Sort:        bson.D{{Key: "updatedAt", Value: -1}},
	}

	items, total, err := problem.List(r.Context(), params)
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

	if current.Status == problem.StatusPublished {
		version := current.Version
		if version <= 0 {
			version = 1
		}
		draft := &problem.Problem{
			WorkspaceID: authCtx.WorkspaceID,
			ParentID:    &current.ID,
			Status:      problem.StatusDraft,
			Version:     version + 1,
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
		}
		for _, s := range req.Samples {
			draft.Samples = append(draft.Samples, problem.Sample{Input: s["input"], Output: s["output"]})
		}
		if err := problem.Create(r.Context(), draft); err != nil {
			log4v.WithError(err).Error("failed to create draft version")
			httputil.RespondError(w, http.StatusInternalServerError, "could not create draft version")
			return
		}
		respondProblem(w, draft)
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

func respondProblem(w http.ResponseWriter, p *problem.Problem) {
	httputil.RespondJSON(w, http.StatusOK, toProblemResponse(p))
}

func toProblemResponse(p *problem.Problem) problemResponse {
	samples := make([]map[string]string, 0, len(p.Samples))
	for _, s := range p.Samples {
		samples = append(samples, map[string]string{"input": s.Input, "output": s.Output})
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
		UpdatedAtUnix: p.UpdatedAt.Unix(),
		CreatedAtUnix: p.CreatedAt.Unix(),
	}
}
