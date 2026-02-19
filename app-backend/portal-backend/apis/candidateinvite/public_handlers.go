package candidateinvite

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/auth"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

const candidateInviteTokenTTL = 24 * time.Hour

// GetCandidateInvite godoc
// @Summary Get candidate invite details by invite code
// @Tags Candidate Invites (Public)
// @Accept json
// @Produce json
// @Param inviteCode path string true "Invite code"
// @Success 200 {object} candidateInviteLookupResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/candidate-invites/{inviteCode} [get]
func GetCandidateInviteHandler(w http.ResponseWriter, r *http.Request) {
	inviteCode := strings.TrimSpace(mux.Vars(r)["inviteCode"])
	if inviteCode == "" {
		httputil.RespondError(w, http.StatusBadRequest, "invite code is required")
		return
	}

	workspaceID, err := candidateinvite.ParseInviteCode(inviteCode)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid invite code")
		return
	}

	inv, err := findInviteByCode(r.Context(), inviteCode, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch invite by code")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return
	}
	if inv == nil || !isInviteJoinable(inv.Status) {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, candidateInviteLookupResponse{
		InviteID:       inv.ID.Hex(),
		TestID:         inv.TestID.Hex(),
		TestName:       test.Name,
		CandidateEmail: inv.CandidateEmail,
		Status:         inv.Status,
	})
}

// JoinCandidateInvite godoc
// @Summary Join a candidate invite and issue a session token
// @Tags Candidate Invites (Public)
// @Accept json
// @Produce json
// @Param inviteCode path string true "Invite code"
// @Param payload body candidateInviteJoinRequest true "Join request"
// @Success 200 {object} candidateInviteJoinResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/candidate-invites/{inviteCode}/join [post]
func JoinCandidateInviteHandler(w http.ResponseWriter, r *http.Request) {
	inviteCode := strings.TrimSpace(mux.Vars(r)["inviteCode"])
	if inviteCode == "" {
		httputil.RespondError(w, http.StatusBadRequest, "invite code is required")
		return
	}

	workspaceID, err := candidateinvite.ParseInviteCode(inviteCode)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid invite code")
		return
	}

	var req candidateInviteJoinRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	candidateName := strings.TrimSpace(req.Name)
	if candidateName == "" {
		httputil.RespondError(w, http.StatusBadRequest, "candidate name is required")
		return
	}

	inv, err := findInviteByCode(r.Context(), inviteCode, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch invite by code")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return
	}
	if inv == nil || !isInviteJoinable(inv.Status) {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	token, err := auth.GenerateCandidateInviteToken(
		inv.ID.Hex(),
		inv.InviteCode,
		workspaceID.Hex(),
		inv.TestID.Hex(),
		inv.CandidateEmail,
		candidateName,
		candidateInviteTokenTTL,
	)
	if err != nil {
		log4v.WithError(err).Error("failed to issue invite token")
		httputil.RespondError(w, http.StatusInternalServerError, "could not issue token")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, candidateInviteJoinResponse{
		Token:          token,
		InviteID:       inv.ID.Hex(),
		TestID:         inv.TestID.Hex(),
		TestName:       test.Name,
		CandidateEmail: inv.CandidateEmail,
		CandidateName:  candidateName,
	})
}

