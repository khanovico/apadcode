package dashboard

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongodriver "go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/sync/errgroup"

	"github.com/apadlab/portal-backend/models/candidateinvite"
	"github.com/apadlab/portal-backend/models/problem"
	"github.com/apadlab/portal-backend/models/testtemplate"
	dbmongo "github.com/apadlab/portal-backend/pkg/mongo"
)

const (
	candidateInvitesCollection = "candidate_invites"
	testsCollection            = "tests"
	problemsCollection         = "problems"
	defaultInsightDays         = 30
	maxInsightDays             = 365
	stalledRunAfter            = 2 * time.Hour
)

var (
	inviteStatusOrder = []string{
		candidateinvite.StatusQueued,
		candidateinvite.StatusPending,
		candidateinvite.StatusSent,
		candidateinvite.StatusInProgress,
		candidateinvite.StatusEvaluating,
		candidateinvite.StatusFinished,
		candidateinvite.StatusFailed,
		candidateinvite.StatusCancelled,
	}
	activeInviteStatuses = map[string]struct{}{
		candidateinvite.StatusQueued:     {},
		candidateinvite.StatusPending:    {},
		candidateinvite.StatusSent:       {},
		candidateinvite.StatusInProgress: {},
		candidateinvite.StatusEvaluating: {},
	}
)

func GetInviteTrend(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	bucket TrendBucket,
	metric TrendMetric,
	rangeValue int,
) (InviteTrend, error) {
	normalized, err := normalizeTrendBucket(bucket)
	if err != nil {
		return InviteTrend{}, err
	}
	normalizedMetric, err := normalizeTrendMetric(metric)
	if err != nil {
		return InviteTrend{}, err
	}
	rangeValue = normalizeTrendRange(normalized, rangeValue)

	now := time.Now().UTC()
	bucketStarts := buildTrendBucketStarts(now, normalized, rangeValue)
	if len(bucketStarts) == 0 {
		return InviteTrend{
			Bucket:    normalized,
			Metric:    normalizedMetric,
			Range:     rangeValue,
			From:      now,
			To:        now,
			Points:    []InviteTrendPoint{},
			Generated: now,
		}, nil
	}

	boundaries := make([]time.Time, 0, len(bucketStarts)+1)
	boundaries = append(boundaries, bucketStarts...)
	boundaries = append(boundaries, addBucket(bucketStarts[len(bucketStarts)-1], normalized, 1))

	invitesByBucket := map[int64]int64{}
	startsByBucket := map[int64]int64{}

	if normalizedMetric == MetricBoth || normalizedMetric == MetricInvites {
		invitesByBucket, err = aggregateBucketCounts(ctx, workspaceID, "createdAt", boundaries)
		if err != nil {
			return InviteTrend{}, err
		}
	}
	if normalizedMetric == MetricBoth || normalizedMetric == MetricInterviews {
		startsByBucket, err = aggregateBucketCounts(ctx, workspaceID, "interviewStartedAt", boundaries)
		if err != nil {
			return InviteTrend{}, err
		}
	}

	points := make([]InviteTrendPoint, 0, len(bucketStarts))
	for _, bucketStart := range bucketStarts {
		key := formatBucketKey(bucketStart, normalized)
		ts := bucketStart.UTC().Unix()
		points = append(points, InviteTrendPoint{
			BucketKey:       key,
			BucketStartAt:   bucketStart,
			InvitesSent:     invitesByBucket[ts],
			InterviewStarts: startsByBucket[ts],
		})
	}

	return InviteTrend{
		Bucket:    normalized,
		Metric:    normalizedMetric,
		Range:     rangeValue,
		From:      bucketStarts[0],
		To:        boundaries[len(boundaries)-1],
		Points:    points,
		Generated: now,
	}, nil
}

func GetInsights(ctx context.Context, workspaceID primitive.ObjectID, days int) (Insights, error) {
	if days <= 0 {
		days = defaultInsightDays
	}
	if days > maxInsightDays {
		days = maxInsightDays
	}

	now := time.Now().UTC()
	to := now
	from := startOfDayUTC(now).AddDate(0, 0, -(days - 1))

	var pipeline PipelineSummary
	var actionNeeded ActionNeeded
	var topTests []TopTest

	eg, egCtx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		combinedPipeline, combinedTopTests, err := getPipelineAndTopTests(egCtx, workspaceID, from, to, 6)
		if err != nil {
			return err
		}
		pipeline = combinedPipeline
		topTests = combinedTopTests
		return nil
	})
	eg.Go(func() error {
		var err error
		actionNeeded, err = getActionNeededSummary(egCtx, workspaceID, now)
		return err
	})

	if err := eg.Wait(); err != nil {
		return Insights{}, err
	}

	return Insights{
		From:         from,
		To:           to,
		Pipeline:     pipeline,
		ActionNeeded: actionNeeded,
		TopTests:     topTests,
		Generated:    now,
	}, nil
}

