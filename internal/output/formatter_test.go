package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/testutil"
)

func TestRenderOutput(t *testing.T) {
	out := metrics.MetricOutput{
		Domain: "quality",
		Metric: "ci",
		TimeWindow: metrics.TimeWindowInfo{
			Since: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			Until: time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC),
		},
		Summary: metrics.GroupSummary{
			GroupKey: "Total",
			Count:    10,
			P50:      20.0,
			Mean:     25.0,
			Unit:     "percent",
			ExtraMetrics: map[string]interface{}{
				"top_failing": map[string]int{
					"unit-tests": 3,
				},
			},
		},
		Groups: []metrics.GroupSummary{
			{
				GroupKey: "2025-01",
				Count:    10,
				P50:      20.0,
				P75:      30.0,
				P90:      40.0,
				Mean:     25.0,
				Unit:     "percent",
			},
		},
	}

	tests := []struct {
		name           string
		format         string
		expectInOutput []string
		expectErr      bool
	}{
		{
			name:   "JSON format output",
			format: "json",
			expectInOutput: []string{
				`"domain": "quality"`,
				`"metric": "ci"`,
				`"p50": 20`,
			},
			expectErr: false,
		},
		{
			name:   "CSV format output with header and group rows",
			format: "csv",
			expectInOutput: []string{
				"group_key,count,p50",
				"2025-01,10,20.00",
			},
			expectErr: false,
		},
		{
			name:   "TSV format output with tab separators",
			format: "tsv",
			expectInOutput: []string{
				"group_key\tcount\tp50",
				"2025-01\t10\t20.00",
			},
			expectErr: false,
		},
		{
			name:   "Markdown table format",
			format: "markdown",
			expectInOutput: []string{
				"### PR Analytics: `quality ci`",
				"| **2025-01** |",
			},
			expectErr: false,
		},
		{
			name:   "Markdown shortcut md",
			format: "md",
			expectInOutput: []string{
				"### PR Analytics: `quality ci`",
			},
			expectErr: false,
		},
		{
			name:   "Human-readable text table format with extra failure metrics",
			format: "text",
			expectInOutput: []string{
				"QUALITY CI Analytics",
				"unit-tests: 3 failures",
			},
			expectErr: false,
		},
		{
			name:   "Default table format",
			format: "table",
			expectInOutput: []string{
				"QUALITY CI Analytics",
			},
			expectErr: false,
		},
		{
			name:      "Unsupported format returns descriptive error",
			format:    "xml",
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := RenderOutput(&buf, out, tc.format)
			if tc.expectErr {
				if err == nil {
					t.Errorf("expected error for format %s, got nil", tc.format)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error rendering format %s: %v", tc.format, err)
			}

			res := buf.String()
			for _, expectedStr := range tc.expectInOutput {
				if !strings.Contains(res, expectedStr) {
					t.Errorf("expected output to contain %q, but got:\n%s", expectedStr, res)
				}
			}
		})
	}
}

func TestRenderRawExport(t *testing.T) {
	prs := []metrics.ProcessedPR{
		testutil.NewMockPR(
			testutil.WithNumber(42),
			testutil.WithTitle("fix: typo"),
			testutil.WithCreatedAt(time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)),
			testutil.WithTTM(2*time.Hour),
			testutil.WithTTFR(30*time.Minute),
			testutil.WithSize(10, 2, 1, "S (10-99)"),
			testutil.WithCommits(1),
			testutil.WithReviews(1, 0),
			testutil.WithBotReviews(1, 2*time.Minute),
			testutil.WithLabels("bug", "core"),
		),
	}

	tests := []struct {
		name           string
		format         string
		expectInOutput []string
	}{
		{
			name:   "CSV raw export stream",
			format: "csv",
			expectInOutput: []string{
				"number,title,author,state",
				"bot_reviews_count,time_to_first_bot_review_seconds",
				"42,fix: typo,alice,MERGED",
				"bug;core,1,120.00",
			},
		},
		{
			name:   "JSON raw export stream",
			format: "json",
			expectInOutput: []string{
				`"number": 42`,
				`"title": "fix: typo"`,
				`"author": "alice"`,
				`"bot_reviews_count": 1`,
				`"time_to_first_bot_review_seconds": 120`,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := RenderRawExport(&buf, prs, tc.format); err != nil {
				t.Fatalf("unexpected error rendering %s export: %v", tc.format, err)
			}
			outStr := buf.String()
			for _, expectedStr := range tc.expectInOutput {
				if !strings.Contains(outStr, expectedStr) {
					t.Errorf("expected %s export to contain %q, but got:\n%s", tc.format, expectedStr, outStr)
				}
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{name: "string shorter than maxLen", input: "short", maxLen: 10, expected: "short"},
		{name: "string equal to maxLen", input: "exact", maxLen: 5, expected: "exact"},
		{name: "string longer than maxLen", input: "superlongstring", maxLen: 6, expected: "super…"},
		{name: "utf8 emoji string truncated on rune boundary", input: "🚀🔥✨ feat: ship", maxLen: 5, expected: "🚀🔥✨ …"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := truncate(tc.input, tc.maxLen)
			if got != tc.expected {
				t.Errorf("truncate(%q, %d) = %q, expected %q", tc.input, tc.maxLen, got, tc.expected)
			}
		})
	}
}

func TestRenderOutputCSVDurationHours(t *testing.T) {
	out := metrics.MetricOutput{
		Domain: "time",
		Metric: "merge",
		Summary: metrics.GroupSummary{
			GroupKey: "Total",
			Count:    5,
			P50:      3600,
			P75:      7200,
			P90:      14400,
			P95:      18000,
			P99:      21600,
			Mean:     5400,
			Min:      600,
			Max:      25000,
			Unit:     "seconds",
		},
	}

	for _, tc := range []struct {
		format string
		sep    string
	}{
		{format: "csv", sep: ","},
		{format: "tsv", sep: "\t"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			var buf bytes.Buffer
			if err := RenderOutput(&buf, out, tc.format); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			expectedRow := strings.Join([]string{
				"Total", "5", "1.00", "2.00", "4.00", "5.00", "6.00", "1.50", "0.17", "6.94", "hours",
			}, tc.sep)
			if !strings.Contains(buf.String(), expectedRow) {
				t.Errorf("expected %s output to contain row %q, got:\n%s", tc.format, expectedRow, buf.String())
			}
		})
	}
}

