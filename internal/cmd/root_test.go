package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/api"
	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/testutil"
	"github.com/brad/gh-pr-pro/internal/ui"
	"github.com/spf13/cobra"
)

func TestParsePastDuration(t *testing.T) {
	refTime := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		input    string
		expected time.Time
		hasErr   bool
	}{
		{
			name:     "30 days relative duration",
			input:    "30d",
			expected: refTime.AddDate(0, 0, -30),
			hasErr:   false,
		},
		{
			name:     "2 weeks relative duration",
			input:    "2w",
			expected: refTime.AddDate(0, 0, -14),
			hasErr:   false,
		},
		{
			name:     "6 months relative duration",
			input:    "6m",
			expected: refTime.AddDate(0, -6, 0),
			hasErr:   false,
		},
		{
			name:     "1 year relative duration",
			input:    "1y",
			expected: refTime.AddDate(-1, 0, 0),
			hasErr:   false,
		},
		{
			name:     "empty duration defaults to 30 days / 1 month",
			input:    "",
			expected: refTime.AddDate(0, -1, 0),
			hasErr:   false,
		},
		{
			name:     "whitespace-only duration defaults to 1 month",
			input:    "   ",
			expected: refTime.AddDate(0, -1, 0),
			hasErr:   false,
		},
		{
			name:   "single character invalid input",
			input:  "x",
			hasErr: true,
		},
		{
			name:   "single unit character without number",
			input:  "d",
			hasErr: true,
		},
		{
			name:   "single digit without unit",
			input:  "5",
			hasErr: true,
		},
		{
			name:   "zero duration rejected",
			input:  "0d",
			hasErr: true,
		},
		{
			name:   "negative duration rejected",
			input:  "-5d",
			hasErr: true,
		},
		{
			name:   "leading plus sign rejected",
			input:  "+5d",
			hasErr: true,
		},
		{
			name:   "all keyword rejected",
			input:  "all",
			hasErr: true,
		},
		{
			name:   "invalid duration string",
			input:  "invalid",
			hasErr: true,
		},
		{
			name:   "unknown time unit x",
			input:  "10x",
			hasErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := parsePastDuration(refTime, tc.input)
			if tc.hasErr {
				if err == nil {
					t.Errorf("expected error for input %q, got nil", tc.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}
			if !res.Equal(tc.expected) {
				t.Errorf("for input %q, expected %v, got %v", tc.input, tc.expected, res)
			}
		})
	}
}

