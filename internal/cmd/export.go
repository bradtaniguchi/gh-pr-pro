package cmd

import (
	"os"

	"github.com/brad/gh-pr-pro/internal/metrics"
	"github.com/brad/gh-pr-pro/internal/output"
	"github.com/spf13/cobra"
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Stream raw, unaggregated PR records for data pipelines",
	Long: `Exports unaggregated per-PR records with calculated timestamps, review latencies, CI status,
labels, and commit metrics (JSON includes full ProcessedPR records with reviewers and CI details;
CSV outputs a 25-column flattened subset with review counts, CI failure flags, and ';'-joined labels).
Designed strictly for streaming into data pipelines and analytical engines (DuckDB, Pandas, Snowflake, PostgreSQL).

` + "AUTOMATION & AGENT GUIDANCE:\n" +
		"  • Default Window: Defaults to `--past 30d`. For broader historical exports, explicitly specify\n" +
		"    `--past <duration>` (e.g. `--past 1y`) or `--since <YYYY-MM-DD>`.\n" +
		"  • Supported Formats: Outputs JSON by default (overriding inherited `--format text`) or 25-column\n" +
		"    CSV (`--csv` / `--format csv`). `--tsv` and `--markdown` emit JSON; `--group-by`,\n" +
		"    `--percentiles`, and `--detailed` are ignored.\n" +
		"  • Avoid for Aggregate Metrics: Do not use `export` to compute percentiles, cycle times, or CI\n" +
		"    failure rates. Use domain commands (`overview`, `time`, `quality`, `code`, `team`) with `--json`\n" +
		"    which calculate statistical percentiles and aggregations natively.",
	Example: `  # Stream 1 year of raw PR records to CSV
  gh pr-pro export --past 1y --csv > pr_metrics_2025.csv

  # Export PR records for a specific date window in JSON
  gh pr-pro export --since 2025-01-01 --until 2025-06-30 --json > pr_h1.json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts, err := ParseFilterOptions(cmd)
		if err != nil {
			return err
		}

		prs, err := FetchAndProcessPRs(opts)
		if err != nil {
			return err
		}

		filtered := metrics.FilterPRs(prs, opts)
		format := opts.Format
		if format == "text" || format == "" {
			format = "json" // default export to json if not specified
		}

		return output.RenderRawExport(os.Stdout, filtered, format)
	},
}
