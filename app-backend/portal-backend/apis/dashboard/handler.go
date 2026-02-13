package dashboard

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	dashboardmodel "github.com/apadlab/portal-backend/models/dashboard"
	"github.com/apadlab/portal-backend/models/membership"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testtemplate"
	"github.com/apadlab/portal-backend/pkg/contextx"
	httputil "github.com/apadlab/portal-backend/pkg/http"
	"github.com/apadlab/portal-backend/pkg/log4v"
)

// GetDashboardSummary godoc
// @Summary Get dashboard summary metrics for a workspace
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Success 200 {object} dashboardSummaryResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/dashboard/summary [get]
func getDashboardSummaryHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var memberSummary membership.WorkspaceSummary
	var problemSummary problem.WorkspaceSummary
	var testSummary testtemplate.WorkspaceSummary

	eg, ctx := errgroup.WithContext(r.Context())
	eg.Go(func() error {
		var err error
		memberSummary, err = membership.GetWorkspaceSummary(ctx, authCtx.WorkspaceID)
		return err
	})
	eg.Go(func() error {
		var err error
		problemSummary, err = problem.GetWorkspaceSummary(ctx, authCtx.WorkspaceID)
		return err
	})
	eg.Go(func() error {
		var err error
		testSummary, err = testtemplate.GetWorkspaceSummary(ctx, authCtx.WorkspaceID)
		return err
	})

	if err := eg.Wait(); err != nil {
		log4v.WithError(err).WithField("workspaceId", authCtx.WorkspaceID.Hex()).Error("failed to load dashboard summary")
		httputil.RespondError(w, http.StatusInternalServerError, "could not load dashboard summary")
		return
	}

	httputil.RespondJSON(w, http.StatusOK, dashboardSummaryResponse{
		Members: membersSummaryResponse{
			Total:   memberSummary.Total,
			Active:  memberSummary.Active,
			Invited: memberSummary.Invited,
			Owners:  memberSummary.Owners,
			Admins:  memberSummary.Admins,
			Members: memberSummary.Members,
		},
		Problems: problemsSummaryResponse{
			Total:     problemSummary.Total,
			Draft:     problemSummary.Draft,
			Published: problemSummary.Published,
			Easy:      problemSummary.Easy,
			Medium:    problemSummary.Medium,
			Hard:      problemSummary.Hard,
		},
		Tests: testsSummaryResponse{
			Total:              testSummary.Total,
			Draft:              testSummary.Draft,
			Public:             testSummary.Public,
			WithoutProblems:    testSummary.WithoutProblems,
			AvgProblemsPerTest: testSummary.AvgProblemsPerTest,
		},
		GeneratedAt: time.Now().UTC().Unix(),
	})
}

// GetDashboardInviteTrend godoc
// @Summary Get dashboard invite trend metrics
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param bucket query string false "Aggregation bucket: hour, day, week, month"
// @Param metric query string false "Series metric: invites, interviews, both"
// @Param range query int false "Time range in selected bucket units (e.g. last 24 hours)"
// @Success 200 {object} inviteTrendResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/dashboard/invite-trend [get]
func getDashboardInviteTrendHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	bucket := dashboardmodel.BucketDay
	if raw := strings.TrimSpace(r.URL.Query().Get("bucket")); raw != "" {
		switch strings.ToLower(raw) {
		case string(dashboardmodel.BucketHour):
			bucket = dashboardmodel.BucketHour
		case string(dashboardmodel.BucketDay):
			bucket = dashboardmodel.BucketDay
		case string(dashboardmodel.BucketWeek):
			bucket = dashboardmodel.BucketWeek
		case string(dashboardmodel.BucketMonth):
			bucket = dashboardmodel.BucketMonth
		default:
			httputil.RespondError(w, http.StatusBadRequest, "invalid bucket")
			return
		}
	}
	metric := dashboardmodel.MetricBoth
	if raw := strings.TrimSpace(r.URL.Query().Get("metric")); raw != "" {
		switch strings.ToLower(raw) {
		case string(dashboardmodel.MetricBoth):
			metric = dashboardmodel.MetricBoth
		case string(dashboardmodel.MetricInvites):
			metric = dashboardmodel.MetricInvites
		case string(dashboardmodel.MetricInterviews):
			metric = dashboardmodel.MetricInterviews
		default:
			httputil.RespondError(w, http.StatusBadRequest, "invalid metric")
			return
		}
	}
	rangeValue := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("range")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			httputil.RespondError(w, http.StatusBadRequest, "invalid range")
			return
		}
		rangeValue = parsed
	}

	trend, err := dashboardmodel.GetInviteTrend(r.Context(), authCtx.WorkspaceID, bucket, metric, rangeValue)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", authCtx.WorkspaceID.Hex()).Error("failed to load invite trend")
		httputil.RespondError(w, http.StatusInternalServerError, "could not load invite trend")
		return
	}

	points := make([]inviteTrendPointResponse, 0, len(trend.Points))
	for _, point := range trend.Points {
		points = append(points, inviteTrendPointResponse{
			BucketKey:         point.BucketKey,
			BucketStartAtUnix: point.BucketStartAt.UTC().Unix(),
			InvitesSent:       point.InvitesSent,
			InterviewStarts:   point.InterviewStarts,
		})
	}

	httputil.RespondJSON(w, http.StatusOK, inviteTrendResponse{
		Bucket:          string(trend.Bucket),
		Metric:          string(trend.Metric),
		Range:           trend.Range,
		FromUnix:        trend.From.UTC().Unix(),
		ToUnix:          trend.To.UTC().Unix(),
		Points:          points,
		GeneratedAtUnix: trend.Generated.UTC().Unix(),
	})
}