// GetCandidateInviteSession godoc
// @Summary Validate a candidate invite session token
// @Tags Candidate Invites (Public)
// @Produce json
// @Security BearerAuth
// @Success 200 {object} candidateInviteSessionResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/candidate-invites/session [get]
func GetCandidateInviteSessionHandler(w http.ResponseWriter, r *http.Request) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		httputil.RespondError(w, http.StatusUnauthorized, "missing Authorization header")
		return
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid Authorization header")
		return
	}

	claims, err := auth.ParseCandidateInviteToken(parts[1])
	if err != nil {
		log4v.WithError(err).Warn("candidate invite token parsing failed")
		httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(claims.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	inviteID, err := primitive.ObjectIDFromHex(claims.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return
	}

	inv, err := candidateinvite.FindByID(r.Context(), inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch invite by id")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return
	}
	if inv == nil || !isInviteActive(inv.Status) {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return
	}

	if claims.InviteCode != inv.InviteCode || !emailsMatch(claims.CandidateEmail, inv.CandidateEmail) {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, candidateInviteSessionResponse{
		InviteID:       inv.ID.Hex(),
		TestID:         inv.TestID.Hex(),
		TestName:       test.Name,
		CandidateEmail: inv.CandidateEmail,
		CandidateName:  claims.CandidateName,
	})
}

// GetCandidateInviteTest godoc
// @Summary Get test details for a candidate invite session
// @Tags Candidate Invites (Public)
// @Produce json
// @Security BearerAuth
// @Success 200 {object} candidateInviteTestResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/candidate-invites/session/test [get]
func GetCandidateInviteTestHandler(w http.ResponseWriter, r *http.Request) {
	claims, inv, ok := validateCandidateInviteToken(w, r)
	if !ok {
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(claims.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	problems, err := problem.FindByIDs(r.Context(), test.ProblemIDs, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch problems for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch problems")
		return
	}

	lookup := make(map[primitive.ObjectID]problem.Problem, len(problems))
	for _, p := range problems {
		lookup[p.ID] = p
	}

	respProblems := make([]candidateInviteTestProblem, 0, len(test.ProblemIDs))
	for _, id := range test.ProblemIDs {
		p, ok := lookup[id]
		if !ok {
			continue
		}
		respProblems = append(respProblems, candidateInviteTestProblem{
			ID:               p.ID.Hex(),
			Title:            p.Title,
			Difficulty:       p.Difficulty,
			TimeLimitMinutes: p.TimeLimit,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, candidateInviteTestResponse{
		TestID:                  test.ID.Hex(),
		TestName:                test.Name,
		Problems:                respProblems,
		AllowInterviewerResults: test.AllowInterviewerResult,
	})
}

// GetCandidateInviteProblem godoc
// @Summary Get a problem for a candidate invite session
// @Tags Candidate Invites (Public)
// @Produce json
// @Security BearerAuth
// @Param problemId path string true "Problem ID"
// @Success 200 {object} candidateInviteProblemResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 404 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/candidate-invites/session/problems/{problemId} [get]
func GetCandidateInviteProblemHandler(w http.ResponseWriter, r *http.Request) {
	claims, inv, ok := validateCandidateInviteToken(w, r)
	if !ok {
		return
	}

	workspaceID, err := primitive.ObjectIDFromHex(claims.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return
	}

	problemIDHex := mux.Vars(r)["problemId"]
	if problemIDHex == "" {
		httputil.RespondError(w, http.StatusBadRequest, "problemId is required")
		return
	}

	problemID, err := primitive.ObjectIDFromHex(problemIDHex)
	if err != nil {
		httputil.RespondError(w, http.StatusBadRequest, "invalid problem id")
		return
	}

	test, err := testtemplate.FindByID(r.Context(), inv.TestID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch test for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch test")
		return
	}
	if test == nil {
		httputil.RespondError(w, http.StatusNotFound, "test not found")
		return
	}

	allowed := false
	for _, id := range test.ProblemIDs {
		if id == problemID {
			allowed = true
			break
		}
	}
	if !allowed {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	p, err := problem.FindByID(r.Context(), problemID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch problem for invite")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch problem")
		return
	}
	if p == nil {
		httputil.RespondError(w, http.StatusNotFound, "problem not found")
		return
	}

	respSamples := make([]candidateInviteProblemSample, 0, len(p.Samples))
	for _, s := range p.Samples {
		respSamples = append(respSamples, candidateInviteProblemSample{
			Input:  s.Input,
			Output: s.Output,
		})
	}
	respLanguages := make([]candidateInviteProblemLanguage, 0, len(p.Languages))
	for _, lang := range p.Languages {
		if strings.TrimSpace(lang.Language) == "" || strings.TrimSpace(lang.Code) == "" {
			continue
		}
		respLanguages = append(respLanguages, candidateInviteProblemLanguage{
			Language: lang.Language,
			Code:     lang.Code,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, candidateInviteProblemResponse{
		ID:               p.ID.Hex(),
		Title:            p.Title,
		Difficulty:       p.Difficulty,
		TimeLimitMinutes: p.TimeLimit,
		Description:      p.Description,
		InputSpec:        p.InputSpec,
		OutputSpec:       p.OutputSpec,
		Constraints:      p.Constraints,
		Tags:             p.Tags,
		Languages:        respLanguages,
		Samples:          respSamples,
	})
}

func isInviteActive(status string) bool {
	switch status {
	case candidateinvite.StatusCancelled, candidateinvite.StatusFailed, candidateinvite.StatusFinished:
		return false
	default:
		return true
	}
}

func isInviteJoinable(status string) bool {
	return strings.TrimSpace(status) == candidateinvite.StatusPending
}

func emailsMatch(a string, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func validateCandidateInviteToken(w http.ResponseWriter, r *http.Request) (*auth.CandidateInviteClaims, *candidateinvite.CandidateInvite, bool) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if header == "" {
		httputil.RespondError(w, http.StatusUnauthorized, "missing Authorization header")
		return nil, nil, false
	}

	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid Authorization header")
		return nil, nil, false
	}

	claims, err := auth.ParseCandidateInviteToken(parts[1])
	if err != nil {
		log4v.WithError(err).Warn("candidate invite token parsing failed")
		httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
		return nil, nil, false
	}

	workspaceID, err := primitive.ObjectIDFromHex(claims.WorkspaceID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid workspace id")
		return nil, nil, false
	}

	inviteID, err := primitive.ObjectIDFromHex(claims.InviteID)
	if err != nil {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid invite id")
		return nil, nil, false
	}

	inv, err := candidateinvite.FindByID(r.Context(), inviteID, workspaceID)
	if err != nil {
		log4v.WithError(err).Error("failed to fetch invite by id")
		httputil.RespondError(w, http.StatusInternalServerError, "could not fetch invite")
		return nil, nil, false
	}
	if inv == nil || !isInviteActive(inv.Status) {
		httputil.RespondError(w, http.StatusNotFound, "invite not found")
		return nil, nil, false
	}

	if claims.InviteCode != inv.InviteCode || !emailsMatch(claims.CandidateEmail, inv.CandidateEmail) {
		httputil.RespondError(w, http.StatusUnauthorized, "invalid token")
		return nil, nil, false
	}

	return claims, inv, true
}

func findInviteByCode(ctx context.Context, inviteCode string, workspaceID primitive.ObjectID) (*candidateinvite.CandidateInvite, error) {
	inv, err := candidateinvite.FindByInviteCode(ctx, inviteCode, workspaceID)
	if err != nil || inv != nil {
		return inv, err
	}

	parts := strings.SplitN(inviteCode, "_", 2)
	if len(parts) != 2 || parts[1] == "" {
		return nil, nil
	}

	return candidateinvite.FindByInviteCode(ctx, parts[1], workspaceID)
}
