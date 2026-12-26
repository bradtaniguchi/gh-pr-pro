# Schema Contracts & Serialization Specifications

This document defines the exact serialization specifications for all output formats supported by `gh-pr-pro`.

---

## 1. Aggregate Metric CSV Schema

When running any metric command with `--csv` (e.g. `gh pr-pro time merge --csv`):

- **Delimiter**: `,` (ASCII 44)
- **Header Row**:
  ```text
  group_key,count,p50,p75,p90,p95,p99,mean,min,max,unit
  ```
- **Column Specifications**:
  1. `group_key`: string (e.g., `"Total"`, `"2025-01"`, `"@octocat"`, `"L"`)
  2. `count`: integer string (e.g., `"42"`)
  3. `p50`: float formatted to 2 decimals (`%.2f`)
  4. `p75`: float formatted to 2 decimals (`%.2f`)
  5. `p90`: float formatted to 2 decimals (`%.2f`)
  6. `p95`: float formatted to 2 decimals (`%.2f`)
  7. `p99`: float formatted to 2 decimals (`%.2f`)
  8. `mean`: float formatted to 2 decimals (`%.2f`)
  9. `min`: float formatted to 2 decimals (`%.2f`)
  10. `max`: float formatted to 2 decimals (`%.2f`)
  11. `unit`: string (`"seconds"`, `"percent"`, `"revisions"`, `"lines"`, `"commits"`, `"prs"`)

*Note: For duration metrics where `unit == "seconds"`, `p50` through `mean` are converted to decimal hours (`%.2f`), while `min` and `max` remain raw seconds and `unit` remains `"seconds"`.*

---

## 2. Aggregate Metric TSV Schema

When running any metric command with `--tsv` (e.g. `gh pr-pro quality rework --tsv`):

- **Delimiter**: `\t` (Tab, ASCII 9)
- **Header Row**:
  ```text
  group_key	count	p50	p75	p90	p95	p99	mean	min	max	unit
  ```
- Columns follow the exact specifications as CSV above.

---

## 3. Raw Export CSV Schema

When running `gh pr-pro export --csv`:

- **Delimiter**: `,` (ASCII 44)
- **Header Row** (25 columns):
  ```text
  number,title,author,state,is_draft,created_at,ready_for_review_at,first_reviewed_at,merged_at,closed_at,ttm_hours,ttfr_hours,draft_hours,additions,deletions,changed_files,commit_count,size_category,had_ci_failure,ci_failed_runs,reviews_count,review_roundtrips,labels,bot_reviews_count,time_to_first_bot_review_seconds
  ```
- **Labels**: multiple labels are joined with `;` (semicolon) to prevent CSV delimiter conflicts.
- **Timestamps**: RFC3339 format (`2006-01-02T15:04:05Z`) or empty string `""` if event has not occurred.
- **Durations**: `ttm_hours`, `ttfr_hours`, and `draft_hours` are decimal hours formatted to 2 decimal places (`%.2f`), or empty string `""` if the event was not reached; `time_to_first_bot_review_seconds` is formatted in seconds (`%.2f`).

---

## 4. Metric JSON Contract

When running any metric command with `--json`:

```json
{
  "domain": "time",
  "metric": "merge",
  "time_window": {
    "since": "2025-01-01T00:00:00Z",
    "until": "2025-02-01T00:00:00Z",
    "past": "30d"
  },
  "summary": {
    "group_key": "Total",
    "count": 15,
    "p50": 14200.5,
    "p75": 28400.0,
    "p90": 45000.0,
    "p95": 60000.0,
    "p99": 75000.0,
    "mean": 21000.2,
    "min": 120.0,
    "max": 80000.0,
    "unit": "seconds",
    "extra_metrics": {}
  },
  "groups": [],
  "prs": []
}
```

- Field names MUST remain `snake_case` in JSON serialization.
- `extra_metrics` is optional; if present, keys depend on domain/metric (e.g., `top_failing` / `failed_rate_percent` for `quality ci`, `avg_queue_seconds` / `top_bottlenecks` for `time ci`).
- `prs` is populated whenever matching PRs exist (omitted only when empty).

---

## 5. Markdown Table Contract

When running with `--markdown` or `--format md` (`-f md`):
- Default header row (6 columns): `| Group | Count | p50 | p75 | p90 | Mean |` with GFM separator `|---|---|---|---|---|---|`
- Extended header row when `--percentiles` is enabled (8 columns): `| Group | Count | p50 | p75 | p90 | p95 | p99 | Mean |` with GFM separator `|---|---|---|---|---|---|---|---|`
- Duration values are formatted with compact human-readable units (`FormatDurationHours`, e.g., `14.2h`, `2.1d`).
- When `--detailed` is enabled and matching PRs exist, a `#### Matching PRs (N)` GFM table is appended (`| # | State | Author | Created | Title |`).
