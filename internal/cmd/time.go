package cmd

import (
	"github.com/spf13/cobra"
)

var timeCmd = &cobra.Command{
	Use:   "time [subcommand]",
	Short: "Lifecycle, latency, and duration metrics",
	Long: `Commands to analyze pull request timing and latency metrics across each lifecycle stage:
  • merge  - Total cycle time from PR creation to merge (merged PRs only)
  • review - Time to First Review (TTFR) from ready-for-review to first non-self review
  • draft  - Cumulative time PRs spend in draft mode before ready for review
  • pickup - Latency from ready-for-review to first review (currently equivalent to review/TTFR)
  • idle   - Inactivity duration during PR lifecycle (currently unimplemented; yields no samples)
  • ci     - CI/CD pipeline wall-clock duration on each PR's latest commit and bottleneck checks`,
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
(CreatedAt to MergedAt; use "time draft" to analyze draft duration separately). Only merged PRs
contribute timing samples (summary Count reflects all filtered PRs; add --state merged to filter).
Calculates median (p50), p75, p90, mean, and (with --percentiles) p95/p99 durations.`,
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
	Short: "Analyze Time to First Review (TTFR) from ready-for-review to first review",
	Long: `Measures per-PR Time to First Review (TTFR) from ReadyForReviewAt until the first non-self
review submission (human reviews only by default; see --bots, --bot-users, --bot-pattern).
With --group-by reviewer, each PR's TTFR is counted in every participating reviewer's group.
Individual per-reviewer response times are included in JSON records only.`,
	Example: `  # PR TTFR grouped by each participating reviewer over the last 30 days
  gh pr-pro time review --past 30d --group-by reviewer

  # Detailed PR review records in JSON format
  gh pr-pro time review --past 14d --detailed --json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "review")
	},
}

var timeDraftCmd = &cobra.Command{
	Use:   "draft",
	Short: "Analyze cumulative time PRs spend in draft mode",
	Long: `Measures total time PRs spent in draft status, summed across all draft periods (still-draft
PRs are measured up to close time or now). Only PRs that were ever in draft contribute timing
samples (summary Count reflects all filtered PRs).`,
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
	Short: "Analyze PR inactivity duration (currently unimplemented; yields no samples)",
	Long: `Placeholder for measuring PR inactivity durations (waiting on author vs. peer review).
Currently unimplemented on fetched PRs (yields no timing samples, showing 0s) because full
commit and comment activity timeline events are not yet fetched from GitHub.`,
	Example: `  # Inactivity duration for open PRs
  gh pr-pro time idle --state open`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return RunMetricCommand(cmd, "time", "idle")
	},
}

var timeCICmd = &cobra.Command{
	Use:   "ci",
	Short: "Analyze CI/CD pipeline wall-clock duration and critical path bottlenecks",
	Long: `Measures automated CI/CD pipeline wall-clock duration (earliest check start to latest check
completion) over CheckRuns on each PR's latest commit (StatusContexts excluded). JSON extra_metrics
also expose avg_queue_seconds (latest commit time to first check start), total_compute_seconds
(sum of check durations across all PRs), and top_bottlenecks (count of PRs where each check was slowest).`,
	Example: `  # Analyze CI pipeline turnaround duration over the past 60 days
  gh pr-pro time ci --past 60d

  # Pipeline duration grouped by PR size category
  gh pr-pro time ci --past 90d --group-by size

  # Pipeline duration percentiles for merged PRs (add --json for queue/compute extras)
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
