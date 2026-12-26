package metrics_test

import (
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/testutil"
)

func TestAggregateMetricGrouping(t *testing.T) {
	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(1),
			testutil.WithCreatedAt(time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)),
			testutil.WithTTM(time.Hour),
		),
		testutil.NewMockPR(
			testutil.WithNumber(2),
			testutil.WithCreatedAt(time.Date(2025, 1, 20, 0, 0, 0, 0, time.UTC)),
			testutil.WithTTM(2*time.Hour),
		),
		testutil.NewMockPR(
			testutil.WithNumber(3),
			testutil.WithCreatedAt(time.Date(2025, 2, 10, 0, 0, 0, 0, time.UTC)),
			testutil.WithAuthor("bob"),
			testutil.WithTTM(3*time.Hour),
		),
	}

	tests := []struct {
		name               string
		groupBy            string
		expectedGroupCount int
		expectedKeys       []string
		expectedCounts     []int
	}{
		{
			name:               "group by month",
			groupBy:            "month",
			expectedGroupCount: 2,
			expectedKeys:       []string{"2025-01", "2025-02"},
			expectedCounts:     []int{2, 1},
		},
		{
			name:               "group by author",
			groupBy:            "author",
			expectedGroupCount: 2,
			expectedKeys:       []string{"@alice", "@bob"},
			expectedCounts:     []int{2, 1},
		},
		{
			name:               "no grouping",
			groupBy:            "none",
			expectedGroupCount: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := metrics.AggregateMetric(prs, "time", "merge", metrics.FilterOptions{GroupBy: tc.groupBy})
			if len(out.Groups) != tc.expectedGroupCount {
				t.Fatalf("expected %d groups, got %d", tc.expectedGroupCount, len(out.Groups))
			}

			for i, key := range tc.expectedKeys {
				if out.Groups[i].GroupKey != key {
					t.Errorf("group %d: expected key %s, got %s", i, key, out.Groups[i].GroupKey)
				}
				if out.Groups[i].Count != tc.expectedCounts[i] {
					t.Errorf("group %d (%s): expected count %d, got %d", i, key, tc.expectedCounts[i], out.Groups[i].Count)
				}
			}

			if out.Summary.Count != 3 {
				t.Errorf("expected total count 3, got %d", out.Summary.Count)
			}
		})
	}
}

