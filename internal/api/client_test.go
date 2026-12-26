package api

import (
	"fmt"
	"testing"
	"time"
)

func TestResolveRepo(t *testing.T) {
	tests := []struct {
		name          string
		repoFlag      string
		expectedHost  string
		expectedOwner string
		expectedName  string
		expectErr     bool
	}{
		{
			name:          "standard owner/repo",
			repoFlag:      "cli/cli",
			expectedOwner: "cli",
			expectedName:  "cli",
			expectErr:     false,
		},
		{
			name:          "host qualified repository",
			repoFlag:      "github.com/golang/go",
			expectedHost:  "github.com",
			expectedOwner: "golang",
			expectedName:  "go",
			expectErr:     false,
		},
		{
			name:          "enterprise host qualified repository",
			repoFlag:      "github.mycompany.com/team/repo",
			expectedHost:  "github.mycompany.com",
			expectedOwner: "team",
			expectedName:  "repo",
			expectErr:     false,
		},
		{
			name:      "invalid repository format without slash",
			repoFlag:  "invalidformatwithoutslash",
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := ResolveRepo(tc.repoFlag)
			if tc.expectErr {
				if err == nil {
					t.Errorf("expected error for repo %q, got nil", tc.repoFlag)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error for repo %q: %v", tc.repoFlag, err)
			}

			if r.Owner != tc.expectedOwner || r.Name != tc.expectedName {
				t.Errorf("expected %s/%s, got %s/%s", tc.expectedOwner, tc.expectedName, r.Owner, r.Name)
			}

			if tc.expectedHost != "" && r.Host != tc.expectedHost {
				t.Errorf("expected host %s, got %s", tc.expectedHost, r.Host)
			}
		})
	}
}

type mockGQLClient struct {
	doFunc func(query string, variables map[string]interface{}, response interface{}) error
}

func (m *mockGQLClient) Do(query string, variables map[string]interface{}, response interface{}) error {
	if m.doFunc != nil {
		return m.doFunc(query, variables, response)
	}
	return nil
}

