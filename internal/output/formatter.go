// Package output handles rendering and formatting of calculated metrics
// across multiple output targets (ANSI text tables, JSON, CSV, TSV, and Markdown).
package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/brad/gh-pr-pro/internal/metrics"
)

// RenderOptions configures optional rendering behaviors for tabular output formats.
type RenderOptions struct {
	// Percentiles includes p95 and p99 columns/values in text and Markdown outputs.
	Percentiles bool
}

// RenderOutput formats and writes the provided MetricOutput to the given io.Writer using default RenderOptions.
// Supported format strings:
//   - "text", "table", "" : Formatted terminal-friendly tabular output with ANSI borders and summaries
//   - "json"              : Pretty-printed JSON object with 2-space indent
//   - "csv"               : Comma-separated values with column headers
//   - "tsv"               : Tab-separated values with column headers
//   - "markdown", "md"    : GitHub Flavored Markdown table
//
// Returns an error if an unsupported format is specified or if writing fails.
func RenderOutput(w io.Writer, out metrics.MetricOutput, format string) error {
	return RenderOutputWithOptions(w, out, format, RenderOptions{})
}

// RenderOutputWithOptions formats and writes MetricOutput to w using the specified format and RenderOptions.
func RenderOutputWithOptions(w io.Writer, out metrics.MetricOutput, format string, opts RenderOptions) error {
	switch strings.ToLower(format) {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(out)

	case "csv":
		return renderCSV(w, out, ',')

	case "tsv":
		return renderCSV(w, out, '\t')

	case "markdown", "md":
		return renderMarkdown(w, out, opts)

	case "text", "table", "":
		return renderTextTable(w, out, opts)

	default:
		return fmt.Errorf("unsupported output format: %s (supported: text, json, csv, tsv, markdown)", format)
	}
}

func renderCSV(w io.Writer, out metrics.MetricOutput, delimiter rune) error {
	writer := csv.NewWriter(w)
	writer.Comma = delimiter
	defer writer.Flush()

	// Header
	header := []string{"group_key", "count", "p50", "p75", "p90", "p95", "p99", "mean", "min", "max", "unit"}
	if err := writer.Write(header); err != nil {
		return err
	}

	writeRow := func(s metrics.GroupSummary) error {
		p50Val, p75Val, p90Val, p95Val, p99Val, meanVal, minVal, maxVal := s.P50, s.P75, s.P90, s.P95, s.P99, s.Mean, s.Min, s.Max
		unitVal := s.Unit
		if s.Unit == "seconds" {
			p50Val = metrics.FormatDurationDecimalHours(s.P50)
			p75Val = metrics.FormatDurationDecimalHours(s.P75)
			p90Val = metrics.FormatDurationDecimalHours(s.P90)
			p95Val = metrics.FormatDurationDecimalHours(s.P95)
			p99Val = metrics.FormatDurationDecimalHours(s.P99)
			meanVal = metrics.FormatDurationDecimalHours(s.Mean)
			minVal = metrics.FormatDurationDecimalHours(s.Min)
			maxVal = metrics.FormatDurationDecimalHours(s.Max)
			unitVal = "hours"
		}
		row := []string{
			s.GroupKey,
			fmt.Sprintf("%d", s.Count),
			fmt.Sprintf("%.2f", p50Val),
			fmt.Sprintf("%.2f", p75Val),
			fmt.Sprintf("%.2f", p90Val),
			fmt.Sprintf("%.2f", p95Val),
			fmt.Sprintf("%.2f", p99Val),
			fmt.Sprintf("%.2f", meanVal),
			fmt.Sprintf("%.2f", minVal),
			fmt.Sprintf("%.2f", maxVal),
			unitVal,
		}
		return writer.Write(row)
	}

	if len(out.Groups) > 0 {
		for _, g := range out.Groups {
			if err := writeRow(g); err != nil {
				return err
			}
		}
	} else {
		out.Summary.GroupKey = "Total"
		if err := writeRow(out.Summary); err != nil {
			return err
		}
	}

	return nil
}