func TestFilterPRsAdvanced(t *testing.T) {
	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(10),
			testutil.WithTitle("feat: add oauth login"),
			testutil.WithBody("Implements Google OAuth login flow"),
			testutil.WithBranches("main", "feature/oauth"),
			testutil.WithSize(300, 50, 4, ""),
			testutil.WithCI("", 5, 0, false),
			testutil.WithAssignees("alice", "carol"),
			testutil.WithReviewRequests("dave"),
			testutil.WithMilestone("v1.0"),
			testutil.WithReviewers(metrics.ReviewerAction{Login: "bob", State: "APPROVED"}),
		),
		testutil.NewMockPR(
			testutil.WithNumber(11),
			testutil.WithTitle("WIP: refactor database queries"),
			testutil.WithBody("Slow query optimization"),
			testutil.WithAuthor("bob"),
			testutil.WithBranches("main", "fix/db-queries"),
			testutil.WithIsDraft(true),
			testutil.WithState("OPEN"),
			testutil.WithSize(800, 200, 12, ""),
			testutil.WithCI("TIMED_OUT", 3, 0, true),
			testutil.WithCITimeout(true, 0, 0),
			testutil.WithConflicts(true),
			testutil.WithAssignees("bob"),
			testutil.WithReviewRequests("alice"),
			testutil.WithMilestone("v2.0"),
			testutil.WithReviewers(metrics.ReviewerAction{Login: "alice", State: "CHANGES_REQUESTED"}),
		),
		testutil.NewMockPR(
			testutil.WithNumber(12),
			testutil.WithTitle("docs: update readme"),
			testutil.WithBody("Fix typo in installation guide"),
			testutil.WithAuthor("charlie"),
			testutil.WithBranches("develop", "patch-1"),
			testutil.WithState("CLOSED"),
			testutil.WithSize(5, 2, 1, ""),
			testutil.WithCI("CANCELLED", 1, 0, false),
			testutil.WithCITimeout(false, 0, 1),
		),
	}

	tests := []struct {
		name              string
		opts              metrics.FilterOptions
		expectedPRCount   int
		expectedPRNumbers []int
	}{
		{
			name:              "free-text search matching title",
			opts:              metrics.FilterOptions{Search: "oauth"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{10},
		},
		{
			name:              "free-text search matching description body",
			opts:              metrics.FilterOptions{Search: "optimization"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter draft PRs only",
			opts:              metrics.FilterOptions{Draft: "true"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter non-draft ready PRs",
			opts:              metrics.FilterOptions{Draft: "false"},
			expectedPRCount:   2,
			expectedPRNumbers: []int{10, 12},
		},
		{
			name:              "filter approved review state",
			opts:              metrics.FilterOptions{ReviewState: "approved"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{10},
		},
		{
			name:              "filter unreviewed PRs without peer reviews",
			opts:              metrics.FilterOptions{ReviewState: "none"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{12},
		},
		{
			name:              "filter by assignee (@carol)",
			opts:              metrics.FilterOptions{Assignee: "@carol"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{10},
		},
		{
			name:              "filter by review requested (@alice)",
			opts:              metrics.FilterOptions{ReviewRequested: "@alice"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter by head branch substring (oauth)",
			opts:              metrics.FilterOptions{HeadBranch: "oauth"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{10},
		},
		{
			name:              "filter by milestone title (v2.0)",
			opts:              metrics.FilterOptions{Milestone: "v2.0"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter by CI failure status",
			opts:              metrics.FilterOptions{Checks: "failure"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter by CI success status",
			opts:              metrics.FilterOptions{Checks: "success"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{10},
		},
		{
			name:              "filter by CI timeout status",
			opts:              metrics.FilterOptions{Checks: "timed_out"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter by CI cancelled status",
			opts:              metrics.FilterOptions{Checks: "cancelled"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{12},
		},
		{
			name:              "filter by min lines (500)",
			opts:              metrics.FilterOptions{MinLines: 500},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
		{
			name:              "filter by max lines (100)",
			opts:              metrics.FilterOptions{MaxLines: 100},
			expectedPRCount:   1,
			expectedPRNumbers: []int{12},
		},
		{
			name:              "filter by merge conflicts (true)",
			opts:              metrics.FilterOptions{HasConflicts: "true"},
			expectedPRCount:   1,
			expectedPRNumbers: []int{11},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := metrics.FilterPRs(prs, tc.opts)
			if len(res) != tc.expectedPRCount {
				t.Fatalf("expected %d PRs, got %d", tc.expectedPRCount, len(res))
			}

			for i, num := range tc.expectedPRNumbers {
				if res[i].Number != num {
					t.Errorf("at index %d: expected PR %d, got %d", i, num, res[i].Number)
				}
			}
		})
	}
}

func TestAggregateMetricAllDimensionsAndDomains(t *testing.T) {
	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(1),
			testutil.WithCreatedAt(time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC)),
			testutil.WithSize(50, 10, 0, "S (10-99)"),
			testutil.WithLabels("feature"),
			testutil.WithTTM(2*time.Hour),
			testutil.WithTTFR(15*time.Minute),
			testutil.WithDraft(10*time.Minute),
			testutil.WithPickup(30*time.Minute),
			testutil.WithIdle(20*time.Minute),
			testutil.WithCITimings(10*time.Minute, time.Minute, 20*time.Minute, "lint"),
			testutil.WithCI("SUCCESS", 2, 0, false),
			testutil.WithCommits(3),
			testutil.WithReviews(0, 1),
			testutil.WithUnreviewed(false),
			testutil.WithReviewers(metrics.ReviewerAction{Login: "bob", State: "APPROVED"}),
		),
		testutil.NewMockPR(
			testutil.WithNumber(2),
			testutil.WithCreatedAt(time.Date(2025, 4, 20, 10, 0, 0, 0, time.UTC)),
			testutil.WithState("CLOSED"),
			testutil.WithAuthor("bob"),
			testutil.WithBranches("release/v1", ""),
			testutil.WithSize(600, 200, 0, "L (500-999)"),
			testutil.WithLabels("bug"),
			testutil.WithTTM(4*time.Hour),
			testutil.WithDraft(time.Hour),
			testutil.WithPickup(time.Hour),
			testutil.WithIdle(40*time.Minute),
			testutil.WithCITimings(30*time.Minute, 2*time.Minute, time.Hour, "e2e"),
			testutil.WithCI("TIMED_OUT", 4, 0, true),
			testutil.WithCITimeout(true, 0, 0, "e2e"),
			testutil.WithCommits(8),
			testutil.WithReviews(0, 3),
			testutil.WithConflicts(true),
			testutil.WithReverted(true),
		),
	}

	tests := []struct {
		name          string
		domain        string
		metric        string
		opts          metrics.FilterOptions
		expectedCount int
		expectedMean  float64
		validateExtra func(t *testing.T, extra map[string]interface{})
	}{
		{
			name:          "time domain: ci pipeline turnaround",
			domain:        "time",
			metric:        "ci",
			expectedCount: 2,
			expectedMean:  1200,
			validateExtra: func(t *testing.T, extra map[string]interface{}) {
				if extra["avg_queue_seconds"] != 90.0 {
					t.Errorf("expected avg_queue_seconds 90, got %v", extra["avg_queue_seconds"])
				}
				if extra["total_compute_seconds"] != 4800.0 {
					t.Errorf("expected total_compute_seconds 4800, got %v", extra["total_compute_seconds"])
				}
			},
		},
		{
			name:          "time domain: draft duration",
			domain:        "time",
			metric:        "draft",
			expectedCount: 2,
			expectedMean:  2100,
		},
		{
			name:          "time domain: pickup latency",
			domain:        "time",
			metric:        "pickup",
			expectedCount: 2,
			expectedMean:  2700,
		},
		{
			name:          "time domain: idle duration",
			domain:        "time",
			metric:        "idle",
			expectedCount: 2,
			expectedMean:  1800,
		},
		{
			name:          "quality domain: rework roundtrips",
			domain:        "quality",
			metric:        "rework",
			expectedCount: 2,
			expectedMean:  2,
		},
		{
			name:          "quality domain: conflicts percentage",
			domain:        "quality",
			metric:        "conflicts",
			expectedCount: 2,
			expectedMean:  50.0,
		},
		{
			name:          "quality domain: reverts percentage",
			domain:        "quality",
			metric:        "reverts",
			expectedCount: 2,
			expectedMean:  50.0,
		},
		{
			name:          "code domain: commits per PR",
			domain:        "code",
			metric:        "commits",
			expectedCount: 2,
			expectedMean:  5.5,
		},
		{
			name:          "team domain: throughput counts",
			domain:        "team",
			metric:        "throughput",
			expectedCount: 2,
			expectedMean:  1,
			validateExtra: func(t *testing.T, extra map[string]interface{}) {
				if extra["opened"] != 2 || extra["merged"] != 1 {
					t.Errorf("expected 2 opened and 1 merged, got %v", extra)
				}
			},
		},
		{
			name:          "team domain: unreviewed rate",
			domain:        "team",
			metric:        "unreviewed",
			expectedCount: 2,
			expectedMean:  0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := metrics.AggregateMetric(prs, tc.domain, tc.metric, tc.opts)
			if out.Summary.Count != tc.expectedCount {
				t.Errorf("expected count %d, got %d", tc.expectedCount, out.Summary.Count)
			}
			if out.Summary.Mean != tc.expectedMean {
				t.Errorf("expected mean %v, got %v", tc.expectedMean, out.Summary.Mean)
			}
			if tc.validateExtra != nil {
				tc.validateExtra(t, out.Summary.ExtraMetrics)
			}
		})
	}

	// Subtests for all GroupBy dimensions
	groupDimensions := []string{"day", "week", "quarter", "year", "author", "reviewer", "label", "base", "size"}
	for _, dim := range groupDimensions {
		t.Run("group dimension "+dim, func(t *testing.T) {
			out := metrics.AggregateMetric(prs, "time", "merge", metrics.FilterOptions{GroupBy: dim})
			if len(out.Groups) == 0 {
				t.Errorf("expected groups for dimension %s, got 0", dim)
			}
		})
	}
}

func TestAggregateMetricDetailedFlag(t *testing.T) {
	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(testutil.WithNumber(1), testutil.WithTTM(time.Hour)),
		testutil.NewMockPR(testutil.WithNumber(2), testutil.WithTTM(2*time.Hour)),
	}

	outDefault := metrics.AggregateMetric(prs, "time", "merge", metrics.FilterOptions{})
	if outDefault.DetailedPRs != nil {
		t.Errorf("expected DetailedPRs=nil when Detailed=false, got %d PRs", len(outDefault.DetailedPRs))
	}

	outDetailed := metrics.AggregateMetric(prs, "time", "merge", metrics.FilterOptions{Detailed: true})
	if len(outDetailed.DetailedPRs) != 2 {
		t.Errorf("expected 2 DetailedPRs when Detailed=true, got %d", len(outDetailed.DetailedPRs))
	}
}