func TestSetProgressFunc(t *testing.T) {
	now := time.Date(2026, 9, 17, 12, 0, 0, 0, time.UTC)

	type progressCall struct {
		page    int
		prCount int
	}

	tests := []struct {
		name          string
		pages         [][]GraphQLPRNode
		maxPRs        int
		since         time.Time
		lastUpdated   time.Time
		withCallback  bool
		expectedCalls []progressCall
		expectedPRs   int
	}{
		{
			name: "single page fetch",
			pages: [][]GraphQLPRNode{
				{
					{Number: 1, Title: "PR 1", CreatedAt: now, UpdatedAt: now},
					{Number: 2, Title: "PR 2", CreatedAt: now.Add(-1 * time.Hour), UpdatedAt: now.Add(-1 * time.Hour)},
				},
			},
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 2},
			},
			expectedPRs: 2,
		},
		{
			name: "multi-page pagination across 3 pages",
			pages: [][]GraphQLPRNode{
				{
					{Number: 5, Title: "PR 5", CreatedAt: now, UpdatedAt: now},
					{Number: 4, Title: "PR 4", CreatedAt: now.Add(-1 * time.Hour), UpdatedAt: now.Add(-1 * time.Hour)},
				},
				{
					{Number: 3, Title: "PR 3", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
					{Number: 2, Title: "PR 2", CreatedAt: now.Add(-3 * time.Hour), UpdatedAt: now.Add(-3 * time.Hour)},
				},
				{
					{Number: 1, Title: "PR 1", CreatedAt: now.Add(-4 * time.Hour), UpdatedAt: now.Add(-4 * time.Hour)},
				},
			},
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 2},
				{page: 2, prCount: 2},
				{page: 2, prCount: 4},
				{page: 3, prCount: 4},
				{page: 3, prCount: 5},
			},
			expectedPRs: 5,
		},
		{
			name: "pagination stopped early by maxPRs threshold",
			pages: [][]GraphQLPRNode{
				{
					{Number: 4, Title: "PR 4", CreatedAt: now, UpdatedAt: now},
					{Number: 3, Title: "PR 3", CreatedAt: now.Add(-1 * time.Hour), UpdatedAt: now.Add(-1 * time.Hour)},
				},
				{
					{Number: 2, Title: "PR 2", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
					{Number: 1, Title: "PR 1", CreatedAt: now.Add(-3 * time.Hour), UpdatedAt: now.Add(-3 * time.Hour)},
				},
			},
			maxPRs:       3,
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 2},
				{page: 2, prCount: 2},
				{page: 2, prCount: 3},
			},
			expectedPRs: 3,
		},
		{
			name: "delta sync stop condition when PR older than lastUpdated cache",
			pages: [][]GraphQLPRNode{
				{
					{Number: 2, Title: "PR 2", CreatedAt: now, UpdatedAt: now},
					{Number: 1, Title: "PR 1", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
				},
				{
					{Number: 0, Title: "PR 0", CreatedAt: now.Add(-4 * time.Hour), UpdatedAt: now.Add(-4 * time.Hour)},
				},
			},
			lastUpdated:  now.Add(-1 * time.Hour),
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 2},
			},
			expectedPRs: 2,
		},
		{
			name: "since filter stop condition when PR older than since",
			pages: [][]GraphQLPRNode{
				{
					{Number: 2, Title: "PR 2", CreatedAt: now, UpdatedAt: now},
					{Number: 1, Title: "PR 1", CreatedAt: now.Add(-2 * time.Hour), UpdatedAt: now.Add(-2 * time.Hour)},
				},
				{
					{Number: 0, Title: "PR 0", CreatedAt: now.Add(-4 * time.Hour), UpdatedAt: now.Add(-4 * time.Hour)},
				},
			},
			since:        now.Add(-1 * time.Hour),
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 2},
			},
			expectedPRs: 2,
		},
		{
			name:         "empty repository with 0 PRs",
			pages:        [][]GraphQLPRNode{{}},
			withCallback: true,
			expectedCalls: []progressCall{
				{page: 1, prCount: 0},
				{page: 1, prCount: 0},
			},
			expectedPRs: 0,
		},
		{
			name: "nil progress callback executes safely without panicking",
			pages: [][]GraphQLPRNode{
				{
					{Number: 1, Title: "PR 1", CreatedAt: now, UpdatedAt: now},
				},
			},
			withCallback:  false,
			expectedCalls: nil,
			expectedPRs:   1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pageIdx := 0
			mockClient := &mockGQLClient{
				doFunc: func(query string, variables map[string]interface{}, response interface{}) error {
					res, ok := response.(*GraphQLRepoPRResponse)
					if !ok {
						return fmt.Errorf("unexpected response type")
					}
					if pageIdx >= len(tc.pages) {
						res.Repository.PullRequests.Nodes = nil
						res.Repository.PullRequests.PageInfo.HasNextPage = false
						return nil
					}
					nodes := tc.pages[pageIdx]
					hasNext := pageIdx+1 < len(tc.pages)
					res.Repository.PullRequests.Nodes = nodes
					res.Repository.PullRequests.PageInfo.HasNextPage = hasNext
					if hasNext {
						res.Repository.PullRequests.PageInfo.EndCursor = fmt.Sprintf("cursor-%d", pageIdx+1)
					}
					pageIdx++
					return nil
				},
			}

			client := &Client{
				gqlClient: mockClient,
				PageSize:  100,
			}

			var recordedCalls []progressCall
			if tc.withCallback {
				client.SetProgressFunc(func(page int, prCount int) {
					recordedCalls = append(recordedCalls, progressCall{page: page, prCount: prCount})
				})
			}

			prs, err := client.FetchPRsDelta("testowner", "testrepo", tc.since, tc.lastUpdated, tc.maxPRs)
			if err != nil {
				t.Fatalf("unexpected FetchPRsDelta error: %v", err)
			}

			if len(prs) != tc.expectedPRs {
				t.Errorf("expected %d PRs, got %d", tc.expectedPRs, len(prs))
			}

			if tc.withCallback {
				if len(recordedCalls) != len(tc.expectedCalls) {
					t.Fatalf("expected %d progress calls, got %d: %+v", len(tc.expectedCalls), len(recordedCalls), recordedCalls)
				}
				for i, call := range recordedCalls {
					expected := tc.expectedCalls[i]
					if call.page != expected.page || call.prCount != expected.prCount {
						t.Errorf("call %d: expected {page: %d, prCount: %d}, got {page: %d, prCount: %d}",
							i, expected.page, expected.prCount, call.page, call.prCount)
					}
				}
			} else {
				if len(recordedCalls) != 0 {
					t.Errorf("expected no progress calls, got %d", len(recordedCalls))
				}
			}
		})
	}
}

