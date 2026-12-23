// Package testutil provides shared test fixture builders for gh-pr-pro test suites.
package testutil

import (
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
)

// DefaultPRCreatedAt is the default creation and ready-for-review timestamp
// assigned to pull requests created by NewMockPR.
var DefaultPRCreatedAt = time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)

// PROption configures a metrics.ProcessedPR constructed by NewMockPR.
type PROption func(*metrics.ProcessedPR)

// NewMockPR returns a metrics.ProcessedPR initialized with sensible defaults
// and customized by opts.
func NewMockPR(opts ...PROption) metrics.ProcessedPR {
	pr := metrics.ProcessedPR{
		Number:           1,
		Title:            "PR 1",
		Author:           "alice",
		BaseBranch:       "main",
		State:            "MERGED",
		CreatedAt:        DefaultPRCreatedAt,
		ReadyForReviewAt: DefaultPRCreatedAt,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&pr)
		}
	}
	return pr
}

// WithNumber sets the pull request number.
func WithNumber(n int) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Number = n
	}
}

// WithTitle sets the pull request title.
func WithTitle(title string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Title = title
	}
}

// WithBody sets the pull request body.
func WithBody(body string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Body = body
	}
}

// WithAuthor sets the pull request author login.
func WithAuthor(author string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Author = author
	}
}

// WithState sets the pull request lifecycle state.
func WithState(state string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.State = state
	}
}

// WithBranches sets the base and head branch names.
func WithBranches(base, head string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.BaseBranch = base
		pr.HeadBranch = head
	}
}

// WithCreatedAt sets both CreatedAt and ReadyForReviewAt to t.
func WithCreatedAt(t time.Time) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.CreatedAt = t
		pr.ReadyForReviewAt = t
	}
}

// WithMergedAt sets MergedAt to a fresh copy of t.
func WithMergedAt(t time.Time) PROption {
	return func(pr *metrics.ProcessedPR) {
		merged := t
		pr.MergedAt = &merged
	}
}

// WithTTM sets TimeToMergeSeconds to d in seconds.
func WithTTM(d time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.TimeToMergeSeconds = float64Ptr(d)
	}
}

// WithTTFR sets TimeToFirstReview to d in seconds.
func WithTTFR(d time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.TimeToFirstReview = float64Ptr(d)
	}
}

// WithDraft sets DraftDurationSeconds to d in seconds.
func WithDraft(d time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.DraftDurationSeconds = d.Seconds()
	}
}

// WithIsDraft sets whether the pull request is a draft.
func WithIsDraft(isDraft bool) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.IsDraft = isDraft
	}
}

// WithPickup sets PickupDurationSeconds to d in seconds.
func WithPickup(d time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.PickupDurationSeconds = float64Ptr(d)
	}
}

// WithIdle sets IdleDurationSeconds to d in seconds.
func WithIdle(d time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.IdleDurationSeconds = d.Seconds()
	}
}

// WithSize sets Additions, Deletions, ChangedFiles, and SizeCategory.
func WithSize(additions, deletions, changedFiles int, category string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Additions = additions
		pr.Deletions = deletions
		pr.ChangedFiles = changedFiles
		pr.SizeCategory = category
	}
}

// WithCommits sets CommitCount.
func WithCommits(count int) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.CommitCount = count
	}
}

// WithCI sets CIStatus, CITotalRuns, CIFailedRuns, and HadCIFailure.
func WithCI(status string, totalRuns, failedRuns int, hadFailure bool) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.CIStatus = status
		pr.CITotalRuns = totalRuns
		pr.CIFailedRuns = failedRuns
		pr.HadCIFailure = hadFailure
	}
}

// WithCITimeout sets HadCITimeout, CITimedOutRuns, CICancelledRuns, and a defensive copy of topTimedOut.
func WithCITimeout(hadTimeout bool, timedOutRuns, cancelledRuns int, topTimedOut ...string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.HadCITimeout = hadTimeout
		pr.CITimedOutRuns = timedOutRuns
		pr.CICancelledRuns = cancelledRuns
		pr.TopTimedOutChecks = cloneSlice(topTimedOut)
	}
}

// WithCITimings sets CIDurationSeconds, CIQueueSeconds, CITotalComputeSeconds, and CISlowestCheckName.
func WithCITimings(duration, queue, compute time.Duration, slowestName string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.CIDurationSeconds = float64Ptr(duration)
		pr.CIQueueSeconds = float64Ptr(queue)
		pr.CITotalComputeSeconds = float64Ptr(compute)
		pr.CISlowestCheckName = slowestName
	}
}

// WithConflicts sets HasMergeConflicts.
func WithConflicts(hasConflicts bool) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.HasMergeConflicts = hasConflicts
	}
}

// WithReverted sets IsReverted.
func WithReverted(isReverted bool) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.IsReverted = isReverted
	}
}

// WithReviews sets ReviewsCount, ReviewRoundtrips, and IsUnreviewed (true when count == 0).
func WithReviews(count, roundtrips int) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.ReviewsCount = count
		pr.ReviewRoundtrips = roundtrips
		pr.IsUnreviewed = count == 0
	}
}

// WithUnreviewed sets IsUnreviewed.
func WithUnreviewed(unreviewed bool) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.IsUnreviewed = unreviewed
	}
}

// WithBotReviews sets BotReviewsCount and optionally TimeToFirstBotReview when firstBotReviewDuration is provided.
func WithBotReviews(count int, firstBotReviewDuration ...time.Duration) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.BotReviewsCount = count
		if len(firstBotReviewDuration) > 0 {
			pr.TimeToFirstBotReview = float64Ptr(firstBotReviewDuration[0])
		}
	}
}

// WithReviewers sets Reviewers to a defensive copy of reviewers.
func WithReviewers(reviewers ...metrics.ReviewerAction) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Reviewers = cloneSlice(reviewers)
	}
}

// WithLabels sets Labels to a defensive copy of labels.
func WithLabels(labels ...string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Labels = cloneSlice(labels)
	}
}

// WithAssignees sets Assignees to a defensive copy of assignees.
func WithAssignees(assignees ...string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Assignees = cloneSlice(assignees)
	}
}

// WithReviewRequests sets ReviewRequests to a defensive copy of requests.
func WithReviewRequests(requests ...string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.ReviewRequests = cloneSlice(requests)
	}
}

// WithMilestone sets Milestone.
func WithMilestone(milestone string) PROption {
	return func(pr *metrics.ProcessedPR) {
		pr.Milestone = milestone
	}
}

func float64Ptr(d time.Duration) *float64 {
	v := d.Seconds()
	return &v
}

func cloneSlice[T any](in []T) []T {
	if len(in) == 0 {
		return nil
	}
	out := make([]T, len(in))
	copy(out, in)
	return out
}
