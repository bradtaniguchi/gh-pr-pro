package testutil

import (
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
)

func TestNewMockPRDefaults(t *testing.T) {
	pr := NewMockPR()

	if pr.Number != 1 {
		t.Errorf("Number = %d, want 1", pr.Number)
	}
	if pr.Title != "PR 1" {
		t.Errorf("Title = %q, want %q", pr.Title, "PR 1")
	}
	if pr.Author != "alice" {
		t.Errorf("Author = %q, want %q", pr.Author, "alice")
	}
	if pr.BaseBranch != "main" {
		t.Errorf("BaseBranch = %q, want %q", pr.BaseBranch, "main")
	}
	if pr.State != "MERGED" {
		t.Errorf("State = %q, want %q", pr.State, "MERGED")
	}
	if !pr.CreatedAt.Equal(DefaultPRCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", pr.CreatedAt, DefaultPRCreatedAt)
	}
	if !pr.ReadyForReviewAt.Equal(DefaultPRCreatedAt) {
		t.Errorf("ReadyForReviewAt = %v, want %v", pr.ReadyForReviewAt, DefaultPRCreatedAt)
	}

	// Nil option should be ignored safely.
	prWithNil := NewMockPR(nil, WithNumber(42))
	if prWithNil.Number != 42 {
		t.Errorf("Number = %d, want 42", prWithNil.Number)
	}
}

func TestNewMockPRMetadataAndLifecycleOptions(t *testing.T) {
	created := time.Date(2025, 2, 1, 9, 30, 0, 0, time.UTC)
	merged := time.Date(2025, 2, 2, 10, 0, 0, 0, time.UTC)

	pr := NewMockPR(
		WithNumber(99),
		WithTitle("Fix race"),
		WithBody("Resolves deadlock"),
		WithAuthor("bob"),
		WithState("OPEN"),
		WithBranches("develop", "feat/fix-race"),
		WithCreatedAt(created),
		WithMergedAt(merged),
		WithIsDraft(true),
		WithMilestone("v1.0"),
	)

	if pr.Number != 99 {
		t.Errorf("Number = %d, want 99", pr.Number)
	}
	if pr.Title != "Fix race" {
		t.Errorf("Title = %q, want %q", pr.Title, "Fix race")
	}
	if pr.Body != "Resolves deadlock" {
		t.Errorf("Body = %q, want %q", pr.Body, "Resolves deadlock")
	}
	if pr.Author != "bob" {
		t.Errorf("Author = %q, want %q", pr.Author, "bob")
	}
	if pr.State != "OPEN" {
		t.Errorf("State = %q, want %q", pr.State, "OPEN")
	}
	if pr.BaseBranch != "develop" || pr.HeadBranch != "feat/fix-race" {
		t.Errorf("Branches = (%q, %q), want (%q, %q)", pr.BaseBranch, pr.HeadBranch, "develop", "feat/fix-race")
	}
	if !pr.CreatedAt.Equal(created) || !pr.ReadyForReviewAt.Equal(created) {
		t.Errorf("CreatedAt/ReadyForReviewAt = (%v, %v), want %v", pr.CreatedAt, pr.ReadyForReviewAt, created)
	}
	if pr.MergedAt == nil || !pr.MergedAt.Equal(merged) {
		t.Errorf("MergedAt = %v, want %v", pr.MergedAt, merged)
	}
	if !pr.IsDraft {
		t.Errorf("IsDraft = false, want true")
	}
	if pr.Milestone != "v1.0" {
		t.Errorf("Milestone = %q, want %q", pr.Milestone, "v1.0")
	}
}