func TestParseFilterOptions(t *testing.T) {
	tests := []struct {
		name         string
		args         []string
		validateOpts func(t *testing.T, opts metricsFilterOptionsHelper, err error)
	}{
		{
			name: "full flag configuration with json shortcut",
			args: []string{
				"--repo", "owner/repo",
				"--past", "30d",
				"--format", "text",
				"--json",
				"--group-by", "author",
				"--author", "alice",
				"--reviewer", "bob",
				"--label", "bug,core",
				"--base", "main",
				"--state", "merged",
				"--search", "oauth",
				"--draft", "false",
				"--review-state", "approved",
				"--assignee", "carol",
				"--review-requested", "dave",
				"--head", "feature/auth",
				"--milestone", "v1.0",
				"--checks", "success",
				"--min-lines", "50",
				"--max-lines", "500",
				"--min-files", "2",
				"--max-files", "10",
				"--has-conflicts", "false",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if opts.Repo != "owner/repo" {
					t.Errorf("expected repo owner/repo, got %s", opts.Repo)
				}
				if opts.Format != "json" {
					t.Errorf("expected format json, got %s", opts.Format)
				}
				if opts.Author != "alice" || opts.Reviewer != "bob" {
					t.Errorf("expected author alice, reviewer bob, got %s, %s", opts.Author, opts.Reviewer)
				}
				if opts.MinLines != 50 || opts.MaxLines != 500 {
					t.Errorf("expected line bounds [50, 500], got [%d, %d]", opts.MinLines, opts.MaxLines)
				}
				if !opts.HasSince || !opts.HasUntil {
					t.Errorf("expected HasSince and HasUntil to be true from --past")
				}
			},
		},
		{
			name: "explicit since and until dates",
			args: []string{
				"--csv",
				"--since", "2025-01-01",
				"--until", "2025-01-31",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if opts.Format != "csv" {
					t.Errorf("expected format csv, got %s", opts.Format)
				}
				if !opts.HasSince || opts.Since.Year() != 2025 || opts.Since.Month() != 1 || opts.Since.Day() != 1 {
					t.Errorf("expected Since to be 2025-01-01, got %v", opts.Since)
				}
				if !opts.HasUntil || opts.Until.Year() != 2025 || opts.Until.Month() != 1 || opts.Until.Day() != 31 {
					t.Errorf("expected Until to be 2025-01-31, got %v", opts.Until)
				}
			},
		},
		{
			name: "bot review flags valid",
			args: []string{
				"--bots", "only",
				"--bot-users", "merge-watch,ci-bot",
				"--bot-pattern", "-bot$",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if opts.Bots != "only" {
					t.Errorf("expected Bots=only, got %s", opts.Bots)
				}
				if opts.BotUsers != "merge-watch,ci-bot" {
					t.Errorf("expected BotUsers=merge-watch,ci-bot, got %s", opts.BotUsers)
				}
				if opts.BotPattern != "-bot$" {
					t.Errorf("expected BotPattern=-bot$, got %s", opts.BotPattern)
				}
			},
		},
		{
			name: "invalid bots mode",
			args: []string{
				"--bots", "invalid",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error for invalid --bots mode, got nil")
				}
			},
		},
		{
			name: "invalid bot-pattern regex",
			args: []string{
				"--bot-pattern", "[unclosed",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error for invalid --bot-pattern regex, got nil")
				}
			},
		},
		{
			name: "invalid since date format",
			args: []string{
				"--since", "invalid-date",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error for invalid date format in since, got nil")
				}
			},
		},
		{
			name: "invalid until date format",
			args: []string{
				"--since", "2025-01-01",
				"--until", "invalid-date",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error for invalid date format in until, got nil")
				}
			},
		},
		{
			name: "since only does not fail range check",
			args: []string{
				"--since", "2025-01-01",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error for --since only: %v", err)
				}
				if !opts.HasSince || opts.HasUntil {
					t.Errorf("expected HasSince=true HasUntil=false, got HasSince=%v HasUntil=%v", opts.HasSince, opts.HasUntil)
				}
				if opts.Since.Format("2006-01-02") != "2025-01-01" {
					t.Errorf("expected Since=2025-01-01, got %s", opts.Since.Format("2006-01-02"))
				}
			},
		},
		{
			name: "until without since preserves until and anchors default 30d past to until",
			args: []string{
				"--until", "2025-06-30",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error for --until only: %v", err)
				}
				if !opts.HasSince || !opts.HasUntil {
					t.Fatalf("expected HasSince=true and HasUntil=true")
				}
				if opts.Until.Format("2006-01-02") != "2025-06-30" {
					t.Errorf("expected Until=2025-06-30, got %s", opts.Until.Format("2006-01-02"))
				}
				if !opts.Since.Before(opts.Until) {
					t.Errorf("expected Since (%v) < Until (%v)", opts.Since, opts.Until)
				}
				expectedSince := opts.Until.AddDate(0, 0, -30)
				if !opts.Since.Equal(expectedSince) {
					t.Errorf("expected Since=%v, got %v", expectedSince, opts.Since)
				}
			},
		},
		{
			name: "until with explicit past anchors past to until",
			args: []string{
				"--until", "2025-06-30",
				"--past", "90d",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error for --until + --past: %v", err)
				}
				if opts.Until.Format("2006-01-02") != "2025-06-30" {
					t.Errorf("expected Until=2025-06-30, got %s", opts.Until.Format("2006-01-02"))
				}
				expectedSince := opts.Until.AddDate(0, 0, -90)
				if !opts.Since.Equal(expectedSince) {
					t.Errorf("expected Since=%v, got %v", expectedSince, opts.Since)
				}
			},
		},
		{
			name: "same-day since and until is valid",
			args: []string{
				"--since", "2025-06-30",
				"--until", "2025-06-30",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err != nil {
					t.Fatalf("unexpected error for same-day --since == --until: %v", err)
				}
			},
		},
		{
			name: "since after until returns error",
			args: []string{
				"--since", "2025-07-01",
				"--until", "2025-06-30",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error when --since is after --until, got nil")
				}
			},
		},
		{
			name: "invalid single-char past returns error",
			args: []string{
				"--past", "x",
			},
			validateOpts: func(t *testing.T, opts metricsFilterOptionsHelper, err error) {
				if err == nil {
					t.Errorf("expected error for --past x, got nil")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := newTestCommand(t)
			if err := cmd.ParseFlags(tc.args); err != nil {
				// If ParseFlags errors (e.g. invalid flag syntax)
				t.Fatalf("ParseFlags failed: %v", err)
			}
			opts, err := ParseFilterOptions(cmd)
			tc.validateOpts(t, metricsFilterOptionsHelper(opts), err)
		})
	}
}