func aggregateBucketCounts(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	field string,
	boundaries []time.Time,
) (map[int64]int64, error) {
	if len(boundaries) < 2 {
		return map[int64]int64{}, nil
	}

	coll := dbmongo.GetDatabase().Collection(candidateInvitesCollection)

	boundaryValues := make([]interface{}, 0, len(boundaries))
	for _, boundary := range boundaries {
		boundaryValues = append(boundaryValues, boundary)
	}

	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"workspaceId": workspaceID,
			field: bson.M{
				"$gte": boundaries[0],
				"$lt":  boundaries[len(boundaries)-1],
			},
		}}},
		bson.D{{Key: "$bucket", Value: bson.M{
			"groupBy":    "$" + field,
			"boundaries": boundaryValues,
			"output": bson.M{
				"count": bson.M{"$sum": 1},
			},
		}}},
	}

	type bucketCountRow struct {
		ID    time.Time `bson:"_id"`
		Count int64     `bson:"count"`
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	rows := make([]bucketCountRow, 0)
	if err := cur.All(ctx, &rows); err != nil {
		return nil, err
	}

	out := make(map[int64]int64, len(rows))
	for _, row := range rows {
		out[row.ID.UTC().Unix()] = row.Count
	}
	return out, nil
}

type statusCountRow struct {
	Status string `bson:"_id"`
	Count  int64  `bson:"count"`
}

type topTestRow struct {
	TestID          primitive.ObjectID `bson:"testId"`
	Name            string             `bson:"name"`
	TotalInvites    int64              `bson:"totalInvites"`
	FinishedInvites int64              `bson:"finishedInvites"`
	ScoreSum        float64            `bson:"scoreSum"`
	ScoreCount      int64              `bson:"scoreCount"`
	LastInviteAt    time.Time          `bson:"lastInviteAt"`
}

func getPipelineAndTopTests(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	from time.Time,
	to time.Time,
	limit int,
) (PipelineSummary, []TopTest, error) {
	if limit <= 0 {
		limit = 6
	}

	coll := dbmongo.GetDatabase().Collection(candidateInvitesCollection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"workspaceId": workspaceID,
			"createdAt": bson.M{
				"$gte": from,
				"$lte": to,
			},
		}}},
		bson.D{{Key: "$facet", Value: bson.M{
			"status": []bson.M{
				{
					"$group": bson.M{
						"_id":   "$status",
						"count": bson.M{"$sum": 1},
					},
				},
			},
			"topTests": []bson.M{
				{
					"$addFields": bson.M{
						"scoreValue": bson.M{
							"$convert": bson.M{
								"input":   "$result.overall_score",
								"to":      "double",
								"onError": nil,
								"onNull":  nil,
							},
						},
					},
				},
				{
					"$group": bson.M{
						"_id":          "$testId",
						"totalInvites": bson.M{"$sum": 1},
						"finishedInvites": bson.M{"$sum": bson.M{
							"$cond": []interface{}{
								bson.M{"$eq": []interface{}{"$status", candidateinvite.StatusFinished}},
								1,
								0,
							},
						}},
						"scoreSum": bson.M{"$sum": bson.M{
							"$cond": []interface{}{
								bson.M{"$and": []interface{}{
									bson.M{"$eq": []interface{}{"$status", candidateinvite.StatusFinished}},
									bson.M{"$ne": []interface{}{"$scoreValue", nil}},
								}},
								"$scoreValue",
								0,
							},
						}},
						"scoreCount": bson.M{"$sum": bson.M{
							"$cond": []interface{}{
								bson.M{"$and": []interface{}{
									bson.M{"$eq": []interface{}{"$status", candidateinvite.StatusFinished}},
									bson.M{"$ne": []interface{}{"$scoreValue", nil}},
								}},
								1,
								0,
							},
						}},
						"lastInviteAt": bson.M{"$max": "$createdAt"},
					},
				},
				{
					"$sort": bson.D{
						{Key: "totalInvites", Value: -1},
						{Key: "finishedInvites", Value: -1},
						{Key: "lastInviteAt", Value: -1},
					},
				},
				{
					"$limit": limit,
				},
				{
					"$lookup": bson.M{
						"from": testsCollection,
						"let": bson.M{
							"workspaceId": workspaceID,
							"testId":      "$_id",
						},
						"pipeline": mongodriver.Pipeline{
							bson.D{{Key: "$match", Value: bson.M{
								"$expr": bson.M{"$and": []interface{}{
									bson.M{"$eq": []interface{}{"$workspaceId", "$$workspaceId"}},
									bson.M{"$eq": []interface{}{"$_id", "$$testId"}},
								}},
							}}},
							bson.D{{Key: "$project", Value: bson.M{"name": 1}}},
						},
						"as": "testMeta",
					},
				},
				{
					"$project": bson.M{
						"testId":          "$_id",
						"name":            bson.M{"$ifNull": []interface{}{bson.M{"$arrayElemAt": []interface{}{"$testMeta.name", 0}}, ""}},
						"totalInvites":    1,
						"finishedInvites": 1,
						"scoreSum":        1,
						"scoreCount":      1,
						"lastInviteAt":    1,
					},
				},
			},
		}}},
	}

	type facetResult struct {
		Status   []statusCountRow `bson:"status"`
		TopTests []topTestRow     `bson:"topTests"`
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return PipelineSummary{}, nil, err
	}
	defer cur.Close(ctx)

	results := make([]facetResult, 0, 1)
	if err := cur.All(ctx, &results); err != nil {
		return PipelineSummary{}, nil, err
	}
	if len(results) == 0 {
		return buildPipelineSummary(nil), []TopTest{}, nil
	}

	return buildPipelineSummary(results[0].Status), buildTopTests(results[0].TopTests), nil
}