func TestNewMockPRTimingSizeAndQualityOptions(t *testing.T) {
	pr := NewMockPR(
		WithTTM(2*time.Hour),
		WithTTFR(30*time.Minute),
		WithDraft(15*time.Minute),
		WithPickup(10*time.Minute),
		WithIdle(45*time.Minute),
		WithSize(120, 40, 5, "M"),
		WithCommits(4),
		WithCI("FAILURE", 6, 2, true),
		WithCITimeout(true, 1, 2, "lint", "e2e"),
		WithCITimings(5*time.Minute, 20*time.Second, 12*time.Minute, "e2e"),
		WithConflicts(true),
		WithReverted(true),
	)

	assertFloatPtr(t, "TimeToMergeSeconds", pr.TimeToMergeSeconds, 7200)
	assertFloatPtr(t, "TimeToFirstReview", pr.TimeToFirstReview, 1800)
	if pr.DraftDurationSeconds != 900 {
		t.Errorf("DraftDurationSeconds = %v, want 900", pr.DraftDurationSeconds)
	}
	assertFloatPtr(t, "PickupDurationSeconds", pr.PickupDurationSeconds, 600)
	if pr.IdleDurationSeconds != 2700 {
		t.Errorf("IdleDurationSeconds = %v, want 2700", pr.IdleDurationSeconds)
	}
	if pr.Additions != 120 || pr.Deletions != 40 || pr.ChangedFiles != 5 || pr.SizeCategory != "M" {
		t.Errorf("Size = (%d, %d, %d, %q), want (120, 40, 5, %q)", pr.Additions, pr.Deletions, pr.ChangedFiles, pr.SizeCategory, "M")
	}
	if pr.CommitCount != 4 {
		t.Errorf("CommitCount = %d, want 4", pr.CommitCount)
	}
	if pr.CIStatus != "FAILURE" || pr.CITotalRuns != 6 || pr.CIFailedRuns != 2 || !pr.HadCIFailure {
		t.Errorf("CI = (%q, %d, %d, %v), want (%q, 6, 2, true)", pr.CIStatus, pr.CITotalRuns, pr.CIFailedRuns, pr.HadCIFailure, "FAILURE")
	}
	if !pr.HadCITimeout || pr.CITimedOutRuns != 1 || pr.CICancelledRuns != 2 {
		t.Errorf("CITimeout = (%v, %d, %d), want (true, 1, 2)", pr.HadCITimeout, pr.CITimedOutRuns, pr.CICancelledRuns)
	}
	if len(pr.TopTimedOutChecks) != 2 || pr.TopTimedOutChecks[0] != "lint" || pr.TopTimedOutChecks[1] != "e2e" {
		t.Errorf("TopTimedOutChecks = %v, want [lint e2e]", pr.TopTimedOutChecks)
	}
	assertFloatPtr(t, "CIDurationSeconds", pr.CIDurationSeconds, 300)
	assertFloatPtr(t, "CIQueueSeconds", pr.CIQueueSeconds, 20)
	assertFloatPtr(t, "CITotalComputeSeconds", pr.CITotalComputeSeconds, 720)
	if pr.CISlowestCheckName != "e2e" {
		t.Errorf("CISlowestCheckName = %q, want %q", pr.CISlowestCheckName, "e2e")
	}
	if !pr.HasMergeConflicts {
		t.Errorf("HasMergeConflicts = false, want true")
	}
	if !pr.IsReverted {
		t.Errorf("IsReverted = false, want true")
	}

	// Empty TopTimedOutChecks keeps slice nil.
	prNoTimeoutChecks := NewMockPR(WithCITimeout(false, 0, 0))
	if prNoTimeoutChecks.TopTimedOutChecks != nil {
		t.Errorf("TopTimedOutChecks = %v, want nil", prNoTimeoutChecks.TopTimedOutChecks)
	}
}

func TestNewMockPRReviewOptions(t *testing.T) {
	prZero := NewMockPR(WithReviews(0, 0))
	if prZero.ReviewsCount != 0 || prZero.ReviewRoundtrips != 0 || !prZero.IsUnreviewed {
		t.Errorf("WithReviews(0, 0) = (%d, %d, %v), want (0, 0, true)", prZero.ReviewsCount, prZero.ReviewRoundtrips, prZero.IsUnreviewed)
	}

	prReviewed := NewMockPR(WithReviews(2, 1))
	if prReviewed.ReviewsCount != 2 || prReviewed.ReviewRoundtrips != 1 || prReviewed.IsUnreviewed {
		t.Errorf("WithReviews(2, 1) = (%d, %d, %v), want (2, 1, false)", prReviewed.ReviewsCount, prReviewed.ReviewRoundtrips, prReviewed.IsUnreviewed)
	}

	prOverride := NewMockPR(WithReviews(2, 1), WithUnreviewed(true))
	if !prOverride.IsUnreviewed {
		t.Errorf("WithUnreviewed(true) = false, want true")
	}

	prBotNoDur := NewMockPR(WithBotReviews(3))
	if prBotNoDur.BotReviewsCount != 3 || prBotNoDur.TimeToFirstBotReview != nil {
		t.Errorf("WithBotReviews(3) = (%d, %v), want (3, nil)", prBotNoDur.BotReviewsCount, prBotNoDur.TimeToFirstBotReview)
	}

	prBotWithDur := NewMockPR(WithBotReviews(2, 45*time.Second))
	if prBotWithDur.BotReviewsCount != 2 {
		t.Errorf("BotReviewsCount = %d, want 2", prBotWithDur.BotReviewsCount)
	}
	assertFloatPtr(t, "TimeToFirstBotReview", prBotWithDur.TimeToFirstBotReview, 45)
}

