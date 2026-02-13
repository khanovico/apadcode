package dashboard

type inviteTrendPointResponse struct {
	BucketKey         string `json:"bucketKey"`
	BucketStartAtUnix int64  `json:"bucketStartAt"`
	InvitesSent       int64  `json:"invitesSent"`
	InterviewStarts   int64  `json:"interviewStarts"`
}

type inviteTrendResponse struct {
	Bucket          string                     `json:"bucket"`
	Metric          string                     `json:"metric"`
	Range           int                        `json:"range"`
	FromUnix        int64                      `json:"from"`
	ToUnix          int64                      `json:"to"`
	Points          []inviteTrendPointResponse `json:"points"`
	GeneratedAtUnix int64                      `json:"generatedAt"`
}

type pipelineStatusCountResponse struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

type pipelineSummaryResponse struct {
	Total          int64                         `json:"total"`
	Queued         int64                         `json:"queued"`
	Pending        int64                         `json:"pending"`
	Sent           int64                         `json:"sent"`
	InProgress     int64                         `json:"inProgress"`
	Evaluating     int64                         `json:"evaluating"`
	Finished       int64                         `json:"finished"`
	Failed         int64                         `json:"failed"`
	Cancelled      int64                         `json:"cancelled"`
	Active         int64                         `json:"active"`
	CompletionRate float64                       `json:"completionRate"`
	FailedRate     float64                       `json:"failedRate"`
	Breakdown      []pipelineStatusCountResponse `json:"breakdown"`
}

type actionNeededResponse struct {
	DraftProblems         int64 `json:"draftProblems"`
	DraftTests            int64 `json:"draftTests"`
	TestsWithoutProblems  int64 `json:"testsWithoutProblems"`
	PendingInvites        int64 `json:"pendingInvites"`
	StalledInterviewRuns  int64 `json:"stalledInterviewRuns"`
	StalledEvaluationRuns int64 `json:"stalledEvaluationRuns"`
	Total                 int64 `json:"total"`
}

type topTestResponse struct {
	TestID          string  `json:"testId"`
	Name            string  `json:"name"`
	TotalInvites    int64   `json:"totalInvites"`
	FinishedInvites int64   `json:"finishedInvites"`
	CompletionRate  float64 `json:"completionRate"`
	AvgScore        float64 `json:"avgScore"`
	LastInviteAt    int64   `json:"lastInviteAt"`
}

type insightsResponse struct {
	FromUnix        int64                   `json:"from"`
	ToUnix          int64                   `json:"to"`
	Pipeline        pipelineSummaryResponse `json:"pipeline"`
	ActionNeeded    actionNeededResponse    `json:"actionNeeded"`
	TopTests        []topTestResponse       `json:"topTests"`
	GeneratedAtUnix int64                   `json:"generatedAt"`
}

type membersSummaryResponse struct {
	Total   int64 `json:"total"`
	Active  int64 `json:"active"`
	Invited int64 `json:"invited"`
	Owners  int64 `json:"owners"`
	Admins  int64 `json:"admins"`
	Members int64 `json:"members"`
}

type problemsSummaryResponse struct {
	Total     int64 `json:"total"`
	Draft     int64 `json:"draft"`
	Published int64 `json:"published"`
	Easy      int64 `json:"easy"`
	Medium    int64 `json:"medium"`
	Hard      int64 `json:"hard"`
}

type testsSummaryResponse struct {
	Total              int64   `json:"total"`
	Draft              int64   `json:"draft"`
	Public             int64   `json:"public"`
	WithoutProblems    int64   `json:"withoutProblems"`
	AvgProblemsPerTest float64 `json:"avgProblemsPerTest"`
}

type dashboardSummaryResponse struct {
	Members     membersSummaryResponse  `json:"members"`
	Problems    problemsSummaryResponse `json:"problems"`
	Tests       testsSummaryResponse    `json:"tests"`
	GeneratedAt int64                   `json:"generatedAt"`
}