func buildPipelineSummary(rows []statusCountRow) PipelineSummary {
	counts := make(map[string]int64, len(inviteStatusOrder))
	for _, status := range inviteStatusOrder {
		counts[status] = 0
	}
	unknownCounts := map[string]int64{}
	for _, row := range rows {
		key := strings.ToLower(strings.TrimSpace(row.Status))
		if _, known := counts[key]; known {
			counts[key] += row.Count
			continue
		}
		unknownCounts[key] += row.Count
	}

	total := int64(0)
	breakdown := make([]PipelineStatusCount, 0, len(inviteStatusOrder)+len(unknownCounts))
	for _, status := range inviteStatusOrder {
		count := counts[status]
		breakdown = append(breakdown, PipelineStatusCount{
			Status: status,
			Count:  count,
		})
		total += count
	}
	if len(unknownCounts) > 0 {
		unknownStatuses := make([]string, 0, len(unknownCounts))
		for status := range unknownCounts {
			unknownStatuses = append(unknownStatuses, status)
		}
		sort.Strings(unknownStatuses)
		for _, status := range unknownStatuses {
			count := unknownCounts[status]
			breakdown = append(breakdown, PipelineStatusCount{
				Status: status,
				Count:  count,
			})
			total += count
		}
	}

	active := int64(0)
	for status := range activeInviteStatuses {
		active += counts[status]
	}

	finished := counts[candidateinvite.StatusFinished]
	failed := counts[candidateinvite.StatusFailed]

	return PipelineSummary{
		Total:          total,
		Queued:         counts[candidateinvite.StatusQueued],
		Pending:        counts[candidateinvite.StatusPending],
		Sent:           counts[candidateinvite.StatusSent],
		InProgress:     counts[candidateinvite.StatusInProgress],
		Evaluating:     counts[candidateinvite.StatusEvaluating],
		Finished:       finished,
		Failed:         failed,
		Cancelled:      counts[candidateinvite.StatusCancelled],
		Active:         active,
		CompletionRate: ratioPercent(finished, total),
		FailedRate:     ratioPercent(failed, total),
		Breakdown:      breakdown,
	}
}

func buildTopTests(rows []topTestRow) []TopTest {
	out := make([]TopTest, 0, len(rows))
	for _, row := range rows {
		name := strings.TrimSpace(row.Name)
		if name == "" {
			name = "Untitled test"
		}
		avgScore := 0.0
		if row.ScoreCount > 0 {
			avgScore = row.ScoreSum / float64(row.ScoreCount)
		}
		out = append(out, TopTest{
			TestID:          row.TestID.Hex(),
			Name:            name,
			TotalInvites:    row.TotalInvites,
			FinishedInvites: row.FinishedInvites,
			CompletionRate:  ratioPercent(row.FinishedInvites, row.TotalInvites),
			AvgScore:        avgScore,
			LastInviteAt:    row.LastInviteAt,
		})
	}
	return out
}

