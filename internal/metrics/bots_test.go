package metrics_test

import (
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/api"
	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/testutil"
)

func TestProcessPRNode_BotReviewsPreserved(t *testing.T) {
	created := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	botTime := created.Add(5 * time.Minute)
	humanTime := created.Add(2 * time.Hour)
	merged := created.Add(4 * time.Hour)

	node := api.GraphQLPRNode{
		Number:    42,
		Title:     "feat: test bot review tracking",
		State:     "MERGED",
		CreatedAt: created,
		UpdatedAt: merged,
		MergedAt:  &merged,
	}
	node.Author.Login = "alice"
	addReview := func(typename, login, state string, submitted time.Time) {
		node.Reviews.Nodes = append(node.Reviews.Nodes, struct {
			Author struct {
				Typename string `json:"__typename"`
				Login    string `json:"login"`
			} `json:"author"`
			State       string    `json:"state"`
			SubmittedAt time.Time `json:"submittedAt"`
			Body        string    `json:"body"`
		}{
			Author: struct {
				Typename string `json:"__typename"`
				Login    string `json:"login"`
			}{Typename: typename, Login: login},
			State:       state,
			SubmittedAt: submitted,
		})
	}
	// Self-review must still be skipped
	addReview("User", "alice", "COMMENTED", created.Add(1*time.Minute))
	// GraphQL Bot account (no [bot] suffix, identified by __typename == "Bot")
	addReview("Bot", "copilot-pull-request-reviewer", "COMMENTED", botTime)
	// Human review must be retained with IsBot=false
	addReview("User", "bob", "APPROVED", humanTime)
	node.Reviews.TotalCount = len(node.Reviews.Nodes)

	pr := metrics.ProcessPRNode(node)

	if len(pr.Reviewers) != 2 {
		t.Fatalf("expected 2 non-self reviewers (1 bot + 1 human), got %d: %+v", len(pr.Reviewers), pr.Reviewers)
	}
	if !pr.Reviewers[0].IsBot || pr.Reviewers[0].Login != "copilot-pull-request-reviewer" {
		t.Errorf("expected first reviewer to be bot, got %+v", pr.Reviewers[0])
	}
	if pr.Reviewers[1].IsBot || pr.Reviewers[1].Login != "bob" {
		t.Errorf("expected second reviewer to be human bob, got %+v", pr.Reviewers[1])
	}

	// Human summary metrics remain unaffected by bot reviews
	if pr.ReviewsCount != 1 {
		t.Errorf("expected human ReviewsCount=1, got %d", pr.ReviewsCount)
	}
	if pr.IsUnreviewed {
		t.Errorf("expected IsUnreviewed=false with human reviewer bob")
	}
	if pr.TimeToFirstReview == nil || *pr.TimeToFirstReview != 7200 {
		t.Errorf("expected human TimeToFirstReview=7200s, got %v", pr.TimeToFirstReview)
	}

	// Bot summary metrics are explicitly populated
	if pr.BotReviewsCount != 1 {
		t.Errorf("expected BotReviewsCount=1, got %d", pr.BotReviewsCount)
	}
	if pr.FirstBotReviewedAt == nil || !pr.FirstBotReviewedAt.Equal(botTime) {
		t.Errorf("expected FirstBotReviewedAt=%v, got %v", botTime, pr.FirstBotReviewedAt)
	}
	if pr.TimeToFirstBotReview == nil || *pr.TimeToFirstBotReview != 300 {
		t.Errorf("expected TimeToFirstBotReview=300s, got %v", pr.TimeToFirstBotReview)
	}
}

func TestBotMatcherAndValidation(t *testing.T) {
	if _, err := metrics.NewBotMatcher("", "[invalid-regex"); err == nil {
		t.Errorf("expected error for invalid regex pattern")
	}

	bm, err := metrics.NewBotMatcher("@Merge-Watch, ci-svc", `^auto-|-bot$`)
	if err != nil {
		t.Fatalf("unexpected NewBotMatcher error: %v", err)
	}

	cases := []struct {
		action metrics.ReviewerAction
		want   bool
	}{
		{metrics.ReviewerAction{Login: "coderabbitai[bot]"}, true},
		{metrics.ReviewerAction{Login: "merge-watch"}, true},
		{metrics.ReviewerAction{Login: "CI-SVC"}, true},
		{metrics.ReviewerAction{Login: "auto-reviewer"}, true},
		{metrics.ReviewerAction{Login: "qa-bot"}, true},
		{metrics.ReviewerAction{Login: "flagged", IsBot: true}, true},
		{metrics.ReviewerAction{Login: "alice"}, false},
	}

	for _, tc := range cases {
		if got := bm.IsBot(tc.action); got != tc.want {
			t.Errorf("IsBot(%+v) = %v, want %v", tc.action, got, tc.want)
		}
	}

	for _, valid := range []string{"", "exclude", "include", "only", "INCLUDE"} {
		if _, err := metrics.ValidateBotsMode(valid); err != nil {
			t.Errorf("expected valid bots mode %q, got err: %v", valid, err)
		}
	}
	if _, err := metrics.ValidateBotsMode("invalid"); err == nil {
		t.Errorf("expected error for invalid bots mode")
	}
}

