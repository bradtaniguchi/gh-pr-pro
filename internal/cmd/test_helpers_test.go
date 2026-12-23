package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/brad/gh-pr-pro/internal/cache"
	"github.com/spf13/cobra"
)

// setupIsolatedTestHome configures an isolated temporary home directory across
// POSIX (HOME) and Windows (USERPROFILE) environments, returning the path and an
// initialized CacheManager targeting the isolated directory.
func setupIsolatedTestHome(t *testing.T) (string, *cache.CacheManager) {
	t.Helper()
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)
	t.Setenv("USERPROFILE", tempHome)

	cm, err := cache.NewCacheManager()
	if err != nil {
		t.Fatalf("failed to create isolated cache manager: %v", err)
	}
	return tempHome, cm
}

// captureStdout redirects os.Stdout for the duration of fn and returns the
// captured output. Tests using this helper MUST NOT call t.Parallel() because
// it mutates process-global os.Stdout.
func captureStdout(t *testing.T, fn func()) (out string) {
	t.Helper()

	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}

	os.Stdout = w

	outCh := make(chan string, 1)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		_ = r.Close()
		outCh <- buf.String()
	}()

	defer func() {
		os.Stdout = oldStdout
		_ = w.Close()
		out = <-outCh
	}()

	fn()
	return out
}

// flagSnapshot holds a point-in-time copy of all package-level flag variables
// defined in root.go and cache.go.
type flagSnapshot struct {
	// root.go flags (36)
	repo            string
	past            string
	since           string
	until           string
	format          string
	json            bool
	csv             bool
	tsv             bool
	markdown        bool
	groupBy         string
	author          string
	reviewer        string
	label           string
	base            string
	state           string
	percentiles     bool
	detailed        bool
	noCache         bool
	search          string
	draft           string
	reviewState     string
	assignee        string
	reviewRequested string
	head            string
	milestone       string
	checks          string
	minLines        int
	maxLines        int
	minFiles        int
	maxFiles        int
	conflicts       string
	bots            string
	botUsers        string
	botPattern      string
	verbose         bool
	pageSize        int

	// cache.go flags (7)
	cacheAll           bool
	cacheListJSON      bool
	cacheStatusJSON    bool
	cacheOutdated      bool
	cacheCorrupt       bool
	cacheMigrateAll    bool
	cacheMigrateDryRun bool
}

func captureFlagSnapshot() flagSnapshot {
	return flagSnapshot{
		repo:            flagRepo,
		past:            flagPast,
		since:           flagSince,
		until:           flagUntil,
		format:          flagFormat,
		json:            flagJSON,
		csv:             flagCSV,
		tsv:             flagTSV,
		markdown:        flagMarkdown,
		groupBy:         flagGroupBy,
		author:          flagAuthor,
		reviewer:        flagReviewer,
		label:           flagLabel,
		base:            flagBase,
		state:           flagState,
		percentiles:     flagPercentiles,
		detailed:        flagDetailed,
		noCache:         flagNoCache,
		search:          flagSearch,
		draft:           flagDraft,
		reviewState:     flagReviewState,
		assignee:        flagAssignee,
		reviewRequested: flagReviewRequested,
		head:            flagHead,
		milestone:       flagMilestone,
		checks:          flagChecks,
		minLines:        flagMinLines,
		maxLines:        flagMaxLines,
		minFiles:        flagMinFiles,
		maxFiles:        flagMaxFiles,
		conflicts:       flagConflicts,
		bots:            flagBots,
		botUsers:        flagBotUsers,
		botPattern:      flagBotPattern,
		verbose:         flagVerbose,
		pageSize:        flagPageSize,

		cacheAll:           flagCacheAll,
		cacheListJSON:      flagCacheListJSON,
		cacheStatusJSON:    flagCacheStatusJSON,
		cacheOutdated:      flagCacheOutdated,
		cacheCorrupt:       flagCacheCorrupt,
		cacheMigrateAll:    flagCacheMigrateAll,
		cacheMigrateDryRun: flagCacheMigrateDryRun,
	}
}

