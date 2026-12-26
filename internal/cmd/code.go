package cmd

import (
	"github.com/spf13/cobra"
)

var codeCmd = &cobra.Command{
	Use:   "code [subcommand]",
	Short: "Code change size and commit count metrics",
	Long: `Commands to analyze pull request size (lines changed) and commit counts:
  • size    - Lines changed (additions + deletions) with S/M/L/XL bucketing via --group-by size
  • commits - Commit count per PR`,
	Example: `  # Breakdown PR size distribution grouped by author
  gh pr-pro code size --past 90d --group-by author

  # Commit count distribution per PR
  gh pr-pro code commits --past 60d`,
}

var codeSizeCmd = &cobra.Command{
	Use:   "size",
	Short: "Analyze lines changed per PR (additions + deletions) with S/M/L/XL bucketing",
	Long: `Reports the distribution (mean/percentiles) of total lines changed (additions + deletions) per PR.
Use --group-by size to bucket PRs into S (<100), M (100-499), L (500-999), and XL (1000+) lines.
Changed-file counts are available via --min-files/--max-files filters and JSON/export records.`,
	Example: `  # Size distribution for the past 6 months grouped by month
  gh pr-pro code size --past 6m --group-by month

  # Filter out large generated PRs over 2,000 lines
  gh pr-pro code size --max-lines 2000`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "code", "size")
	},
}

var codeCommitsCmd = &cobra.Command{
	Use:   "commits",
	Short: "Analyze commit count per PR",
	Long:  `Measures the distribution of commit counts per pull request.`,
	Example: `  # Commits per PR over the past 90 days
  gh pr-pro code commits --past 90d`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "code", "commits")
	},
}

func init() {
	codeCmd.AddCommand(codeSizeCmd)
	codeCmd.AddCommand(codeCommitsCmd)
}
