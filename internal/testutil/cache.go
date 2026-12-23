package testutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
)

// DefaultCacheLastFetched is the deterministic timestamp used when seeding cache fixtures.
var DefaultCacheLastFetched = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)

type cacheFixtureEnvelope struct {
	Version     string                `json:"version,omitempty"`
	Repo        string                `json:"repo"`
	LastFetched time.Time             `json:"last_fetched"`
	PRs         []metrics.ProcessedPR `json:"prs"`
}

// CacheFilePath returns the sanitized JSON filepath for a given repository identifier inside dir.
func CacheFilePath(dir, repo string) string {
	sanitized := strings.ReplaceAll(repo, "/", "_")
	return filepath.Join(dir, sanitized+".json")
}

// SeedLegacyCache writes an unversioned legacy cache fixture file for repo in dir and returns its path.
func SeedLegacyCache(t *testing.T, dir, repo string, prs ...metrics.ProcessedPR) string {
	t.Helper()
	return writeCacheEnvelope(t, dir, repo, "", prs)
}

// SeedVersionedCache writes a versioned cache fixture file for repo in dir and returns its path.
func SeedVersionedCache(t *testing.T, dir, repo, ver string, prs []metrics.ProcessedPR) string {
	t.Helper()
	return writeCacheEnvelope(t, dir, repo, ver, prs)
}

// SeedFutureCache writes a cache fixture file with a future version and empty PR slice, returning its path.
func SeedFutureCache(t *testing.T, dir, repo, ver string) string {
	t.Helper()
	return SeedVersionedCache(t, dir, repo, ver, nil)
}

// SeedCorruptCache writes invalid JSON to the cache file path for repo in dir and returns its path.
func SeedCorruptCache(t *testing.T, dir, repo string) string {
	t.Helper()
	path := CacheFilePath(dir, repo)
	return writeRawCacheBytes(t, path, []byte("{not valid json}"))
}

// SeedRawCacheFile writes arbitrary raw content to filename inside dir with 0o600 permissions and returns its path.
func SeedRawCacheFile(t *testing.T, dir, filename, content string) string {
	t.Helper()
	path := filepath.Join(dir, filename)
	return writeRawCacheBytes(t, path, []byte(content))
}

func writeCacheEnvelope(t *testing.T, dir, repo, ver string, prs []metrics.ProcessedPR) string {
	t.Helper()
	if prs == nil {
		prs = []metrics.ProcessedPR{}
	}
	env := cacheFixtureEnvelope{
		Version:     ver,
		Repo:        repo,
		LastFetched: DefaultCacheLastFetched,
		PRs:         prs,
	}
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		t.Fatalf("failed to marshal cache fixture for %s: %v", repo, err)
	}
	return writeRawCacheBytes(t, CacheFilePath(dir, repo), data)
}

func writeRawCacheBytes(t *testing.T, path string, data []byte) string {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("failed to write cache fixture %s: %v", path, err)
	}
	return path
}