func (s flagSnapshot) restore() {
	flagRepo = s.repo
	flagPast = s.past
	flagSince = s.since
	flagUntil = s.until
	flagFormat = s.format
	flagJSON = s.json
	flagCSV = s.csv
	flagTSV = s.tsv
	flagMarkdown = s.markdown
	flagGroupBy = s.groupBy
	flagAuthor = s.author
	flagReviewer = s.reviewer
	flagLabel = s.label
	flagBase = s.base
	flagState = s.state
	flagPercentiles = s.percentiles
	flagDetailed = s.detailed
	flagNoCache = s.noCache
	flagSearch = s.search
	flagDraft = s.draft
	flagReviewState = s.reviewState
	flagAssignee = s.assignee
	flagReviewRequested = s.reviewRequested
	flagHead = s.head
	flagMilestone = s.milestone
	flagChecks = s.checks
	flagMinLines = s.minLines
	flagMaxLines = s.maxLines
	flagMinFiles = s.minFiles
	flagMaxFiles = s.maxFiles
	flagConflicts = s.conflicts
	flagBots = s.bots
	flagBotUsers = s.botUsers
	flagBotPattern = s.botPattern
	flagVerbose = s.verbose
	flagPageSize = s.pageSize

	flagCacheAll = s.cacheAll
	flagCacheListJSON = s.cacheListJSON
	flagCacheStatusJSON = s.cacheStatusJSON
	flagCacheOutdated = s.cacheOutdated
	flagCacheCorrupt = s.cacheCorrupt
	flagCacheMigrateAll = s.cacheMigrateAll
	flagCacheMigrateDryRun = s.cacheMigrateDryRun
}

// snapshotAndRestoreFlags captures all package-level flag variables and
// registers a t.Cleanup hook to restore them. Tests using this helper MUST NOT
// call t.Parallel() because package-level flag variables are process-global.
func snapshotAndRestoreFlags(t *testing.T) {
	t.Helper()
	snap := captureFlagSnapshot()
	t.Cleanup(snap.restore)
}

// allKnownFlagNames lists every flag registered across root.go and cache.go so
// snapshotCommandPFlags can snapshot and restore pflag state without importing
// github.com/spf13/pflag directly into go.mod.
var allKnownFlagNames = []string{
	// root.go global flags
	"repo", "no-cache", "verbose", "page-size",
	// root.go time flags
	"past", "since", "until",
	// root.go filter flags
	"search", "author", "reviewer", "assignee", "review-requested",
	"state", "draft", "review-state", "label", "base", "head", "milestone",
	"checks", "has-conflicts", "min-lines", "max-lines", "min-files", "max-files",
	"bots", "bot-users", "bot-pattern",
	// root.go output flags
	"format", "json", "csv", "tsv", "markdown", "percentiles", "detailed", "group-by",
	// cache.go flags ("json" already listed above)
	"all", "dry-run", "outdated", "corrupt",
}

// snapshotCommandPFlags captures the Value and Changed state of every known
// flag in Flags() and PersistentFlags() across all provided commands and their
// parent chains, returning a restore function.
func snapshotCommandPFlags(cmds ...*cobra.Command) func() {
	seen := make(map[any]struct{})
	var restores []func()

	for _, c := range cmds {
		for cur := c; cur != nil; cur = cur.Parent() {
			for _, name := range allKnownFlagNames {
				if f := cur.Flags().Lookup(name); f != nil {
					if _, ok := seen[f]; !ok {
						seen[f] = struct{}{}
						val, ch := f.Value.String(), f.Changed
						restores = append(restores, func() {
							_ = f.Value.Set(val)
							f.Changed = ch
						})
					}
				}
				if f := cur.PersistentFlags().Lookup(name); f != nil {
					if _, ok := seen[f]; !ok {
						seen[f] = struct{}{}
						val, ch := f.Value.String(), f.Changed
						restores = append(restores, func() {
							_ = f.Value.Set(val)
							f.Changed = ch
						})
					}
				}
			}
		}
	}

	return func() {
		for _, restore := range restores {
			restore()
		}
	}
}

