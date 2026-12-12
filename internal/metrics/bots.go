package metrics

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

// IsDefaultBotLogin reports whether a GitHub login matches built-in bot account conventions
// (such as GitHub App accounts ending in "[bot]").
func IsDefaultBotLogin(login string) bool {
	return strings.HasSuffix(strings.ToLower(strings.TrimSpace(login)), "[bot]")
}

// BotMatcher classifies reviewer accounts as bots using built-in conventions,
// explicit usernames (--bot-users), and an optional regular expression (--bot-pattern).
type BotMatcher struct {
	users   map[string]struct{}
	pattern *regexp.Regexp
}

// NewBotMatcher compiles a BotMatcher from comma-separated usernames and an optional regex pattern.
func NewBotMatcher(botUsers, botPattern string) (*BotMatcher, error) {
	bm := &BotMatcher{
		users: make(map[string]struct{}),
	}

	if botUsers != "" {
		for _, raw := range strings.Split(botUsers, ",") {
			u := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(raw)), "@")
			if u != "" {
				bm.users[u] = struct{}{}
			}
		}
	}

	if strings.TrimSpace(botPattern) != "" {
		re, err := regexp.Compile(botPattern)
		if err != nil {
			return nil, fmt.Errorf("invalid --bot-pattern regex %q: %w", botPattern, err)
		}
		bm.pattern = re
	}

	return bm, nil
}

// IsBot reports whether the given ReviewerAction should be classified as a bot review.
func (bm *BotMatcher) IsBot(action ReviewerAction) bool {
	if action.IsBot || IsDefaultBotLogin(action.Login) {
		return true
	}
	if bm == nil {
		return false
	}
	norm := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(action.Login)), "@")
	if _, ok := bm.users[norm]; ok {
		return true
	}
	if bm.pattern != nil && bm.pattern.MatchString(action.Login) {
		return true
	}
	return false
}

// ValidateBotsMode checks that the --bots flag value is one of "", "exclude", "include", or "only".
func ValidateBotsMode(mode string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(mode))
	if norm == "" {
		return "exclude", nil
	}
	switch norm {
	case "exclude", "include", "only":
		return norm, nil
	default:
		return "", fmt.Errorf("invalid --bots mode %q (must be 'exclude', 'include', or 'only')", mode)
	}
}

// ApplyBotPolicy returns a slice of ProcessedPRs with review metrics projected according to
// opts.Bots ("exclude", "include", "only"), opts.BotUsers, and opts.BotPattern.
func ApplyBotPolicy(prs []ProcessedPR, opts FilterOptions) []ProcessedPR {
	mode := strings.ToLower(strings.TrimSpace(opts.Bots))
	if mode == "" {
		mode = "exclude"
	}

	matcher, err := NewBotMatcher(opts.BotUsers, opts.BotPattern)
	if err != nil {
		// Fall back to default matcher if called programmatically with an unvalidated regex.
		matcher = &BotMatcher{}
	}

	out := make([]ProcessedPR, len(prs))
	for i, pr := range prs {
		out[i] = projectPRForBotPolicy(pr, mode, matcher)
	}
	return out
}

func projectPRForBotPolicy(pr ProcessedPR, mode string, matcher *BotMatcher) ProcessedPR {
	// If the PR has no individual ReviewerActions (e.g. synthetic test records or unreviewed PRs),
	// preserve pre-populated scalar fields in exclude/include modes and project bot scalars in only mode.
	if len(pr.Reviewers) == 0 {
		if mode == "only" {
			if pr.BotReviewsCount > 0 {
				pr.ReviewsCount = pr.BotReviewsCount
				pr.IsUnreviewed = false
				pr.FirstReviewedAt = pr.FirstBotReviewedAt
				pr.TimeToFirstReview = pr.TimeToFirstBotReview
				pr.PickupDurationSeconds = pr.TimeToFirstBotReview
			} else {
				pr.ReviewsCount = 0
				pr.ReviewRoundtrips = 0
				pr.IsUnreviewed = true
				pr.FirstReviewedAt = nil
				pr.TimeToFirstReview = nil
				pr.PickupDurationSeconds = nil
				pr.ActiveReviewSeconds = nil
			}
		}
		return pr
	}

	var humanReviews []ReviewerAction
	var botReviews []ReviewerAction
	var allReviews []ReviewerAction
	reclassifiedAsBot := 0

	for _, r := range pr.Reviewers {
		wasBot := r.IsBot
		if matcher.IsBot(r) {
			if !wasBot {
				reclassifiedAsBot++
			}
			r.IsBot = true
			botReviews = append(botReviews, r)
		} else {
			r.IsBot = false
			humanReviews = append(humanReviews, r)
		}
		allReviews = append(allReviews, r)
	}

	// Always keep bot summary fields accurate under the active BotMatcher
	if len(botReviews) > 0 || reclassifiedAsBot > 0 {
		pr.BotReviewsCount = len(botReviews)
		pr.FirstBotReviewedAt = nil
		pr.TimeToFirstBotReview = nil
		if len(botReviews) > 0 {
			firstBot := earliestReviewTime(botReviews)
			pr.FirstBotReviewedAt = &firstBot
			ttfb := firstBot.Sub(pr.ReadyForReviewAt).Seconds()
			if ttfb < 0 {
				ttfb = 0
			}
			pr.TimeToFirstBotReview = &ttfb
		}
	}

	// Fast path: in default exclude mode with no newly reclassified bots, keep pre-computed human scalar metrics
	// intact (preserving synthetic test fixtures and ProcessPRNode's human-only calculations) while filtering
	// bot ReviewerActions out of pr.Reviewers.
	if mode == "exclude" && reclassifiedAsBot == 0 {
		pr.Reviewers = humanReviews
		if len(humanReviews) == 0 && len(botReviews) > 0 {
			pr.ReviewsCount = 0
			pr.IsUnreviewed = true
		}
		return pr
	}

	var active []ReviewerAction
	switch mode {
	case "include":
		active = allReviews
	case "only":
		active = botReviews
	default:
		active = humanReviews
	}

	pr.Reviewers = active
	pr.ReviewsCount = len(active)
	pr.IsUnreviewed = len(active) == 0

	roundtrips := 0
	for _, r := range active {
		if r.State == "CHANGES_REQUESTED" {
			roundtrips++
		}
	}
	pr.ReviewRoundtrips = roundtrips

	pr.FirstReviewedAt = nil
	pr.TimeToFirstReview = nil
	pr.PickupDurationSeconds = nil
	pr.ActiveReviewSeconds = nil

	if len(active) > 0 {
		first := earliestReviewTime(active)
		pr.FirstReviewedAt = &first
		ttfr := first.Sub(pr.ReadyForReviewAt).Seconds()
		if ttfr < 0 {
			ttfr = 0
		}
		pr.TimeToFirstReview = &ttfr
		pickup := ttfr
		pr.PickupDurationSeconds = &pickup

		if pr.MergedAt != nil {
			activeReview := pr.MergedAt.Sub(first).Seconds()
			if activeReview < 0 {
				activeReview = 0
			}
			pr.ActiveReviewSeconds = &activeReview
		}
	}

	return pr
}

func earliestReviewTime(actions []ReviewerAction) time.Time {
	earliest := actions[0].SubmittedAt
	for _, a := range actions[1:] {
		if a.SubmittedAt.Before(earliest) {
			earliest = a.SubmittedAt
		}
	}
	return earliest
}