func renderMarkdown(w io.Writer, out metrics.MetricOutput, opts RenderOptions) error {
	fmt.Fprintf(w, "### PR Analytics: `%s %s`\n\n", out.Domain, out.Metric)
	if opts.Percentiles {
		fmt.Fprintf(w, "| Group | Count | p50 | p75 | p90 | p95 | p99 | Mean |\n")
		fmt.Fprintf(w, "|---|---|---|---|---|---|---|---|\n")
	} else {
		fmt.Fprintf(w, "| Group | Count | p50 | p75 | p90 | Mean |\n")
		fmt.Fprintf(w, "|---|---|---|---|---|---|\n")
	}

	formatVal := func(s float64, unit string) string {
		if unit == "seconds" {
			return metrics.FormatDurationHours(s)
		}
		if unit == "percent" {
			return fmt.Sprintf("%.1f%%", s)
		}
		return fmt.Sprintf("%.1f", s)
	}

	writeGroupRow := func(label string, s metrics.GroupSummary) {
		if opts.Percentiles {
			fmt.Fprintf(w, "| **%s** | %d | %s | %s | %s | %s | %s | %s |\n",
				label, s.Count,
				formatVal(s.P50, s.Unit),
				formatVal(s.P75, s.Unit),
				formatVal(s.P90, s.Unit),
				formatVal(s.P95, s.Unit),
				formatVal(s.P99, s.Unit),
				formatVal(s.Mean, s.Unit),
			)
			return
		}
		fmt.Fprintf(w, "| **%s** | %d | %s | %s | %s | %s |\n",
			label, s.Count,
			formatVal(s.P50, s.Unit),
			formatVal(s.P75, s.Unit),
			formatVal(s.P90, s.Unit),
			formatVal(s.Mean, s.Unit),
		)
	}

	if len(out.Groups) > 0 {
		for _, g := range out.Groups {
			writeGroupRow(g.GroupKey, g)
		}
	} else {
		writeGroupRow("Total", out.Summary)
	}

	if len(out.DetailedPRs) > 0 {
		fmt.Fprintf(w, "\n#### Matching PRs (%d)\n\n", len(out.DetailedPRs))
		fmt.Fprintf(w, "| # | State | Author | Created | Title |\n")
		fmt.Fprintf(w, "|---|---|---|---|---|\n")
		for _, pr := range out.DetailedPRs {
			fmt.Fprintf(w, "| #%d | %s | @%s | %s | %s |\n",
				pr.Number,
				pr.State,
				escapeMarkdownCell(pr.Author),
				pr.CreatedAt.Format("2006-01-02"),
				escapeMarkdownCell(pr.Title),
			)
		}
	}

	return nil
}