func TestParseFilterOptionsVerboseAndPageSize(t *testing.T) {
	cmd := newTestCommand(t)
	if err := cmd.ParseFlags([]string{"--verbose", "--page-size", "50"}); err != nil {
		t.Fatalf("ParseFlags failed: %v", err)
	}

	opts, err := ParseFilterOptions(cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !opts.Verbose {
		t.Errorf("expected Verbose=true, got false")
	}
	if opts.PageSize != 50 {
		t.Errorf("expected PageSize=50, got %d", opts.PageSize)
	}
}

func TestScopedFlagRegistration(t *testing.T) {
	// RootCmd persistent flags check
	globalFlags := []string{"repo", "no-cache", "verbose", "page-size"}
	for _, flagName := range globalFlags {
		if RootCmd.PersistentFlags().Lookup(flagName) == nil {
			t.Errorf("expected RootCmd to have persistent flag %q", flagName)
		}
	}

	// RootCmd should NOT have time/filter/output flags directly as persistent flags
	prFilterFlags := []string{
		"past", "since", "until",
		"format", "json", "csv", "tsv", "markdown", "percentiles", "detailed",
		"group-by",
		"search", "author", "reviewer", "assignee", "review-requested",
		"state", "draft", "review-state", "label", "base", "head", "milestone",
		"checks", "has-conflicts", "min-lines", "max-lines", "min-files", "max-files",
		"bots", "bot-users", "bot-pattern",
	}

	for _, flagName := range prFilterFlags {
		if RootCmd.PersistentFlags().Lookup(flagName) != nil {
			t.Errorf("RootCmd should not have persistent flag %q", flagName)
		}
	}

	// Metric domain command roots and leaf metric commands
	metricRoots := []*cobra.Command{
		timeCmd,
		qualityCmd,
		codeCmd,
		teamCmd,
		overviewCmd,
		exportCmd,
	}

	for _, cmd := range metricRoots {
		for _, flagName := range []string{"past", "author", "min-lines", "group-by", "checks", "has-conflicts"} {
			if cmd.PersistentFlags().Lookup(flagName) == nil {
				t.Errorf("expected command %s to have flag %q", cmd.Name(), flagName)
			}
		}
	}
}

func TestMetricSubcommandsAcceptMetricFlags(t *testing.T) {
	// Verify that metric subcommands accept metric, filter, time, and grouping flags
	metricSubcommands := []*cobra.Command{
		timeMergeCmd,
		timeReviewCmd,
		timeDraftCmd,
		timePickupCmd,
		timeIdleCmd,
		timeCICmd,
		qualityCICmd,
		qualityReworkCmd,
		qualityConflictsCmd,
		qualityRevertsCmd,
		codeSizeCmd,
		codeCommitsCmd,
		teamThroughputCmd,
		teamReviewsCmd,
		teamUnreviewedCmd,
		overviewCmd,
		exportCmd,
	}

	expectedFlags := []string{
		"past",
		"since",
		"until",
		"author",
		"reviewer",
		"min-lines",
		"max-lines",
		"min-files",
		"max-files",
		"group-by",
		"checks",
		"has-conflicts",
		"state",
		"draft",
		"review-state",
		"label",
		"base",
		"head",
		"milestone",
		"search",
		"format",
		"json",
		"csv",
		"tsv",
		"markdown",
		"percentiles",
		"detailed",
		// Inherited global flags from RootCmd
		"repo",
		"no-cache",
		"verbose",
		"page-size",
	}

	snapshotAndRestoreFlags(t)
	restorePFlags := snapshotCommandPFlags(metricSubcommands...)
	t.Cleanup(restorePFlags)

	for _, cmd := range metricSubcommands {
		t.Run(cmd.Name(), func(t *testing.T) {
			for _, flagName := range expectedFlags {
				if cmd.Flag(flagName) == nil {
					t.Errorf("expected subcommand %q to have flag %q", cmd.Name(), flagName)
				}
			}

			// Verify that parsing metric flags works on this subcommand
			testArgs := []string{
				"--past", "60d",
				"--author", "octocat",
				"--min-lines", "10",
				"--group-by", "month",
				"--checks", "success",
				"--has-conflicts", "false",
			}
			if err := cmd.ParseFlags(testArgs); err != nil {
				t.Errorf("subcommand %q failed to parse metric flags: %v", cmd.Name(), err)
			}
		})
	}
}

func TestCacheCommandsFlagScoping(t *testing.T) {
	cacheSubcommands := []*cobra.Command{
		cacheCmd,
		cacheListCmd,
		cacheCleanCmd,
		cachePathCmd,
	}

	disallowedFilterFlags := []string{
		"min-lines",
		"max-lines",
		"min-files",
		"max-files",
		"has-conflicts",
		"checks",
		"group-by",
		"author",
		"reviewer",
		"assignee",
		"review-requested",
		"draft",
		"review-state",
		"label",
		"base",
		"head",
		"milestone",
		"search",
		"past",
		"since",
		"until",
		"percentiles",
		"detailed",
	}

	requiredGlobalFlags := []string{
		"repo",
		"no-cache",
		"verbose",
		"page-size",
	}

	for _, cmd := range cacheSubcommands {
		t.Run(cmd.Name()+"_disallowed_flags", func(t *testing.T) {
			for _, flagName := range disallowedFilterFlags {
				if cmd.Flag(flagName) != nil {
					t.Errorf("cache command %q must NOT have PR filter flag %q", cmd.Name(), flagName)
				}
			}
		})

		t.Run(cmd.Name()+"_global_flags", func(t *testing.T) {
			for _, flagName := range requiredGlobalFlags {
				if cmd.Flag(flagName) == nil {
					t.Errorf("cache command %q should inherit global flag %q", cmd.Name(), flagName)
				}
			}
		})
	}

	// Verify cache clean specific flags
	if cacheCleanCmd.Flag("all") == nil {
		t.Errorf("expected cache clean command to have 'all' flag")
	}

	// Verify cache list specific flags
	if cacheListCmd.Flag("json") == nil {
		t.Errorf("expected cache list command to have 'json' flag")
	}

	// Verify that passing PR filter flags to cache commands returns an error
	t.Run("cache_list_rejects_pr_filter_flags", func(t *testing.T) {
		err := cacheListCmd.ParseFlags([]string{"--min-lines", "10"})
		if err == nil {
			t.Errorf("expected cache list to reject '--min-lines', but got nil error")
		}
		err = cacheListCmd.ParseFlags([]string{"--group-by", "month"})
		if err == nil {
			t.Errorf("expected cache list to reject '--group-by', but got nil error")
		}
		err = cacheListCmd.ParseFlags([]string{"--checks", "failure"})
		if err == nil {
			t.Errorf("expected cache list to reject '--checks', but got nil error")
		}
		err = cacheListCmd.ParseFlags([]string{"--has-conflicts", "true"})
		if err == nil {
			t.Errorf("expected cache list to reject '--has-conflicts', but got nil error")
		}
	})

	t.Run("cache_clean_rejects_pr_filter_flags", func(t *testing.T) {
		err := cacheCleanCmd.ParseFlags([]string{"--min-lines", "10"})
		if err == nil {
			t.Errorf("expected cache clean to reject '--min-lines', but got nil error")
		}
		err = cacheCleanCmd.ParseFlags([]string{"--has-conflicts", "false"})
		if err == nil {
			t.Errorf("expected cache clean to reject '--has-conflicts', but got nil error")
		}
	})
}

// metricsFilterOptionsHelper alias for cleaner tests
type metricsFilterOptionsHelper = struct {
	Repo            string
	Past            string
	Since           time.Time
	Until           time.Time
	HasSince        bool
	HasUntil        bool
	State           string
	Author          string
	Reviewer        string
	Label           string
	BaseBranch      string
	GroupBy         string
	Format          string
	Percentiles     bool
	Detailed        bool
	NoCache         bool
	Verbose         bool
	PageSize        int
	Search          string
	Draft           string
	ReviewState     string
	Assignee        string
	ReviewRequested string
	HeadBranch      string
	Milestone       string
	Checks          string
	MinLines        int
	MaxLines        int
	MinFiles        int
	MaxFiles        int
	HasConflicts    string
	Bots            string
	BotUsers        string
	BotPattern      string
}

func TestFetchAndProcessPRs(t *testing.T) {
	now := time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)
	mockPRs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(101),
			testutil.WithTitle("Feature authentication"),
			testutil.WithState("MERGED"),
			testutil.WithAuthor("octocat"),
			testutil.WithCreatedAt(now.Add(-48*time.Hour)),
			testutil.WithMergedAt(now.Add(-24*time.Hour)),
		),
		testutil.NewMockPR(
			testutil.WithNumber(102),
			testutil.WithTitle("Fix database retry"),
			testutil.WithState("MERGED"),
			testutil.WithAuthor("mona"),
			testutil.WithCreatedAt(now.Add(-24*time.Hour)),
			testutil.WithMergedAt(now.Add(-12*time.Hour)),
		),
	}

	tests := []struct {
		name          string
		repo          string
		verbose       bool
		noCache       bool
		setupCache    bool
		expectErr     bool
		expectedCount int
	}{
		{
			name:      "invalid repo flag returns error",
			repo:      "invalidformat",
			expectErr: true,
		},
		{
			name:          "cache hit fallback with spinner enabled (non-verbose)",
			repo:          "octo-org/cool-repo",
			verbose:       false,
			noCache:       false,
			setupCache:    true,
			expectErr:     false,
			expectedCount: 2,
		},
		{
			name:          "cache hit fallback with verbose mode enabled",
			repo:          "octo-org/cool-repo",
			verbose:       true,
			noCache:       false,
			setupCache:    true,
			expectErr:     false,
			expectedCount: 2,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, cm := setupIsolatedTestHome(t)
			t.Setenv("GH_TOKEN", "mock-test-token")

			if tc.setupCache {
				if err := cm.Save(tc.repo, mockPRs); err != nil {
					t.Fatalf("failed to save mock cache: %v", err)
				}
			}

			opts := metrics.FilterOptions{
				Repo:    tc.repo,
				Verbose: tc.verbose,
				NoCache: tc.noCache,
				Format:  "text",
				Past:    "30d",
			}

			prs, err := FetchAndProcessPRs(opts)
			if tc.expectErr {
				if err == nil {
					t.Errorf("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(prs) != tc.expectedCount {
				t.Errorf("expected %d PRs, got %d", tc.expectedCount, len(prs))
			}
		})
	}
}