func TestNewMockPRDefensiveCopiesAndIsolation(t *testing.T) {
	merged := time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)
	reviewers := []metrics.ReviewerAction{{Login: "bob", State: "APPROVED"}}
	labels := []string{"bug", "urgent"}
	assignees := []string{"alice"}
	requests := []string{"carol"}
	timedOut := []string{"unit-tests"}

	optMerged := WithMergedAt(merged)
	optTTM := WithTTM(10 * time.Minute)
	optTTFR := WithTTFR(5 * time.Minute)
	optPickup := WithPickup(2 * time.Minute)
	optCITimings := WithCITimings(time.Minute, 5*time.Second, 2*time.Minute, "build")
	optBot := WithBotReviews(1, 30*time.Second)
	optReviewers := WithReviewers(reviewers...)
	optLabels := WithLabels(labels...)
	optAssignees := WithAssignees(assignees...)
	optRequests := WithReviewRequests(requests...)
	optTimeout := WithCITimeout(true, 1, 0, timedOut...)

	pr1 := NewMockPR(optMerged, optTTM, optTTFR, optPickup, optCITimings, optBot, optReviewers, optLabels, optAssignees, optRequests, optTimeout)
	pr2 := NewMockPR(optMerged, optTTM, optTTFR, optPickup, optCITimings, optBot, optReviewers, optLabels, optAssignees, optRequests, optTimeout)

	// Mutate caller slices after constructing options/PRs.
	reviewers[0].Login = "mutated"
	labels[0] = "mutated"
	assignees[0] = "mutated"
	requests[0] = "mutated"
	timedOut[0] = "mutated"

	// Mutate pr1 pointers and slices.
	*pr1.MergedAt = pr1.MergedAt.Add(24 * time.Hour)
	*pr1.TimeToMergeSeconds = 9999
	*pr1.TimeToFirstReview = 9999
	*pr1.PickupDurationSeconds = 9999
	*pr1.CIDurationSeconds = 9999
	*pr1.CIQueueSeconds = 9999
	*pr1.CITotalComputeSeconds = 9999
	*pr1.TimeToFirstBotReview = 9999
	pr1.Reviewers[0].Login = "pr1-only"
	pr1.Labels[0] = "pr1-only"
	pr1.Assignees[0] = "pr1-only"
	pr1.ReviewRequests[0] = "pr1-only"
	pr1.TopTimedOutChecks[0] = "pr1-only"

	// pr2 must remain untouched.
	if !pr2.MergedAt.Equal(merged) {
		t.Errorf("pr2.MergedAt mutated to %v, want %v", pr2.MergedAt, merged)
	}
	assertFloatPtr(t, "pr2.TimeToMergeSeconds", pr2.TimeToMergeSeconds, 600)
	assertFloatPtr(t, "pr2.TimeToFirstReview", pr2.TimeToFirstReview, 300)
	assertFloatPtr(t, "pr2.PickupDurationSeconds", pr2.PickupDurationSeconds, 120)
	assertFloatPtr(t, "pr2.CIDurationSeconds", pr2.CIDurationSeconds, 60)
	assertFloatPtr(t, "pr2.CIQueueSeconds", pr2.CIQueueSeconds, 5)
	assertFloatPtr(t, "pr2.CITotalComputeSeconds", pr2.CITotalComputeSeconds, 120)
	assertFloatPtr(t, "pr2.TimeToFirstBotReview", pr2.TimeToFirstBotReview, 30)

	if pr2.Reviewers[0].Login != "bob" {
		t.Errorf("pr2.Reviewers[0].Login = %q, want %q", pr2.Reviewers[0].Login, "bob")
	}
	if pr2.Labels[0] != "bug" {
		t.Errorf("pr2.Labels[0] = %q, want %q", pr2.Labels[0], "bug")
	}
	if pr2.Assignees[0] != "alice" {
		t.Errorf("pr2.Assignees[0] = %q, want %q", pr2.Assignees[0], "alice")
	}
	if pr2.ReviewRequests[0] != "carol" {
		t.Errorf("pr2.ReviewRequests[0] = %q, want %q", pr2.ReviewRequests[0], "carol")
	}
	if pr2.TopTimedOutChecks[0] != "unit-tests" {
		t.Errorf("pr2.TopTimedOutChecks[0] = %q, want %q", pr2.TopTimedOutChecks[0], "unit-tests")
	}
}

func assertFloatPtr(t *testing.T, name string, got *float64, want float64) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s = nil, want %v", name, want)
	}
	if *got != want {
		t.Errorf("%s = %v, want %v", name, *got, want)
	}
}