// newTestCommand creates an isolated Cobra command bound to the global
// persistent flags and metric flags, and registers flag restoration on cleanup.
// Tests using this helper MUST NOT call t.Parallel().
func newTestCommand(t *testing.T) *cobra.Command {
	t.Helper()
	snapshotAndRestoreFlags(t)

	cmd := &cobra.Command{Use: "test"}
	cmd.PersistentFlags().StringVarP(&flagRepo, "repo", "R", "", "Target repository in '[HOST/]OWNER/REPO' format (defaults to current repository)")
	cmd.PersistentFlags().BoolVar(&flagNoCache, "no-cache", false, "Bypass local disk cache (~/.cache/gh-pr-pro/) and force a complete fresh fetch from GitHub API")
	cmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "Print verbose progress, timestamped network latency, and cache activity to stderr")
	cmd.PersistentFlags().IntVar(&flagPageSize, "page-size", 25, "GraphQL page size for fetching pull requests (1-100, default: 25; lower values avoid GitHub 10s query timeouts / HTTP 504 on large repos)")
	AddMetricFlags(cmd)
	return cmd
}

// executeCommand parses args on cmd, executes cmd.RunE (or cmd.Run) while
// capturing os.Stdout, and restores both pflag state and package-level flag
// variables before returning. Tests using this helper MUST NOT call t.Parallel().
func executeCommand(t *testing.T, cmd *cobra.Command, args ...string) (string, error) {
	t.Helper()
	if cmd == nil {
		return "", errors.New("executeCommand: cmd must not be nil")
	}

	snap := captureFlagSnapshot()
	restorePFlags := snapshotCommandPFlags(RootCmd, cmd)
	defer func() {
		restorePFlags()
		snap.restore()
	}()

	if err := cmd.ParseFlags(args); err != nil {
		return "", err
	}

	var runErr error
	out := captureStdout(t, func() {
		switch {
		case cmd.RunE != nil:
			runErr = cmd.RunE(cmd, cmd.Flags().Args())
		case cmd.Run != nil:
			cmd.Run(cmd, cmd.Flags().Args())
		default:
			runErr = fmt.Errorf("command %q has neither RunE nor Run", cmd.Name())
		}
	})
	return out, runErr
}

func TestCaptureStdoutRestoresOnPanic(t *testing.T) {
	origStdout := os.Stdout

	out := captureStdout(t, func() {
		fmt.Print("hello stdout")
	})
	if out != "hello stdout" {
		t.Fatalf("expected %q, got %q", "hello stdout", out)
	}
	if os.Stdout != origStdout {
		t.Fatal("os.Stdout was not restored after normal capture")
	}

	func() {
		defer func() {
			if r := recover(); r == nil {
				t.Fatal("expected panic to propagate")
			}
		}()
		captureStdout(t, func() {
			fmt.Print("before panic")
			panic("boom")
		})
	}()

	if os.Stdout != origStdout {
		t.Fatal("os.Stdout was not restored after panic")
	}
}

func TestSnapshotAndRestoreFlags(t *testing.T) {
	origRepo := flagRepo
	origJSON := flagJSON
	origMinLines := flagMinLines
	origCacheAll := flagCacheAll
	origCacheStatusJSON := flagCacheStatusJSON

	t.Run("mutates and restores on cleanup", func(t *testing.T) {
		snapshotAndRestoreFlags(t)
		flagRepo = "acme/widgets"
		flagJSON = true
		flagMinLines = 42
		flagCacheAll = true
		flagCacheStatusJSON = true
	})

	if flagRepo != origRepo || flagJSON != origJSON || flagMinLines != origMinLines ||
		flagCacheAll != origCacheAll || flagCacheStatusJSON != origCacheStatusJSON {
		t.Fatalf("flags were not restored after subtest cleanup: repo=%q json=%v minLines=%d cacheAll=%v cacheStatusJSON=%v",
			flagRepo, flagJSON, flagMinLines, flagCacheAll, flagCacheStatusJSON)
	}
}

func TestNewTestCommand(t *testing.T) {
	cmd := newTestCommand(t)

	for _, name := range []string{"repo", "no-cache", "verbose", "page-size", "past", "author", "json", "group-by"} {
		if cmd.PersistentFlags().Lookup(name) == nil {
			t.Errorf("expected persistent flag --%s to be registered on test command", name)
		}
	}
}