func TestSetPageSize(t *testing.T) {
	tests := []struct {
		name         string
		inputSize    int
		expectedSize int
	}{
		{
			name:         "valid page size",
			inputSize:    50,
			expectedSize: 50,
		},
		{
			name:         "zero page size resets to 25",
			inputSize:    0,
			expectedSize: 25,
		},
		{
			name:         "negative page size resets to 25",
			inputSize:    -5,
			expectedSize: 25,
		},
		{
			name:         "page size exceeding 100 clamped to 100",
			inputSize:    150,
			expectedSize: 100,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := &Client{}
			c.SetPageSize(tc.inputSize)
			if c.PageSize != tc.expectedSize {
				t.Errorf("expected PageSize %d, got %d", tc.expectedSize, c.PageSize)
			}
		})
	}
}

func TestSetVerbose(t *testing.T) {
	c := &Client{}
	if c.Verbose != false {
		t.Errorf("expected default Verbose to be false")
	}
	c.SetVerbose(true)
	if c.Verbose != true {
		t.Errorf("expected Verbose to be true")
	}
}

func TestFetchPRsWithOptions_CacheHorizonBackfill(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	lastSync := now.Add(-1 * time.Hour)
	cache30d := now.AddDate(0, 0, -30)
	query1y := now.AddDate(-1, 0, 0)
	query7d := now.AddDate(0, 0, -7)

	// 3 pages spanning from today back to 14 months ago
	pages := [][]GraphQLPRNode{
		{
			{Number: 10, CreatedAt: now.Add(-30 * time.Minute), UpdatedAt: now.Add(-30 * time.Minute)},
			{Number: 9, CreatedAt: now.AddDate(0, 0, -10), UpdatedAt: now.AddDate(0, 0, -10)},
		},
		{
			{Number: 8, CreatedAt: now.AddDate(0, -3, 0), UpdatedAt: now.AddDate(0, -3, 0)},
			{Number: 7, CreatedAt: now.AddDate(0, -9, 0), UpdatedAt: now.AddDate(0, -9, 0)},
		},
		{
			{Number: 6, CreatedAt: now.AddDate(-1, -2, 0), UpdatedAt: now.AddDate(-1, -2, 0)},
		},
	}

	makeClient := func(pages [][]GraphQLPRNode) *Client {
		pageIdx := 0
		return &Client{
			PageSize: 100,
			gqlClient: &mockGQLClient{
				doFunc: func(query string, variables map[string]interface{}, response interface{}) error {
					res := response.(*GraphQLRepoPRResponse)
					if pageIdx >= len(pages) {
						res.Repository.PullRequests.PageInfo.HasNextPage = false
						return nil
					}
					res.Repository.PullRequests.Nodes = pages[pageIdx]
					hasNext := pageIdx+1 < len(pages)
					res.Repository.PullRequests.PageInfo.HasNextPage = hasNext
					if hasNext {
						res.Repository.PullRequests.PageInfo.EndCursor = fmt.Sprintf("cursor-%d", pageIdx+1)
					}
					pageIdx++
					return nil
				},
			},
		}
	}

	t.Run("query within cache depth stops early at lastUpdated", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         query7d,
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Backfilled {
			t.Errorf("expected Backfilled=false when query is within cache depth")
		}
		if len(res.Nodes) != 2 {
			t.Errorf("expected delta stop after page 1 (2 PRs), got %d", len(res.Nodes))
		}
		if res.ReachedEndOfRepo {
			t.Errorf("expected ReachedEndOfRepo=false on delta stop")
		}
	})

	t.Run("query deeper than cache depth bypasses lastUpdated and backfills to since", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         query1y,
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.Backfilled {
			t.Errorf("expected Backfilled=true when query exceeds cache depth")
		}
		if !res.ReachedSince {
			t.Errorf("expected ReachedSince=true when backfill reaches since boundary")
		}
		if len(res.Nodes) != 5 {
			t.Errorf("expected all 5 PRs backfilled across 3 pages until since boundary, got %d", len(res.Nodes))
		}
	})

	t.Run("all-time query with partial cache backfills to end of repo", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:            time.Time{},
			LastUpdated:      lastSync,
			CacheEarliest:    cache30d,
			CacheFullHistory: false,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.Backfilled {
			t.Errorf("expected Backfilled=true for all-time query with partial cache")
		}
		if !res.ReachedEndOfRepo {
			t.Errorf("expected ReachedEndOfRepo=true when reaching final page")
		}
		if len(res.Nodes) != 5 {
			t.Errorf("expected all 5 PRs fetched, got %d", len(res.Nodes))
		}
	})

	t.Run("all-time query with full-history cache uses delta cutoff", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:            time.Time{},
			LastUpdated:      lastSync,
			CacheEarliest:    cache30d,
			CacheFullHistory: true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Backfilled {
			t.Errorf("expected Backfilled=false when CacheFullHistory=true")
		}
		if len(res.Nodes) != 2 {
			t.Errorf("expected delta stop after 2 PRs, got %d", len(res.Nodes))
		}
	})

	t.Run("backfill capped by MaxPRs does not claim ReachedEndOfRepo or ReachedSince", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         query1y,
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
			MaxPRs:        3,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !res.Backfilled {
			t.Errorf("expected Backfilled=true")
		}
		if res.ReachedEndOfRepo || res.ReachedSince {
			t.Errorf("expected ReachedEndOfRepo=false and ReachedSince=false when capped by MaxPRs, got %+v", res)
		}
		if !res.ReachedMaxPRs {
			t.Errorf("expected ReachedMaxPRs=true when capped with remaining PRs")
		}
		if len(res.Nodes) != 3 {
			t.Errorf("expected 3 PRs due to MaxPRs=3, got %d", len(res.Nodes))
		}
	})

	t.Run("exact MaxPRs match on final page does not set ReachedMaxPRs", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         time.Time{},
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
			MaxPRs:        5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ReachedMaxPRs {
			t.Errorf("expected ReachedMaxPRs=false when exact MaxPRs matches final PR of repo")
		}
		if !res.ReachedEndOfRepo {
			t.Errorf("expected ReachedEndOfRepo=true when all repo PRs were fetched")
		}
		if len(res.Nodes) != 5 {
			t.Errorf("expected 5 PRs, got %d", len(res.Nodes))
		}
	})

	t.Run("exact MaxPRs match on Since boundary sets ReachedSince instead of ReachedMaxPRs", func(t *testing.T) {
		c := makeClient(pages)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         query1y,
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
			MaxPRs:        5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ReachedMaxPRs {
			t.Errorf("expected ReachedMaxPRs=false when Since boundary is reached on the MaxPRs-th PR")
		}
		if !res.ReachedSince {
			t.Errorf("expected ReachedSince=true")
		}
	})

	t.Run("exact MaxPRs in-window PRs followed by out-of-window next PR on same page sets ReachedSince", func(t *testing.T) {
		singlePage := [][]GraphQLPRNode{
			{
				{Number: 1, CreatedAt: now.AddDate(0, 0, -40), UpdatedAt: now.AddDate(0, 0, -40)},
				{Number: 2, CreatedAt: now.AddDate(-1, -2, 0), UpdatedAt: now.AddDate(-1, -2, 0)},
			},
		}
		c := makeClient(singlePage)
		res, err := c.FetchPRsWithOptions("o", "r", FetchOptions{
			Since:         query1y,
			LastUpdated:   lastSync,
			CacheEarliest: cache30d,
			MaxPRs:        1,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.ReachedMaxPRs {
			t.Errorf("expected ReachedMaxPRs=false when next PR on page crosses Since")
		}
		if !res.ReachedSince {
			t.Errorf("expected ReachedSince=true")
		}
		if len(res.Nodes) != 1 {
			t.Errorf("expected 1 PR, got %d", len(res.Nodes))
		}
	})
}