func getActionNeededSummary(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	now time.Time,
) (ActionNeeded, error) {
	problemColl := dbmongo.GetDatabase().Collection(problemsCollection)

	var draftProblems int64
	var draftTests int64
	var testsWithoutProblems int64
	var pendingInvites int64
	var stalledInterviewRuns int64
	var stalledEvaluationRuns int64

	stalledCutoff := now.Add(-stalledRunAfter)

	eg, egCtx := errgroup.WithContext(ctx)
	eg.Go(func() error {
		var err error
		draftProblems, err = problemColl.CountDocuments(egCtx, bson.M{
			"workspaceId": workspaceID,
			"status":      problem.StatusDraft,
		})
		return err
	})
	eg.Go(func() error {
		draft, withoutProblems, err := getTestActionNeededCounts(egCtx, workspaceID)
		if err != nil {
			return err
		}
		draftTests = draft
		testsWithoutProblems = withoutProblems
		return nil
	})
	eg.Go(func() error {
		pending, stalledInterview, stalledEvaluation, err := getInviteActionNeededCounts(egCtx, workspaceID, stalledCutoff)
		if err != nil {
			return err
		}
		pendingInvites = pending
		stalledInterviewRuns = stalledInterview
		stalledEvaluationRuns = stalledEvaluation
		return nil
	})

	if err := eg.Wait(); err != nil {
		return ActionNeeded{}, err
	}

	total := draftProblems +
		draftTests +
		testsWithoutProblems +
		pendingInvites +
		stalledInterviewRuns +
		stalledEvaluationRuns

	return ActionNeeded{
		DraftProblems:         draftProblems,
		DraftTests:            draftTests,
		TestsWithoutProblems:  testsWithoutProblems,
		PendingInvites:        pendingInvites,
		StalledInterviewRuns:  stalledInterviewRuns,
		StalledEvaluationRuns: stalledEvaluationRuns,
		Total:                 total,
	}, nil
}

func getTestActionNeededCounts(
	ctx context.Context,
	workspaceID primitive.ObjectID,
) (int64, int64, error) {
	coll := dbmongo.GetDatabase().Collection(testsCollection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{"workspaceId": workspaceID}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id": nil,
			"draftTests": bson.M{"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{"$eq": []interface{}{"$status", testtemplate.StatusDraft}},
					1,
					0,
				},
			}},
			"testsWithoutProblems": bson.M{"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{"$eq": []interface{}{
						bson.M{"$size": bson.M{"$ifNull": []interface{}{"$problemIds", []interface{}{}}}},
						0,
					}},
					1,
					0,
				},
			}},
		}}},
	}

	type row struct {
		DraftTests           int64 `bson:"draftTests"`
		TestsWithoutProblems int64 `bson:"testsWithoutProblems"`
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, err
	}
	defer cur.Close(ctx)

	rows := make([]row, 0, 1)
	if err := cur.All(ctx, &rows); err != nil {
		return 0, 0, err
	}
	if len(rows) == 0 {
		return 0, 0, nil
	}
	return rows[0].DraftTests, rows[0].TestsWithoutProblems, nil
}

func getInviteActionNeededCounts(
	ctx context.Context,
	workspaceID primitive.ObjectID,
	stalledCutoff time.Time,
) (int64, int64, int64, error) {
	coll := dbmongo.GetDatabase().Collection(candidateInvitesCollection)
	pipeline := mongodriver.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{
			"workspaceId": workspaceID,
			"status": bson.M{"$in": []string{
				candidateinvite.StatusQueued,
				candidateinvite.StatusPending,
				candidateinvite.StatusSent,
				candidateinvite.StatusInProgress,
				candidateinvite.StatusEvaluating,
			}},
		}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id": nil,
			"pendingInvites": bson.M{"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{"$in": []interface{}{
						"$status",
						[]string{
							candidateinvite.StatusQueued,
							candidateinvite.StatusPending,
							candidateinvite.StatusSent,
						},
					}},
					1,
					0,
				},
			}},
			"stalledInterviewRuns": bson.M{"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{"$and": []interface{}{
						bson.M{"$eq": []interface{}{"$status", candidateinvite.StatusInProgress}},
						bson.M{"$lte": []interface{}{
							bson.M{"$ifNull": []interface{}{"$interviewStartedAt", "$updatedAt"}},
							stalledCutoff,
						}},
					}},
					1,
					0,
				},
			}},
			"stalledEvaluationRuns": bson.M{"$sum": bson.M{
				"$cond": []interface{}{
					bson.M{"$and": []interface{}{
						bson.M{"$eq": []interface{}{"$status", candidateinvite.StatusEvaluating}},
						bson.M{"$lte": []interface{}{
							bson.M{"$ifNull": []interface{}{"$evaluationStartedAt", "$updatedAt"}},
							stalledCutoff,
						}},
					}},
					1,
					0,
				},
			}},
		}}},
	}

	type row struct {
		PendingInvites        int64 `bson:"pendingInvites"`
		StalledInterviewRuns  int64 `bson:"stalledInterviewRuns"`
		StalledEvaluationRuns int64 `bson:"stalledEvaluationRuns"`
	}

	cur, err := coll.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, 0, err
	}
	defer cur.Close(ctx)

	rows := make([]row, 0, 1)
	if err := cur.All(ctx, &rows); err != nil {
		return 0, 0, 0, err
	}
	if len(rows) == 0 {
		return 0, 0, 0, nil
	}
	return rows[0].PendingInvites, rows[0].StalledInterviewRuns, rows[0].StalledEvaluationRuns, nil
}

