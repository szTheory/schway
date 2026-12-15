# Phase 43 timing: before and after

Measured with read-only `gh api` calls. Formulas: wall = run `updated_at` minus
`run_started_at`; queue = job `started_at` minus `created_at`; duration = job
`completed_at` minus `started_at`. Skipped jobs are left out. All times are
minutes. No log text is quoted here.

goal_under_20_minutes: missed

The goal was 20 minutes wall. Both new runs finished near 33 minutes, about a
third faster than the 42.6 minute baseline but 12 to 13 minutes over the goal.
Queue time did not cause the miss on its own: the critical path job spent only
0.1 minutes queued in run 1 and 8.9 in run 2, and its duration alone (32.6 and
23.4) exceeds or nears the goal.

## Runs

run_id: 49445076540
wall_minutes: 42.6
role: baseline, sha edb5109e, two legs per host (unsharded), cache setting true

run_id: 49588451698
wall_minutes: 32.9
role: first final-layout run, sha c0364ec1, created 16:22:58Z, completed 16:55:52Z

run_id: 49595747140
wall_minutes: 32.5
role: second final-layout run, sha c0364ec1 (same commit), created 16:56:09Z (after run 1 completed), completed 17:28:41Z

Both new runs: every non-skipped job success, shard completeness success.

## Per job (queue and duration, separate)

Baseline 49445076540:

| Job | Queue | Duration |
|---|---|---|
| checks (ubuntu-latest) | 0.0 | 24.9 |
| current evidence aggregate (ubuntu-latest) | 0.0 | 8.7 |
| checks (macos-latest) | 1.1 | 41.5 |
| current evidence aggregate (macos-latest) | 13.0 | 16.6 |

Run 1, 49588451698:

| Job | Queue | Duration |
|---|---|---|
| current evidence aggregate (ubuntu-latest) | 0.0 | 1.9 |
| current evidence aggregate (macos-latest) | 0.1 | 3.0 |
| checks (ubuntu-latest, test 1/2) | 0.1 | 9.2 |
| checks (ubuntu-latest, test 2/2) | 0.0 | 6.0 |
| checks (ubuntu-latest, race 1/2) | 0.0 | 9.2 |
| checks (ubuntu-latest, race 2/2) | 0.0 | 16.1 |
| checks (macos-latest, test 1/2) | 6.4 | 13.3 |
| checks (macos-latest, test 2/2) | 0.1 | 9.3 |
| checks (macos-latest, race 1/2) | 0.1 | 32.6 |
| checks (macos-latest, race 2/2) | 3.1 | 12.8 |
| shard completeness | 0.0 | 0.1 |

Run 2, 49595747140:

| Job | Queue | Duration |
|---|---|---|
| current evidence aggregate (ubuntu-latest) | 0.0 | 2.2 |
| current evidence aggregate (macos-latest) | 0.0 | 3.3 |
| checks (ubuntu-latest, test 1/2) | 0.0 | 10.9 |
| checks (ubuntu-latest, test 2/2) | 0.0 | 5.6 |
| checks (ubuntu-latest, race 1/2) | 0.0 | 13.7 |
| checks (ubuntu-latest, race 2/2) | 0.0 | 15.0 |
| checks (macos-latest, test 1/2) | 3.3 | 9.6 |
| checks (macos-latest, test 2/2) | 0.4 | 10.8 |
| checks (macos-latest, race 1/2) | 8.9 | 23.4 |
| checks (macos-latest, race 2/2) | 0.1 | 21.9 |
| shard completeness | 0.0 | 0.1 |

Queue figures for macOS jobs are queue behind hosted macOS capacity (annotated
by the runner as capacity constrained), reported here separately and not
subtracted from wall.

## Critical path

- Baseline: current evidence aggregate (macos) waited 13.0 then ran 16.6, but the longest chain was the macOS unsharded checks job, 1.1 queue plus 41.5.
- Run 1: checks (macos-latest, race 1/2), 0.1 queue plus 32.6, then shard completeness 0.1. The macOS race half 1 alone is the wall.
- Run 2: checks (macos-latest, race 1/2), 8.9 queue plus 23.4 (it waited for a macOS slot while four other macOS jobs held them), then shard completeness; the race half 2 (21.9) ran in parallel.

## Cache state

baseline_cache: cold (run 49445076540 had cache: true, but its annotations show "Restore cache failed: Dependencies file is not found ... Supported file pattern: go.sum" on all four jobs, so no cache was ever restored)
new_cache: cold (caching is off by CONTEXT [Cache]; hosted runners are fresh for each job)
warm: unmeasured, because hosted runners are fresh for each job and caching is off by CONTEXT [Cache], so this layout has no warm hosted configuration

## Caveats

- Two runs are a small sample. The two new wall times (32.9 and 32.5) agree closely, but the macOS race half 1 duration moved from 32.6 to 23.4 and its queue from 0.1 to 8.9 between them; a larger sample would be needed to claim a stable figure.
- Total runner minutes (sum of job durations) rose: baseline 91.7, run 1 113.5, run 2 116.4. Sharding bought wall time with about 22 to 25 more runner minutes (roughly 24 to 27 percent more) per run.
- The leg that now dominates is the macOS race suite: its two halves are the longest jobs in both runs (32.6 and 12.8 in run 1; 23.4 and 21.9 in run 2). The split pins in 43-PROFILE.md balance by test time, but the two macOS race halves took unequal time in run 1 (32.6 against 12.8), which this record does not explain. Reaching 20 minutes would likely need a finer split or less work in the macOS race leg; that is an inference, not a measurement. Not tuned or re-dispatched here; that needs a new approval.