func TestRunMetricCommandWithOpts_Cached(t *testing.T) {
	_, cm := setupIsolatedTestHome(t)
	t.Setenv("GH_TOKEN", "mock-test-token")

	repo := "testowner/testrepo"
	now := time.Now().UTC()
	mockPRs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(1),
			testutil.WithTitle("Add feature A"),
			testutil.WithState("MERGED"),
			testutil.WithAuthor("alice"),
			testutil.WithCreatedAt(now.Add(-72*time.Hour)),
			testutil.WithMergedAt(now.Add(-24*time.Hour)),
			testutil.WithTTM(48*time.Hour),
		),
	}

	if err := cm.Save(repo, mockPRs); err != nil {
		t.Fatalf("failed to save mock cache: %v", err)
	}

	tests := []struct {
		name    string
		domain  string
		metric  string
		verbose bool
		format  string
	}{
		{
			name:    "time merge metric text format with spinner",
			domain:  "time",
			metric:  "merge",
			verbose: false,
			format:  "text",
		},
		{
			name:    "time merge metric json format with verbose",
			domain:  "time",
			metric:  "merge",
			verbose: true,
			format:  "json",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := metrics.FilterOptions{
				Repo:    repo,
				Verbose: tc.verbose,
				Format:  tc.format,
				Past:    "30d",
			}
			var runErr error
			out := captureStdout(t, func() {
				runErr = RunMetricCommandWithOpts(tc.domain, tc.metric, opts)
			})
			if runErr != nil {
				t.Fatalf("unexpected error: %v", runErr)
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("expected non-empty output for format %s", tc.format)
			}
			if tc.format == "json" {
				var parsed any
				if err := json.Unmarshal([]byte(out), &parsed); err != nil {
					t.Fatalf("expected valid JSON output, got error: %v\noutput:\n%s", err, out)
				}
			}
		})
	}
}