func renderTextTable(w io.Writer, out metrics.MetricOutput, opts RenderOptions) error {
	ruleWidth := 65
	if opts.Percentiles {
		ruleWidth = 89
	}

	headerTitle := fmt.Sprintf("📊 %s %s Analytics", strings.ToUpper(out.Domain), strings.ToUpper(out.Metric))
	fmt.Fprintln(w, headerTitle)
	fmt.Fprintln(w, strings.Repeat("━", ruleWidth))

	formatVal := func(s float64, unit string) string {
		if unit == "seconds" {
			return metrics.FormatDurationHours(s)
		}
		if unit == "percent" {
			return fmt.Sprintf("%.1f%%", s)
		}
		return fmt.Sprintf("%.1f", s)
	}

	if len(out.Groups) > 0 {
		if opts.Percentiles {
			fmt.Fprintf(w, "%-16s %-8s %-12s %-12s %-12s %-12s %-12s %-10s\n",
				"Group", "Count", "p50 (Median)", "p75", "p90", "p95", "p99", "Mean")
		} else {
			fmt.Fprintf(w, "%-16s %-8s %-12s %-12s %-12s %-10s\n",
				"Group", "Count", "p50 (Median)", "p75", "p90", "Mean")
		}
		fmt.Fprintln(w, strings.Repeat("─", ruleWidth))
		for _, g := range out.Groups {
			if opts.Percentiles {
				fmt.Fprintf(w, "%-16s %-8d %-12s %-12s %-12s %-12s %-12s %-10s\n",
					truncate(g.GroupKey, 15),
					g.Count,
					formatVal(g.P50, g.Unit),
					formatVal(g.P75, g.Unit),
					formatVal(g.P90, g.Unit),
					formatVal(g.P95, g.Unit),
					formatVal(g.P99, g.Unit),
					formatVal(g.Mean, g.Unit),
				)
			} else {
				fmt.Fprintf(w, "%-16s %-8d %-12s %-12s %-12s %-10s\n",
					truncate(g.GroupKey, 15),
					g.Count,
					formatVal(g.P50, g.Unit),
					formatVal(g.P75, g.Unit),
					formatVal(g.P90, g.Unit),
					formatVal(g.Mean, g.Unit),
				)
			}
		}
		fmt.Fprintln(w, strings.Repeat("─", ruleWidth))
	}

	s := out.Summary
	if opts.Percentiles {
		fmt.Fprintf(w, "Summary: %d PRs analyzed | p50: %s | p75: %s | p90: %s | p95: %s | p99: %s | Mean: %s\n",
			s.Count,
			formatVal(s.P50, s.Unit),
			formatVal(s.P75, s.Unit),
			formatVal(s.P90, s.Unit),
			formatVal(s.P95, s.Unit),
			formatVal(s.P99, s.Unit),
			formatVal(s.Mean, s.Unit),
		)
	} else {
		fmt.Fprintf(w, "Summary: %d PRs analyzed | p50: %s | p75: %s | p90: %s | Mean: %s\n",
			s.Count,
			formatVal(s.P50, s.Unit),
			formatVal(s.P75, s.Unit),
			formatVal(s.P90, s.Unit),
			formatVal(s.Mean, s.Unit),
		)
	}

	// Display any extra domain metrics
	if len(s.ExtraMetrics) > 0 {
		for k, v := range s.ExtraMetrics {
			switch k {
			case "top_failing":
				m, ok := v.(map[string]int)
				if ok && len(m) > 0 {
					fmt.Fprintln(w, "\nTop Failing Check Suites:")
					for checkName, count := range m {
						fmt.Fprintf(w, "  • %s: %d failures\n", checkName, count)
					}
				}
			case "top_timed_out":
				m, ok := v.(map[string]int)
				if ok && len(m) > 0 {
					fmt.Fprintln(w, "\nTop Timed Out Check Suites:")
					for checkName, count := range m {
						fmt.Fprintf(w, "  • %s: %d timeouts\n", checkName, count)
					}
				}
			case "top_bottlenecks":
				m, ok := v.(map[string]int)
				if ok && len(m) > 0 {
					fmt.Fprintln(w, "\nTop Critical Path Bottleneck Checks:")
					for checkName, count := range m {
						fmt.Fprintf(w, "  • %s: slowest in %d PRs\n", checkName, count)
					}
				}
			}
		}
	}

	if len(out.DetailedPRs) > 0 {
		fmt.Fprintf(w, "\nMatching PRs (%d):\n", len(out.DetailedPRs))
		fmt.Fprintf(w, "%-8s %-8s %-16s %-12s %s\n", "#", "State", "Author", "Created", "Title")
		fmt.Fprintln(w, strings.Repeat("─", ruleWidth))
		for _, pr := range out.DetailedPRs {
			cleanTitle := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(pr.Title)
			fmt.Fprintf(w, "#%-7d %-8s %-16s %-12s %s\n",
				pr.Number,
				pr.State,
				truncate("@"+pr.Author, 15),
				pr.CreatedAt.Format("2006-01-02"),
				truncate(cleanTitle, 50),
			)
		}
	}

	return nil
}

func escapeMarkdownCell(str string) string {
	r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ", "|", `\|`)
	return r.Replace(str)
}

