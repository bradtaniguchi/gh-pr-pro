package cmd

import (
	"github.com/spf13/cobra"
)

var timeCmd = &cobra.Command{
	Use:   "time [subcommand]",
	Short: "Lifecycle, latency, and duration metrics",
	Long: `Commands to analyze pull request timing and latency metrics across each lifecycle stage:
  • merge  - Total cycle time from PR creation to merge
  • review - Time to First Review (TTFR) and reviewer response turnaround
  • draft  - Duration PRs spend in draft mode before marked ready for review
  • pickup - Latency from ready-for-review to first review (currently equivalent to review/TTFR)
  • idle   - Inactivity duration during PR lifecycle (currently unimplemented; reports 0s)
  • ci     - CI/CD pipeline execution turnaround, queue latency, and bottleneck checks`,
	Example: `  # Analyze merge cycle time over the past 90 days grouped by month
  gh pr-pro time merge --past 90d --group-by month

  # Analyze CI pipeline execution turnaround over the past 60 days
  gh pr-pro time ci --past 60d

  # Inspect Time to First Review (TTFR) grouped by reviewer
  gh pr-pro time review --past 30d --group-by reviewer

  # Check draft duration for PRs authored by a specific team member
  gh pr-pro time draft --past 6m --author @octocat`,
}

var timeMergeCmd = &cobra.Command{
	Use:   "merge",
	Short: "Analyze time from PR creation to merge (Cycle Time)",
	Long: `Measures total cycle time from when a PR is created until it is merged into the base branch
(CreatedAt to MergedAt; use "time draft" to analyze draft duration separately). Calculates
median (p50), p75, p90, and mean durations.`,
	Example: `  # Monthly merge cycle time trends for the last 6 months
  gh pr-pro time merge --past 6m --group-by month

  # Merge times on main branch with extended percentiles
  gh pr-pro time merge --base main --percentiles`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "merge")
	},
}

var timeReviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Analyze Time to First Review (TTFR) and reviewer response turnaround",
	Long: `Measures Time to First Review (TTFR) from when a PR is ready for review until the first
review submission, as well as individual reviewer response turnaround latencies.`,
	Example: `  # TTFR grouped by reviewer over the last 30 days
  gh pr-pro time review --past 30d --group-by reviewer

  # Detailed individual review turnaround in JSON format
  gh pr-pro time review --past 14d --detailed --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "review")
	},
}

var timeDraftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Analyze duration PRs spend in draft mode before ready for review",
	Long: `Measures how long pull requests remain in draft status before being marked as ready for review.
Helps identify whether PRs are being developed in draft mode for long periods before peer review.`,
	Example: `  # Draft duration grouped by PR size category (S/M/L/XL)
  gh pr-pro time draft --past 90d --group-by size`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "draft")
	},
}

var timePickupCmd = &cobra.Command{
	Use:   "pickup",
	Short: "Analyze latency from ready-for-review to first review (equivalent to TTFR)",
	Long: `Measures the queue latency from when a PR is ready for review until the first review
submission (ReadyForReviewAt to FirstReviewedAt). Currently equivalent to "time review" (TTFR)
because GitHub review-request timeline events are not yet fetched.`,
	Example: `  # Review pickup delay for the last 60 days
  gh pr-pro time pickup --past 60d`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "pickup")
	},
}

var timeIdleCmd = &cobra.Command{
	Use:   "idle",
	Short: "Analyze PR inactivity duration (currently unimplemented; reports 0s)",
	Long: `Placeholder for measuring PR inactivity durations (waiting on author vs. peer review).
Currently unimplemented on fetched PRs (always reports 0s) because full commit and comment
activity timeline events are not yet fetched from GitHub.`,
	Example: `  # Inactivity duration for open PRs
  gh pr-pro time idle --state open`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "idle")
	},
}

var timeCICmd = &cobra.Command{
	Use:   "ci",
	Short: "Analyze CI/CD pipeline execution duration, queue latency, and bottlenecks",
	Long: `Measures automated CI/CD pipeline turnaround times, runner queue dispatch delays,
and total compute runtime across PRs. Calculates median (p50), p75, p90, and mean wall-clock execution durations
and identifies critical path bottleneck checks.`,
	Example: `  # Analyze CI pipeline turnaround duration over the past 60 days
  gh pr-pro time ci --past 60d

  # Pipeline duration grouped by PR size category
  gh pr-pro time ci --past 90d --group-by size

  # Inspect queue delay and pipeline timings for merged PRs
  gh pr-pro time ci --state merged --percentiles`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "ci")
	},
}

func init() {
	timeCmd.AddCommand(timeMergeCmd)
	timeCmd.AddCommand(timeReviewCmd)
	timeCmd.AddCommand(timeDraftCmd)
	timeCmd.AddCommand(timePickupCmd)
	timeCmd.AddCommand(timeIdleCmd)
	timeCmd.AddCommand(timeCICmd)
}
