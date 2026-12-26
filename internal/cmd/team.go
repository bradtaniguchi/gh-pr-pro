package cmd

import (
	"github.com/spf13/cobra"
)

var teamCmd = &cobra.Command{
	Use:   "team [subcommand]",
	Short: "Team throughput, review workload, and collaboration flow",
	Long: `Commands to analyze team cohort throughput, reviewer workload distribution, and review coverage:
  • throughput - PR cohort outcomes (opened vs merged vs closed) and remaining open backlog delta
  • reviews    - Review workload distribution and TTFR by reviewer
  • unreviewed - Merged PRs with zero external peer reviews`,
	Example: `  # PR throughput and backlog trends over the past year
  gh pr-pro team throughput --past 1y --group-by month

  # Review workload balance across team members
  gh pr-pro team reviews --past 90d

  # Unreviewed / self-merged PR bypass rate
  gh pr-pro team unreviewed --past 6m`,
}

var teamThroughputCmd = &cobra.Command{
	Use:   "throughput",
	Short: "Analyze PR cohort outcomes (opened vs merged vs closed) and backlog delta",
	Long: `For PRs created in the selected window (bucketed by creation date), reports opened (all),
merged, and closed counts by current state along with backlog_delta = opened - (merged + closed)
(PRs from that cohort still open; not event-based inflow/outflow).`,
	Example: `  # Monthly throughput and backlog delta for the last year
  gh pr-pro team throughput --past 1y --group-by month`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "team", "throughput")
	},
}

var teamReviewsCmd = &cobra.Command{
	Use:   "reviews",
	Short: "Analyze review workload distribution and responsiveness by reviewer",
	Long: `Breaks down review load across team reviewers by defaulting --group-by to "reviewer"
(when omitted or "none") and computing reviewed PR counts and Time to First Review (TTFR)
latency percentiles across PRs reviewed by each reviewer (honoring --bots, --bot-users,
and --bot-pattern). Delegates to "time review" aggregation (JSON output reports
"domain": "time", "metric": "review").`,
	Example: `  # Review workload over the last 90 days in CSV format
  gh pr-pro team reviews --past 90d --csv`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts, err := ParseFilterOptions(cmd)
		if err != nil {
			return err
		}
		if opts.GroupBy == "" || opts.GroupBy == "none" {
			opts.GroupBy = "reviewer"
		}
		return RunMetricCommandWithOpts("time", "review", opts)
	},
}

var teamUnreviewedCmd = &cobra.Command{
	Use:   "unreviewed",
	Short: "Analyze merged PRs that received no external peer review",
	Long: `Reports the percentage of PRs in the filtered set (use --state merged to restrict the
denominator to merged PRs) that were merged with zero reviews from someone other than the author
(author self-reviews and, by default, bot reviews are excluded; honors --bots/--bot-users/--bot-pattern).
Merger identity is not inspected.`,
	Example: `  # Unreviewed PR percentage over the past 6 months
  gh pr-pro team unreviewed --past 6m`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "team", "unreviewed")
	},
}

func init() {
	teamCmd.AddCommand(teamThroughputCmd)
	teamCmd.AddCommand(teamReviewsCmd)
	teamCmd.AddCommand(teamUnreviewedCmd)
}
