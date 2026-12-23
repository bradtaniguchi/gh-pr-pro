package testutil

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
)

func TestCacheFilePath(t *testing.T) {
	dir := filepath.Join("tmp", "cache")
	got := CacheFilePath(dir, "owner/repo")
	want := filepath.Join(dir, "owner_repo.json")
	if got != want {
		t.Fatalf("CacheFilePath(%q, %q) = %q, want %q", dir, "owner/repo", got, want)
	}

	nested := CacheFilePath(dir, "org/sub/repo")
	wantNested := filepath.Join(dir, "org_sub_repo.json")
	if nested != wantNested {
		t.Fatalf("CacheFilePath(%q, %q) = %q, want %q", dir, "org/sub/repo", nested, wantNested)
	}
}

func assertFileMode0600(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("os.Stat(%q) failed: %v", path, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file %q permissions = %#o, want 0600", path, perm)
	}
}

func TestSeedLegacyCache(t *testing.T) {
	t.Run("empty prs omits version and serializes empty array", func(t *testing.T) {
		dir := t.TempDir()
		path := SeedLegacyCache(t, dir, "owner/legacy")
		if path != CacheFilePath(dir, "owner/legacy") {
			t.Fatalf("unexpected path: %q", path)
		}
		assertFileMode0600(t, path)

		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
		}

		var obj map[string]any
		if err := json.Unmarshal(raw, &obj); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if _, hasVersion := obj["version"]; hasVersion {
			t.Errorf("expected legacy cache JSON to omit \"version\", got: %s", string(raw))
		}
		if obj["repo"] != "owner/legacy" {
			t.Errorf("repo = %v, want %q", obj["repo"], "owner/legacy")
		}
		if obj["last_fetched"] != DefaultCacheLastFetched.Format(time.RFC3339) {
			t.Errorf("last_fetched = %v, want %q", obj["last_fetched"], DefaultCacheLastFetched.Format(time.RFC3339))
		}
		prsVal, ok := obj["prs"].([]any)
		if !ok || len(prsVal) != 0 {
			t.Errorf("expected non-nil empty prs array, got: %#v", obj["prs"])
		}
	})

	t.Run("with prs preserves pr data", func(t *testing.T) {
		dir := t.TempDir()
		pr := metrics.ProcessedPR{
			Number:    7,
			Title:     "Legacy PR",
			State:     "MERGED",
			CreatedAt: DefaultCacheLastFetched,
		}
		path := SeedLegacyCache(t, dir, "owner/with-prs", pr)

		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
		}

		var env cacheFixtureEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if env.Version != "" {
			t.Errorf("expected empty version, got %q", env.Version)
		}
		if len(env.PRs) != 1 || env.PRs[0].Number != 7 || env.PRs[0].Title != "Legacy PR" {
			t.Errorf("unexpected PRs: %+v", env.PRs)
		}
	})
}

func TestSeedVersionedCache(t *testing.T) {
	dir := t.TempDir()
	prs := []metrics.ProcessedPR{
		{
			Number:    42,
			Title:     "Versioned PR",
			Author:    "alice",
			State:     "OPEN",
			CreatedAt: DefaultCacheLastFetched,
		},
	}
	path := SeedVersionedCache(t, dir, "owner/versioned", "v0.2.0", prs)
	assertFileMode0600(t, path)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if obj["version"] != "v0.2.0" {
		t.Errorf("version = %v, want %q", obj["version"], "v0.2.0")
	}

	var env cacheFixtureEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("json.Unmarshal envelope failed: %v", err)
	}
	if env.Repo != "owner/versioned" || len(env.PRs) != 1 || env.PRs[0].Number != 42 {
		t.Errorf("unexpected envelope: %+v", env)
	}
}

func TestSeedFutureCache(t *testing.T) {
	dir := t.TempDir()
	path := SeedFutureCache(t, dir, "owner/future", "v99.0.0")
	assertFileMode0600(t, path)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if obj["version"] != "v99.0.0" {
		t.Errorf("version = %v, want %q", obj["version"], "v99.0.0")
	}
	prsVal, ok := obj["prs"].([]any)
	if !ok || len(prsVal) != 0 {
		t.Errorf("expected empty prs array, got: %#v", obj["prs"])
	}
}

func TestSeedCorruptCache(t *testing.T) {
	dir := t.TempDir()
	path := SeedCorruptCache(t, dir, "owner/corrupt")
	if path != CacheFilePath(dir, "owner/corrupt") {
		t.Fatalf("unexpected path: %q", path)
	}
	assertFileMode0600(t, path)

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
	}

	var obj map[string]any
	if err := json.Unmarshal(raw, &obj); err == nil {
		t.Fatalf("expected json.Unmarshal to fail on corrupt cache, got: %+v", obj)
	}
}

func TestSeedRawCacheFile(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		filename string
		content  string
	}{
		{filename: ".hidden.json", content: `{"invalid": true}`},
		{filename: ".tmp-owner_repo-12345.json", content: `{"partial": true}`},
	}

	for _, tc := range cases {
		path := SeedRawCacheFile(t, dir, tc.filename, tc.content)
		wantPath := filepath.Join(dir, tc.filename)
		if path != wantPath {
			t.Errorf("SeedRawCacheFile path = %q, want %q", path, wantPath)
		}
		assertFileMode0600(t, path)

		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("os.ReadFile(%q) failed: %v", path, err)
		}
		if string(raw) != tc.content {
			t.Errorf("content = %q, want %q", string(raw), tc.content)
		}
	}
}