func normalizeTrendBucket(bucket TrendBucket) (TrendBucket, error) {
	switch strings.ToLower(strings.TrimSpace(string(bucket))) {
	case string(BucketHour):
		return BucketHour, nil
	case string(BucketDay):
		return BucketDay, nil
	case string(BucketWeek):
		return BucketWeek, nil
	case string(BucketMonth):
		return BucketMonth, nil
	default:
		return "", fmt.Errorf("invalid bucket: %s", bucket)
	}
}

func normalizeTrendMetric(metric TrendMetric) (TrendMetric, error) {
	switch strings.ToLower(strings.TrimSpace(string(metric))) {
	case "", string(MetricBoth):
		return MetricBoth, nil
	case string(MetricInvites):
		return MetricInvites, nil
	case string(MetricInterviews):
		return MetricInterviews, nil
	default:
		return "", fmt.Errorf("invalid metric: %s", metric)
	}
}

func buildTrendBucketStarts(now time.Time, bucket TrendBucket, points int) []time.Time {
	if points <= 0 {
		return []time.Time{}
	}
	currentBucketStart := truncateToBucket(now, bucket)
	start := addBucket(currentBucketStart, bucket, -(points - 1))
	out := make([]time.Time, 0, points)
	for i := 0; i < points; i++ {
		out = append(out, addBucket(start, bucket, i))
	}
	return out
}

func normalizeTrendRange(bucket TrendBucket, rangeValue int) int {
	if rangeValue <= 0 {
		return defaultTrendRange(bucket)
	}
	maxRange := maxTrendRange(bucket)
	if rangeValue > maxRange {
		return maxRange
	}
	return rangeValue
}

func defaultTrendRange(bucket TrendBucket) int {
	switch bucket {
	case BucketHour:
		return 24
	case BucketDay:
		return 30
	case BucketWeek:
		return 12
	case BucketMonth:
		return 12
	default:
		return 30
	}
}

func maxTrendRange(bucket TrendBucket) int {
	switch bucket {
	case BucketHour:
		return 168 // 7 days hourly
	case BucketDay:
		return 365
	case BucketWeek:
		return 104
	case BucketMonth:
		return 36
	default:
		return 365
	}
}

func truncateToBucket(t time.Time, bucket TrendBucket) time.Time {
	utc := t.UTC()
	switch bucket {
	case BucketHour:
		return utc.Truncate(time.Hour)
	case BucketDay:
		return startOfDayUTC(utc)
	case BucketWeek:
		dayStart := startOfDayUTC(utc)
		weekday := int(dayStart.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		return dayStart.AddDate(0, 0, -(weekday - 1))
	case BucketMonth:
		return time.Date(utc.Year(), utc.Month(), 1, 0, 0, 0, 0, time.UTC)
	default:
		return startOfDayUTC(utc)
	}
}

func addBucket(t time.Time, bucket TrendBucket, steps int) time.Time {
	switch bucket {
	case BucketHour:
		return t.Add(time.Duration(steps) * time.Hour)
	case BucketDay:
		return t.AddDate(0, 0, steps)
	case BucketWeek:
		return t.AddDate(0, 0, 7*steps)
	case BucketMonth:
		return t.AddDate(0, steps, 0)
	default:
		return t
	}
}

func formatBucketKey(start time.Time, bucket TrendBucket) string {
	utc := start.UTC()
	switch bucket {
	case BucketHour:
		return utc.Format("2006-01-02 15:00")
	case BucketDay:
		return utc.Format("2006-01-02")
	case BucketWeek:
		year, week := utc.ISOWeek()
		return fmt.Sprintf("%d-W%02d", year, week)
	case BucketMonth:
		return utc.Format("2006-01")
	default:
		return utc.Format(time.RFC3339)
	}
}

func startOfDayUTC(t time.Time) time.Time {
	utc := t.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func ratioPercent(part int64, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return (float64(part) / float64(total)) * 100
}
