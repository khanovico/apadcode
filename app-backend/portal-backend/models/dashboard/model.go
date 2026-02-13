package dashboard

import "time"

type TrendBucket string

const (
	BucketHour  TrendBucket = "hour"
	BucketDay   TrendBucket = "day"
	BucketWeek  TrendBucket = "week"
	BucketMonth TrendBucket = "month"
)

type TrendMetric string

const (
	MetricBoth       TrendMetric = "both"
	MetricInvites    TrendMetric = "invites"
	MetricInterviews TrendMetric = "interviews"
)

type InviteTrendPoint struct {
	BucketKey       string
	BucketStartAt   time.Time
	InvitesSent     int64
	InterviewStarts int64
}

type InviteTrend struct {
	Bucket    TrendBucket
	Metric    TrendMetric
	Range     int
	From      time.Time
	To        time.Time
	Points    []InviteTrendPoint
	Generated time.Time
}

type PipelineStatusCount struct {
	Status string
	Count  int64
}

type PipelineSummary struct {
	Total          int64
	Queued         int64
	Pending        int64
	Sent           int64
	InProgress     int64
	Evaluating     int64
	Finished       int64
	Failed         int64
	Cancelled      int64
	Active         int64
	CompletionRate float64
	FailedRate     float64
	Breakdown      []PipelineStatusCount
}

type TopTest struct {
	TestID          string
	Name            string
	TotalInvites    int64
	FinishedInvites int64
	CompletionRate  float64
	AvgScore        float64
	LastInviteAt    time.Time
}

type ActionNeeded struct {
	DraftProblems         int64
	DraftTests            int64
	TestsWithoutProblems  int64
	PendingInvites        int64
	StalledInterviewRuns  int64
	StalledEvaluationRuns int64
	Total                 int64
}

type Insights struct {
	From         time.Time
	To           time.Time
	Pipeline     PipelineSummary
	ActionNeeded ActionNeeded
	TopTests     []TopTest
	Generated    time.Time
}