func truncate(str string, maxLen int) string {
	runes := []rune(str)
	if len(runes) <= maxLen {
		return str
	}
	if maxLen <= 1 {
		return "…"
	}
	return string(runes[:maxLen-1]) + "…"
}

// RenderRawExport serializes unaggregated, individual ProcessedPR records to the given io.Writer.
//
// It supports two export formats:
//   - "csv": Flattened comma-separated table containing all PR timestamps, cycle times in decimal hours,
//     CI failure booleans, review counts, and semicolon-delimited label lists.
//   - "json" (or any default): Pretty-printed JSON array containing the full slice of ProcessedPR records.
//
// Useful for piping raw PR telemetry into data pipelines, pandas, DuckDB, or data warehouses.
func RenderRawExport(w io.Writer, prs []metrics.ProcessedPR, format string) error {
	if strings.ToLower(format) == "csv" {
		writer := csv.NewWriter(w)
		defer writer.Flush()

		header := []string{
			"number", "title", "author", "state", "is_draft",
			"created_at", "ready_for_review_at", "first_reviewed_at", "merged_at", "closed_at",
			"ttm_hours", "ttfr_hours", "draft_hours",
			"additions", "deletions", "changed_files", "commit_count", "size_category",
			"had_ci_failure", "ci_failed_runs", "reviews_count", "review_roundtrips", "labels",
			"bot_reviews_count", "time_to_first_bot_review_seconds",
		}
		if err := writer.Write(header); err != nil {
			return err
		}

		for _, pr := range prs {
			ttmStr, ttfrStr, draftStr, ttfbStr := "", "", "", ""
			if pr.TimeToMergeSeconds != nil {
				ttmStr = fmt.Sprintf("%.2f", metrics.FormatDurationDecimalHours(*pr.TimeToMergeSeconds))
			}
			if pr.TimeToFirstReview != nil {
				ttfrStr = fmt.Sprintf("%.2f", metrics.FormatDurationDecimalHours(*pr.TimeToFirstReview))
			}
			if pr.DraftDurationSeconds > 0 {
				draftStr = fmt.Sprintf("%.2f", metrics.FormatDurationDecimalHours(pr.DraftDurationSeconds))
			}
			if pr.TimeToFirstBotReview != nil {
				ttfbStr = fmt.Sprintf("%.2f", *pr.TimeToFirstBotReview)
			}

			firstRevStr, mergedStr, closedStr := "", "", ""
			if pr.FirstReviewedAt != nil {
				firstRevStr = pr.FirstReviewedAt.Format("2006-01-02T15:04:05Z")
			}
			if pr.MergedAt != nil {
				mergedStr = pr.MergedAt.Format("2006-01-02T15:04:05Z")
			}
			if pr.ClosedAt != nil {
				closedStr = pr.ClosedAt.Format("2006-01-02T15:04:05Z")
			}

			row := []string{
				fmt.Sprintf("%d", pr.Number),
				pr.Title,
				pr.Author,
				pr.State,
				fmt.Sprintf("%t", pr.IsDraft),
				pr.CreatedAt.Format("2006-01-02T15:04:05Z"),
				pr.ReadyForReviewAt.Format("2006-01-02T15:04:05Z"),
				firstRevStr,
				mergedStr,
				closedStr,
				ttmStr,
				ttfrStr,
				draftStr,
				fmt.Sprintf("%d", pr.Additions),
				fmt.Sprintf("%d", pr.Deletions),
				fmt.Sprintf("%d", pr.ChangedFiles),
				fmt.Sprintf("%d", pr.CommitCount),
				pr.SizeCategory,
				fmt.Sprintf("%t", pr.HadCIFailure),
				fmt.Sprintf("%d", pr.CIFailedRuns),
				fmt.Sprintf("%d", pr.ReviewsCount),
				fmt.Sprintf("%d", pr.ReviewRoundtrips),
				strings.Join(pr.Labels, ";"),
				fmt.Sprintf("%d", pr.BotReviewsCount),
				ttfbStr,
			}
			if err := writer.Write(row); err != nil {
				return err
			}
		}
		return nil
	}

	// Default JSON
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(prs)
}