func TestRenderOutputWithOptionsPercentilesAndDetailed(t *testing.T) {
	out := metrics.MetricOutput{
		Domain: "time",
		Metric: "merge",
		Summary: metrics.GroupSummary{
			GroupKey: "Total",
			Count:    2,
			P50:      3600,
			P75:      7200,
			P90:      14400,
			P95:      18000,
			P99:      21600,
			Mean:     5400,
			Unit:     "seconds",
		},
		Groups: []metrics.GroupSummary{
			{
				GroupKey: "2025-01",
				Count:    2,
				P50:      3600,
				P75:      7200,
				P90:      14400,
				P95:      18000,
				P99:      21600,
				Mean:     5400,
				Unit:     "seconds",
			},
		},
		DetailedPRs: []metrics.ProcessedPR{
			testutil.NewMockPR(
				testutil.WithNumber(7),
				testutil.WithTitle("🚀 fix | pipe\nnewline title"),
				testutil.WithAuthor("alice"),
				testutil.WithState("MERGED"),
				testutil.WithCreatedAt(time.Date(2025, 1, 10, 0, 0, 0, 0, time.UTC)),
			),
		},
	}

	t.Run("text with percentiles and detailed PRs", func(t *testing.T) {
		var buf bytes.Buffer
		if err := RenderOutputWithOptions(&buf, out, "text", RenderOptions{Percentiles: true}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		res := buf.String()
		for _, want := range []string{"p95", "p99", "p95: 5.0h", "p99: 6.0h", "Matching PRs (1):", "#7", "@alice", "🚀 fix | pipe newline title"} {
			if !strings.Contains(res, want) {
				t.Errorf("expected text output to contain %q, got:\n%s", want, res)
			}
		}
	})

	t.Run("text without percentiles omits p95 and p99", func(t *testing.T) {
		var buf bytes.Buffer
		if err := RenderOutputWithOptions(&buf, out, "text", RenderOptions{Percentiles: false}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		res := buf.String()
		if strings.Contains(res, "p95") || strings.Contains(res, "p99") {
			t.Errorf("expected default text output to omit p95/p99, got:\n%s", res)
		}
	})

	t.Run("markdown with percentiles and escaped detailed PR table", func(t *testing.T) {
		var buf bytes.Buffer
		if err := RenderOutputWithOptions(&buf, out, "markdown", RenderOptions{Percentiles: true}); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		res := buf.String()
		for _, want := range []string{
			"| Group | Count | p50 | p75 | p90 | p95 | p99 | Mean |",
			"| **2025-01** | 2 | 1.0h | 2.0h | 4.0h | 5.0h | 6.0h | 1.5h |",
			"#### Matching PRs (1)",
			`| #7 | MERGED | @alice | 2025-01-10 | 🚀 fix \| pipe newline title |`,
		} {
			if !strings.Contains(res, want) {
				t.Errorf("expected markdown output to contain %q, got:\n%s", want, res)
			}
		}
	})

	t.Run("json omits prs when DetailedPRs is nil and includes prs when populated", func(t *testing.T) {
		var bufDetailed bytes.Buffer
		if err := RenderOutput(&bufDetailed, out, "json"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(bufDetailed.String(), `"prs": [`) {
			t.Errorf("expected detailed JSON to include prs array, got:\n%s", bufDetailed.String())
		}

		compact := out
		compact.DetailedPRs = nil
		var bufCompact bytes.Buffer
		if err := RenderOutput(&bufCompact, compact, "json"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if strings.Contains(bufCompact.String(), `"prs"`) {
			t.Errorf("expected compact JSON to omit prs key, got:\n%s", bufCompact.String())
		}
	})
}