func TestApplyBotPolicy_ModesAndCustomDetection(t *testing.T) {
	created := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	merged := created.Add(3 * time.Hour)

	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			// PR 1: reviewed by copilot[bot] at +2m, custom bot merge-watch at +5m, human bob at +1h
			testutil.WithNumber(1),
			testutil.WithState("MERGED"),
			testutil.WithCreatedAt(created),
			testutil.WithMergedAt(merged),
			testutil.WithReviewers(
				metrics.ReviewerAction{Login: "copilot[bot]", State: "COMMENTED", SubmittedAt: created.Add(2 * time.Minute), ResponseTimeSeconds: 120, IsBot: true},
				metrics.ReviewerAction{Login: "merge-watch", State: "APPROVED", SubmittedAt: created.Add(5 * time.Minute), ResponseTimeSeconds: 300, IsBot: false},
				metrics.ReviewerAction{Login: "bob", State: "APPROVED", SubmittedAt: created.Add(1 * time.Hour), ResponseTimeSeconds: 3600, IsBot: false},
			),
		),
		testutil.NewMockPR(
			// PR 2: reviewed ONLY by copilot[bot] at +3m
			testutil.WithNumber(2),
			testutil.WithState("MERGED"),
			testutil.WithCreatedAt(created),
			testutil.WithMergedAt(merged),
			testutil.WithReviewers(
				metrics.ReviewerAction{Login: "copilot[bot]", State: "COMMENTED", SubmittedAt: created.Add(3 * time.Minute), ResponseTimeSeconds: 180, IsBot: true},
			),
		),
	}

	// 1. Default exclude + custom --bot-users merge-watch:
	//    PR 1 should have only human bob (TTFR=3600s, BotReviewsCount=2); PR 2 should be unreviewed.
	outExclude := metrics.AggregateMetric(prs, "time", "review", metrics.FilterOptions{
		Bots:     "exclude",
		BotUsers: "merge-watch",
		Detailed: true,
	})
	if len(outExclude.DetailedPRs) != 2 {
		t.Fatalf("expected 2 PRs, got %d", len(outExclude.DetailedPRs))
	}
	pr1 := outExclude.DetailedPRs[0]
	if pr1.ReviewsCount != 1 || pr1.BotReviewsCount != 2 {
		t.Errorf("exclude mode PR1: expected human=1 bot=2, got human=%d bot=%d", pr1.ReviewsCount, pr1.BotReviewsCount)
	}
	if pr1.TimeToFirstReview == nil || *pr1.TimeToFirstReview != 3600 {
		t.Errorf("exclude mode PR1: expected TTFR=3600s (bob), got %v", pr1.TimeToFirstReview)
	}
	pr2 := outExclude.DetailedPRs[1]
	if !pr2.IsUnreviewed || pr2.ReviewsCount != 0 {
		t.Errorf("exclude mode PR2: expected unreviewed, got IsUnreviewed=%v ReviewsCount=%d", pr2.IsUnreviewed, pr2.ReviewsCount)
	}

	// 2. Include mode: PR 1 TTFR becomes 120s (copilot[bot]), PR 2 becomes reviewed (180s)
	outInclude := metrics.AggregateMetric(prs, "team", "unreviewed", metrics.FilterOptions{
		Bots:     "include",
		BotUsers: "merge-watch",
	})
	if outInclude.Summary.ExtraMetrics["unreviewed_merged"].(int) != 0 {
		t.Errorf("include mode: expected 0 unreviewed merged PRs, got %v", outInclude.Summary.ExtraMetrics["unreviewed_merged"])
	}

	// 3. Only mode grouped by reviewer: only bot accounts appear in groups
	outOnly := metrics.AggregateMetric(prs, "time", "review", metrics.FilterOptions{
		Bots:     "only",
		BotUsers: "merge-watch",
		GroupBy:  "reviewer",
	})
	groupKeys := make(map[string]bool)
	for _, g := range outOnly.Groups {
		groupKeys[g.GroupKey] = true
	}
	if !groupKeys["@copilot[bot]"] || !groupKeys["@merge-watch"] || groupKeys["@bob"] {
		t.Errorf("only mode reviewer groups unexpected: %+v", groupKeys)
	}
	// Summary TTFR in only mode should reflect bot response times (120s and 180s -> mean 150s)
	if outOnly.Summary.Mean != 150 {
		t.Errorf("only mode mean TTFR: expected 150s, got %v", outOnly.Summary.Mean)
	}
}