// GetDashboardInsights godoc
// @Summary Get dashboard insight widgets
// @Tags Dashboard
// @Produce json
// @Security BearerAuth
// @Param workspaceId path string true "Workspace ID"
// @Param rangeDays query int false "Lookback window in days (1-365, default 30)"
// @Success 200 {object} insightsResponse
// @Failure 400 {object} httputil.ErrorResponse
// @Failure 401 {object} httputil.ErrorResponse
// @Failure 500 {object} httputil.ErrorResponse
// @Router /api/v1/workspaces/{workspaceId}/dashboard/insights [get]
func getDashboardInsightsHandler(w http.ResponseWriter, r *http.Request) {
	authCtx, ok := contextx.GetAuth(r.Context())
	if !ok || authCtx.WorkspaceID.IsZero() {
		httputil.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	rangeDays := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("rangeDays")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			httputil.RespondError(w, http.StatusBadRequest, "invalid rangeDays")
			return
		}
		rangeDays = parsed
	}

	insights, err := dashboardmodel.GetInsights(r.Context(), authCtx.WorkspaceID, rangeDays)
	if err != nil {
		log4v.WithError(err).WithField("workspaceId", authCtx.WorkspaceID.Hex()).Error("failed to load dashboard insights")
		httputil.RespondError(w, http.StatusInternalServerError, "could not load dashboard insights")
		return
	}

	breakdown := make([]pipelineStatusCountResponse, 0, len(insights.Pipeline.Breakdown))
	for _, item := range insights.Pipeline.Breakdown {
		breakdown = append(breakdown, pipelineStatusCountResponse{
			Status: item.Status,
			Count:  item.Count,
		})
	}

	topTests := make([]topTestResponse, 0, len(insights.TopTests))
	for _, item := range insights.TopTests {
		topTests = append(topTests, topTestResponse{
			TestID:          item.TestID,
			Name:            item.Name,
			TotalInvites:    item.TotalInvites,
			FinishedInvites: item.FinishedInvites,
			CompletionRate:  item.CompletionRate,
			AvgScore:        item.AvgScore,
			LastInviteAt:    item.LastInviteAt.UTC().Unix(),
		})
	}

	httputil.RespondJSON(w, http.StatusOK, insightsResponse{
		FromUnix: insights.From.UTC().Unix(),
		ToUnix:   insights.To.UTC().Unix(),
		Pipeline: pipelineSummaryResponse{
			Total:          insights.Pipeline.Total,
			Queued:         insights.Pipeline.Queued,
			Pending:        insights.Pipeline.Pending,
			Sent:           insights.Pipeline.Sent,
			InProgress:     insights.Pipeline.InProgress,
			Evaluating:     insights.Pipeline.Evaluating,
			Finished:       insights.Pipeline.Finished,
			Failed:         insights.Pipeline.Failed,
			Cancelled:      insights.Pipeline.Cancelled,
			Active:         insights.Pipeline.Active,
			CompletionRate: insights.Pipeline.CompletionRate,
			FailedRate:     insights.Pipeline.FailedRate,
			Breakdown:      breakdown,
		},
		ActionNeeded: actionNeededResponse{
			DraftProblems:         insights.ActionNeeded.DraftProblems,
			DraftTests:            insights.ActionNeeded.DraftTests,
			TestsWithoutProblems:  insights.ActionNeeded.TestsWithoutProblems,
			PendingInvites:        insights.ActionNeeded.PendingInvites,
			StalledInterviewRuns:  insights.ActionNeeded.StalledInterviewRuns,
			StalledEvaluationRuns: insights.ActionNeeded.StalledEvaluationRuns,
			Total:                 insights.ActionNeeded.Total,
		},
		TopTests:        topTests,
		GeneratedAtUnix: insights.Generated.UTC().Unix(),
	})
}