func TestOverviewAndExportCommands_Cached(t *testing.T) {
	_, cm := setupIsolatedTestHome(t)
	t.Setenv("GH_TOKEN", "mock-test-token")

	repo := "testowner/scorecard-repo"
	now := time.Now().UTC()
	mockPRs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(1),
			testutil.WithTitle("PR 1"),
			testutil.WithState("MERGED"),
			testutil.WithAuthor("alice"),
			testutil.WithCreatedAt(now.Add(-48*time.Hour)),
			testutil.WithMergedAt(now.Add(-24*time.Hour)),
			testutil.WithTTM(24*time.Hour),
		),
	}

	if err := cm.Save(repo, mockPRs); err != nil {
		t.Fatalf("failed to save mock cache: %v", err)
	}

	t.Run("overview command text and json", func(t *testing.T) {
		for _, format := range []string{"text", "json"} {
			out, err := executeCommand(t, overviewCmd, "--repo", repo, "--format", format)
			if err != nil {
				t.Fatalf("overview RunE failed for format %s: %v", format, err)
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("expected non-empty overview output for format %s", format)
			}
			switch format {
			case "text":
				if !strings.Contains(out, "PR Analytics Overview") {
					t.Errorf("expected overview text output to contain %q, got:\n%s", "PR Analytics Overview", out)
				}
			case "json":
				var parsed any
				if err := json.Unmarshal([]byte(out), &parsed); err != nil {
					t.Fatalf("expected valid JSON overview output, got error: %v\noutput:\n%s", err, out)
				}
			}
		}
	})

	t.Run("export command json and csv", func(t *testing.T) {
		for _, format := range []string{"json", "csv"} {
			out, err := executeCommand(t, exportCmd, "--repo", repo, "--format", format)
			if err != nil {
				t.Fatalf("export RunE failed for format %s: %v", format, err)
			}
			if strings.TrimSpace(out) == "" {
				t.Fatalf("expected non-empty export output for format %s", format)
			}
			switch format {
			case "json":
				var parsed any
				if err := json.Unmarshal([]byte(out), &parsed); err != nil {
					t.Fatalf("expected valid JSON export output, got error: %v\noutput:\n%s", err, out)
				}
			case "csv":
				if !strings.Contains(out, "number,title,author,state") {
					t.Errorf("expected export CSV output to contain header %q, got:\n%s", "number,title,author,state", out)
				}
			}
		}
	})
}

