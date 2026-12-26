package cmd

import (
	"github.com/spf13/cobra"
)

var qualityCmd = &cobra.Command{
	Use:   "quality [subcommand]",
	Short: "CI/CD failure rates, review rework, conflicts, and revert PR metrics",
	Long: `Commands to analyze pull request quality, CI stability, merge conflicts, and review friction:
  • ci        - Latest-commit CI failure rate, failed check-run totals, and per-check failure counts
  • rework    - Count of CHANGES_REQUESTED review submissions per PR
  • conflicts - Percentage of PRs currently flagged CONFLICTING at fetch time
  • reverts   - Percentage of PRs that are reverts (detected by title or label)`,
	Example: `  # Analyze CI failure rates over the past 60 days
  gh pr-pro quality ci --past 60d --base main

  # Review rework cycles grouped by PR author
  gh pr-pro quality rework --past 90d --group-by author

  # Revert PR percentage over the last year
  gh pr-pro quality reverts --past 1y`,
}

var qualityCICmd = &cobra.Command{
	Use:   "ci",
	Short: "Analyze latest-commit CI failure rates and per-check failure counts",
	Long: `Evaluates CI stability from each PR's latest commit status rollup. Reports the percentage
of PRs whose latest commit had a failed or timed-out check, plus failed/timed-out/cancelled PR
counts, total failed check runs (reported as total_retries in JSON), and per-check failure counts.`,
	Example: `  # Weekly CI failure rate and failing check counts
  gh pr-pro quality ci --past 60d --group-by week

  # Inspect only PRs that experienced CI failures
  gh pr-pro quality ci --checks failure --detailed`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "quality", "ci")
	},
}

var qualityReworkCmd = &cobra.Command{
	Use:   "rework",
	Short: "Analyze CHANGES_REQUESTED review counts per PR",
	Long: `Measures review friction by counting CHANGES_REQUESTED review submissions per PR
(self-reviews excluded; bot reviews excluded unless --bots include|only). PRs with no
CHANGES_REQUESTED reviews count as 0. Does not track commits pushed after review.`,
	Example: `  # Review roundtrips grouped by PR size category
  gh pr-pro quality rework --past 90d --group-by size`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "quality", "rework")
	},
}

var qualityConflictsCmd = &cobra.Command{
	Use:   "conflicts",
	Short: "Analyze percentage of PRs flagged CONFLICTING at fetch time",
	Long: `Reports the percentage of PRs whose GitHub mergeable status was CONFLICTING at fetch time
(point-in-time snapshot; merged/closed PRs typically report UNKNOWN). Does not measure conflict
resolution time.`,
	Example: `  # Merge conflict snapshot rate for open PRs over the past 6 months
  gh pr-pro quality conflicts --past 6m --state open`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "quality", "conflicts")
	},
}

var qualityRevertsCmd = &cobra.Command{
	Use:   "reverts",
	Short: "Analyze percentage of PRs that are reverts (by title or label)",
	Long: `Reports the percentage of PRs in the filtered set that are themselves reverts, detected by
a title starting with 'Revert "' or 'Revert:' or any label containing 'revert'. Does not link to
the original reverted PR or measure time to revert.`,
	Example: `  # Quarterly revert PR rate over the last year
  gh pr-pro quality reverts --past 1y --group-by quarter`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "quality", "reverts")
	},
}

func init() {
	qualityCmd.AddCommand(qualityCICmd)
	qualityCmd.AddCommand(qualityReworkCmd)
	qualityCmd.AddCommand(qualityConflictsCmd)
	qualityCmd.AddCommand(qualityRevertsCmd)
}
