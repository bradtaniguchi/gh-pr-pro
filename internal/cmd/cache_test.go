package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/brad/gh-pr-pro/internal/cache"
	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/testutil"
	"github.com/spf13/cobra"
)

func TestFormatByteSize(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tc := range tests {
		res := formatByteSize(tc.bytes)
		if res != tc.expected {
			t.Errorf("for %d bytes: expected %s, got %s", tc.bytes, tc.expected, res)
		}
	}
}

func TestCacheCommandsFlagScopingInvariant(t *testing.T) {
	// AGENTS.md invariant: Cache commands must NEVER accept metric or filtering flags
	metricFlags := []string{"past", "since", "until", "group-by", "author", "reviewer", "label", "base", "percentiles", "detailed"}

	var checkCmd func(c *cobra.Command)
	checkCmd = func(c *cobra.Command) {
		for _, f := range metricFlags {
			if c.Flags().Lookup(f) != nil {
				t.Errorf("command '%s' must not have metric flag '--%s'", c.CommandPath(), f)
			}
		}
		for _, sub := range c.Commands() {
			checkCmd(sub)
		}
	}

	checkCmd(cacheCmd)
}

func TestCacheCommands(t *testing.T) {
	tempHome, cm := setupIsolatedTestHome(t)

	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(testutil.WithNumber(1), testutil.WithTitle("PR 1"), testutil.WithState("MERGED")),
	}
	if err := cm.Save("testowner/testrepo", prs); err != nil {
		t.Fatalf("failed to save test repo: %v", err)
	}

	entries, err := cm.ListEntries()
	if err != nil {
		t.Fatalf("failed to list entries: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Repo != "testowner/testrepo" {
		t.Errorf("expected repo testowner/testrepo, got %s", entries[0].Repo)
	}
	if entries[0].Version != cache.CurrentVersion {
		t.Errorf("expected version %s, got %s", cache.CurrentVersion, entries[0].Version)
	}

	// Test cache path
	out, err := executeCommand(t, cachePathCmd)
	if err != nil {
		t.Fatalf("cachePathCmd failed: %v", err)
	}
	trimmedOut := strings.TrimSpace(out)
	if trimmedOut != cm.GetBaseDir() {
		t.Errorf("expected cache path %q, got %q", cm.GetBaseDir(), trimmedOut)
	}
	if !strings.Contains(trimmedOut, tempHome) {
		t.Errorf("expected cache path %q to contain isolated home %q", trimmedOut, tempHome)
	}

	// Test cache clean
	deleted, err := cm.Delete("testowner/testrepo")
	if err != nil || !deleted {
		t.Errorf("failed to delete testowner/testrepo: %v", err)
	}
}

func TestCacheStatusAndMigrateExecution(t *testing.T) {
	tempDir := t.TempDir()
	cm := cache.NewCacheManagerWithDir(tempDir)

	// Create legacy v0 file
	testutil.SeedLegacyCache(t, tempDir, "old/repo", testutil.NewMockPR(
		testutil.WithNumber(10),
		testutil.WithTitle("Old"),
		testutil.WithState("OPEN"),
	))

	// Create corrupt file
	testutil.SeedCorruptCache(t, tempDir, "corrupt/repo")

	entries, err := cm.ListEntries()
	if err != nil {
		t.Fatalf("failed to list: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	// Pre-v0.3.0 legacy caches cannot be migrated offline (bot reviews were discarded on ingest),
	// so MigrateAll skips them and leaves them as outdated (requiring API refresh).
	migratedCount, err := cm.MigrateAll(true)
	if err != nil {
		t.Fatalf("dry-run MigrateAll failed: %v", err)
	}
	if migratedCount != 0 {
		t.Errorf("expected 0 migratable entries in dry run for pre-v0.3.0 cache, got %d", migratedCount)
	}

	migratedCount, err = cm.MigrateAll(false)
	if err != nil {
		t.Fatalf("actual MigrateAll failed: %v", err)
	}
	if migratedCount != 0 {
		t.Errorf("expected 0 migrated entries for pre-v0.3.0 cache, got %d", migratedCount)
	}

	// Verify legacy file remains outdated and non-migratable (cleared via cache clean --outdated or auto-refresh)
	entries, _ = cm.ListEntries()
	var oldRepoEntry *cache.CacheEntryInfo
	for _, e := range entries {
		if e.Repo == "old/repo" {
			oldRepoEntry = &e
			break
		}
	}
	if oldRepoEntry == nil || oldRepoEntry.Version != cache.LegacyVersion || oldRepoEntry.Status != cache.StatusOutdated || oldRepoEntry.IsMigratable {
		t.Errorf("expected old/repo to remain outdated non-migratable %s, got %+v", cache.LegacyVersion, oldRepoEntry)
	}

	// Test ClearCorrupt
	clearedCorrupt, err := cm.ClearCorrupt()
	if err != nil {
		t.Fatalf("failed ClearCorrupt: %v", err)
	}
	if clearedCorrupt != 1 {
		t.Errorf("expected 1 corrupt file cleared, got %d", clearedCorrupt)
	}
}

func TestCacheStatusCommandColumns(t *testing.T) {
	_, cm := setupIsolatedTestHome(t)

	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(testutil.WithNumber(1), testutil.WithTitle("PR 1"), testutil.WithState("MERGED")),
	}
	if err := cm.Save("owner/repo", prs); err != nil {
		t.Fatalf("failed to save cache: %v", err)
	}

	// Capture table output
	output, runErr := executeCommand(t, cacheStatusCmd)
	if runErr != nil {
		t.Fatalf("cacheStatusCmd failed: %v", runErr)
	}

	// Verify issue #21 requirements:
	// Columns: REPOSITORY, VERSION, PRS, DISK SIZE, LAST SYNCED
	// ACTION column removed; STATUS column removed from table header
	lines := strings.Split(output, "\n")
	if len(lines) == 0 {
		t.Fatalf("expected non-empty output")
	}

	headerLine := lines[0]
	expectedHeaders := []string{"REPOSITORY", "VERSION", "PRS", "DISK SIZE", "LAST SYNCED"}
	for _, h := range expectedHeaders {
		if !strings.Contains(headerLine, h) {
			t.Errorf("expected header line to contain %q, got: %s", h, headerLine)
		}
	}

	if strings.Contains(headerLine, "ACTION") {
		t.Errorf("header line should not contain ACTION column, got: %s", headerLine)
	}
	if strings.Contains(headerLine, "STATUS") {
		t.Errorf("header line should not contain STATUS column, got: %s", headerLine)
	}

	// Test JSON mode
	jsonOutput, runJSONErr := executeCommand(t, cacheStatusCmd, "--json")
	if runJSONErr != nil {
		t.Fatalf("cacheStatusCmd --json failed: %v", runJSONErr)
	}
	var statusData map[string]interface{}
	if err := json.Unmarshal([]byte(jsonOutput), &statusData); err != nil {
		t.Fatalf("failed to parse json output: %v\nOutput: %s", err, jsonOutput)
	}

	items, ok := statusData["items"].([]interface{})
	if !ok || len(items) == 0 {
		t.Fatalf("expected non-empty items array in json, got: %+v", statusData)
	}

	firstItem := items[0].(map[string]interface{})
	if _, ok := firstItem["last_fetched"]; !ok {
		t.Errorf("expected item to contain 'last_fetched', got: %+v", firstItem)
	}
	if _, ok := firstItem["action"]; ok {
		t.Errorf("item should not contain 'action', got: %+v", firstItem)
	}
	if _, ok := firstItem["status"]; ok {
		t.Errorf("item should not contain 'status', got: %+v", firstItem)
	}
}