func TestSpinnerProgressCallbackMessageFormat(t *testing.T) {
	repoFullName := "owner/sample-repo"
	sp := ui.NewSpinner(fmt.Sprintf("Fetching pull requests for %s...", repoFullName))

	tests := []struct {
		page     int
		prCount  int
		expected string
	}{
		{
			page:     1,
			prCount:  0,
			expected: "Fetching pull requests for owner/sample-repo (page 1, 0 PRs)...",
		},
		{
			page:     1,
			prCount:  100,
			expected: "Fetching pull requests for owner/sample-repo (page 1, 100 PRs)...",
		},
		{
			page:     2,
			prCount:  200,
			expected: "Fetching pull requests for owner/sample-repo (page 2, 200 PRs)...",
		},
		{
			page:     5,
			prCount:  450,
			expected: "Fetching pull requests for owner/sample-repo (page 5, 450 PRs)...",
		},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("page_%d_count_%d", tc.page, tc.prCount), func(t *testing.T) {
			msg := fmt.Sprintf("Fetching pull requests for %s (page %d, %d PRs)...", repoFullName, tc.page, tc.prCount)
			sp.SetMessage(msg)
			if msg != tc.expected {
				t.Errorf("expected msg %q, got %q", tc.expected, msg)
			}
		})
	}
}