func TestExecuteCommandIsolatesFlags(t *testing.T) {
	cmd := newTestCommand(t)
	cmd.RunE = func(c *cobra.Command, args []string) error {
		fmt.Printf("author=%s json=%v args=%v", flagAuthor, flagJSON, args)
		return nil
	}

	out1, err := executeCommand(t, cmd, "--author", "alice", "--json", "extra")
	if err != nil {
		t.Fatalf("first executeCommand failed: %v", err)
	}
	if out1 != "author=alice json=true args=[extra]" {
		t.Fatalf("unexpected first output: %q", out1)
	}

	// Sequential call must see restored defaults and unchanged pflag state.
	if cmd.Flags().Changed("author") || cmd.Flags().Changed("json") {
		t.Fatal("pflag Changed state leaked across executeCommand calls")
	}

	out2, err := executeCommand(t, cmd)
	if err != nil {
		t.Fatalf("second executeCommand failed: %v", err)
	}
	if out2 != "author= json=false args=[]" {
		t.Fatalf("unexpected second output (flag leakage): %q", out2)
	}

	// Verify Run (non-RunE) and missing handler error paths.
	runOnlyCmd := &cobra.Command{
		Use: "run-only",
		Run: func(c *cobra.Command, args []string) {
			fmt.Print("ran")
		},
	}
	out3, err := executeCommand(t, runOnlyCmd)
	if err != nil || out3 != "ran" {
		t.Fatalf("expected Run-only command to succeed with %q, got out=%q err=%v", "ran", out3, err)
	}

	noHandlerCmd := &cobra.Command{Use: "empty"}
	if _, err := executeCommand(t, noHandlerCmd); err == nil {
		t.Fatal("expected error for command without Run or RunE")
	}

	if _, err := executeCommand(t, nil); err == nil {
		t.Fatal("expected error for nil command")
	}
}

func TestExecuteCommandRestoresNestedAndErrorPaths(t *testing.T) {
	t.Run("nested subcommand inherited persistent flags", func(t *testing.T) {
		parent := &cobra.Command{Use: "parent"}
		parent.PersistentFlags().StringVarP(&flagRepo, "repo", "R", "", "Target repository")
		child := &cobra.Command{
			Use: "child",
			RunE: func(c *cobra.Command, args []string) error {
				fmt.Printf("repo=%s", flagRepo)
				return nil
			},
		}
		parent.AddCommand(child)

		out, err := executeCommand(t, child, "--repo", "acme/widgets")
		if err != nil {
			t.Fatalf("executeCommand on nested child failed: %v", err)
		}
		if out != "repo=acme/widgets" {
			t.Fatalf("expected %q, got %q", "repo=acme/widgets", out)
		}
		if flagRepo != "" {
			t.Fatalf("flagRepo leaked after nested executeCommand: %q", flagRepo)
		}
		repoFlag := parent.PersistentFlags().Lookup("repo")
		if repoFlag.Changed || repoFlag.Value.String() != "" {
			t.Fatalf("parent persistent flag leaked: changed=%v val=%q", repoFlag.Changed, repoFlag.Value.String())
		}
	})

	t.Run("restores flags when RunE returns an error", func(t *testing.T) {
		cmd := newTestCommand(t)
		wantErr := errors.New("boom")
		cmd.RunE = func(c *cobra.Command, args []string) error {
			return wantErr
		}

		_, err := executeCommand(t, cmd, "--author", "bob", "--json")
		if !errors.Is(err, wantErr) {
			t.Fatalf("expected error %v, got %v", wantErr, err)
		}
		if flagAuthor != "" || flagJSON {
			t.Fatalf("flags leaked after RunE error: author=%q json=%v", flagAuthor, flagJSON)
		}
		if cmd.Flags().Changed("author") || cmd.Flags().Changed("json") {
			t.Fatal("pflag Changed state leaked after RunE error")
		}
	})

	t.Run("restores flags when ParseFlags fails", func(t *testing.T) {
		cmd := newTestCommand(t)
		cmd.RunE = func(c *cobra.Command, args []string) error {
			return nil
		}

		_, err := executeCommand(t, cmd, "--author", "carol", "--unknown-flag")
		if err == nil {
			t.Fatal("expected ParseFlags error for unknown flag")
		}
		if flagAuthor != "" {
			t.Fatalf("flagAuthor leaked after ParseFlags failure: %q", flagAuthor)
		}
		if cmd.Flags().Changed("author") {
			t.Fatal("pflag Changed state leaked after ParseFlags failure")
		}
	})
}