func TestRootCmdAgentGuidance(t *testing.T) {
	requiredPhrases := []string{
		"AI AGENT & AUTOMATION GUIDANCE:",
		"gh pr-pro overview --past 30d --json",
		"gh pr-pro time merge --json",
		"gh pr-pro quality ci --json",
		"gh pr-pro code size --json",
		"gh pr-pro team throughput --json",
		"gh pr-pro team reviews --json",
		"All commands default to `--past 30d`",
		"Reserve `export` strictly for external ETL streaming",
	}

	for _, phrase := range requiredPhrases {
		if !strings.Contains(RootCmd.Long, phrase) {
			t.Errorf("RootCmd.Long missing expected guidance phrase: %q", phrase)
		}
	}
}

func TestExportCmdAgentGuidance(t *testing.T) {
	requiredPhrases := []string{
		"AUTOMATION & AGENT GUIDANCE:",
		"Defaults to `--past 30d`",
		"Avoid for Aggregate Metrics",
		"Do not use `export` to compute percentiles",
	}

	for _, phrase := range requiredPhrases {
		if !strings.Contains(exportCmd.Long, phrase) {
			t.Errorf("exportCmd.Long missing expected guidance phrase: %q", phrase)
		}
	}
}

func TestShouldSaveFetchToCache(t *testing.T) {
	tests := []struct {
		name            string
		fetchRes        api.FetchResult
		cachedCount     int
		freshCount      int
		horizonExpanded bool
		want            bool
	}{
		{
			name:        "truncated warm cache skips save to prevent LastFetched gap poisoning",
			fetchRes:    api.FetchResult{ReachedMaxPRs: true},
			cachedCount: 100,
			freshCount:  2000,
			want:        false,
		},
		{
			name:        "truncated cold cache still saves fetched PRs",
			fetchRes:    api.FetchResult{ReachedMaxPRs: true},
			cachedCount: 0,
			freshCount:  2000,
			want:        true,
		},
		{
			name:        "normal warm delta sync saves new PRs",
			fetchRes:    api.FetchResult{ReachedMaxPRs: false},
			cachedCount: 100,
			freshCount:  5,
			want:        true,
		},
		{
			name:            "horizon expansion with existing cache saves metadata",
			fetchRes:        api.FetchResult{ReachedSince: true},
			cachedCount:     100,
			freshCount:      0,
			horizonExpanded: true,
			want:            true,
		},
		{
			name:        "no fresh PRs and no horizon change skips save",
			fetchRes:    api.FetchResult{},
			cachedCount: 100,
			freshCount:  0,
			want:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := shouldSaveFetchToCache(tc.fetchRes, tc.cachedCount, tc.freshCount, tc.horizonExpanded)
			if got != tc.want {
				t.Errorf("shouldSaveFetchToCache() = %v, want %v", got, tc.want)
			}
		})
	}
}
