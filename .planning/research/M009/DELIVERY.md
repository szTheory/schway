# Delivery: CI and feedback latency (M009 research)

**Researched:** 2026-12-14
**Method:** read-only reading of `ci.yml`, `scripts/`, session tests; `gh` job, step and log data for run 49445076540 (M008 receipt, `edb5109e`) and five earlier runs. No suite was run. Projections are arithmetic on one run, not measurements.

## 1. Verdict

1. Splitting race from test is right: about 43 min wall to about 26 min.
2. Sharding `session` is right, but second, and only with a measured per-test profile and a completeness check. About 90% of `session` time is not profiled today.
3. There is a cheaper win nobody has listed: the aggregate jobs spend about 40% of their receipt steps printing huge hex lines to the step log.
4. Make this the first M009 phase.

## 2. Where the time goes (HIGH: hosted data)

Run wall 42.6 min. Runner time 91.7 min.

| Job | Duration | Queue before start |
|---|---|---|
| checks (macos) | **41.5 min** (critical path) | 1 min |
| checks (ubuntu) | 24.9 min | 0 |
| aggregate (macos) | 16.6 min | **13 min** |
| aggregate (ubuntu) | 8.7 min | 0 |

`checks` steps, seconds:

| Step | macOS | ubuntu |
|---|---|---|
| `go test -race ./...` | **1509** | 921 |
| `go test ./...` | 883 | 496 |
| vet / guards / race repeat | 29 / 21 / 12 | 27 / 13 / 13 |
| checkout, Go, clang, libc++, build | about 30 | about 20 |

Largest packages, seconds (packages overlap, `-p` defaults to CPU count):

| Package | macOS test | macOS race | ubuntu test | ubuntu race |
|---|---|---|---|---|
| `internal/compiler/session` | **767** | **1118** | 411 | 676 |
| `cmd/schway` | 267 | 215 | 169 | 119 |
| `internal/compiler/native` | 171 | 240 | 83 | 113 |
| `internal/compiler/syntax` | 12 | 173 | 16 | 113 |
| `check` / `corevalidate` | 57 / 27 | 87 / 74 | 64 / 23 | 92 / 80 |

- Runners for this public repo: ubuntu 4 vCPU / 16 GB, macOS 3 vCPU / 7 GB.
- `session` is serial: 695 `Test` functions, and only one test uses `t.Parallel`. Some tests spawn nested `go test` processes, so it is not strictly single-core.
- Growth: macOS test/race steps were 255/567 s on 2026-10-13, 582/1040 s on 10-19, 883/1509 s now.
- `setup-go` caching does nothing. Both logs say `Restore cache failed: Dependencies file is not found ... go.sum`.

Aggregate receipt steps, seconds:

| Step | macOS | of which tests | of which log emission | ubuntu (log emission) |
|---|---|---|---|---|
| `verify-phase32.sh --milestone M007` | 321 | about 176 | about 138 | 152 (65) |
| `verify-phase32.sh --milestone M008` | 466 | about 302 | about 167 | 255 (93) |

**Log emission (MEDIUM-HIGH, inferred from timestamps).** `verify-phase32.sh` runs `cat "$verify_tmp/m007-inventory.log"`, which holds one `-control-events-hex` line per control, up to 615 K characters (2.9 M characters for M008). The gap around each line grows with the square of its length (615 K: about 100 s; 256 K: about 17 to 20 s). That points to the runner's log processing, not the tests.

**Redundancy.** M007's 17 controls are a subset of M008's 30, and the control tests also run in `go test ./...` on the same OS. The M007 step is a second execution of a closed milestone's receipt on every push.

**Profile gap.** The hex lines carry `go test -json` timings, but only for control tests. The largest `session` ones on macOS are `TestPhase35BitwiseOptimizationMatrix` 12.8 s, `TestPhase40ScanMetricMutationControls` 6.8 s and `TestPhase371CompatibilityAmendmentControls` 4.8 s. All profiled `session` tests total about 43 s of 767 s.

**Race value.** A search of non-test code under `cmd/`, `internal/` and `scripts/` found no `go` statements. Goroutines appear only in tests. The race detector [only finds races in executed code](https://go.dev/doc/articles/race_detector) and costs 2 to 20 times the run time. This is a reason to schedule it in parallel, not a reason to drop it here.

## 3. Ranked changes

| # | Change | Expected saving | Effort | Risk of silent coverage loss |
|---|---|---|---|---|
| 1 | Race in its own job per OS (with the `-count=20` repeat) | wall 42.6 to about 26 min; runner minutes +1 to 2 | Medium (pins, binder) | **Medium** (see trap below) |
| 2 | Keep hex lines in the artifact, not the step log | macOS aggregate about -5 min, ubuntu about -2.6 min; no wall change until #3 | Small | None if the artifact is byte-identical |
| 3 | Shard `session` | race/test jobs to about 12 to 14 min (rough) | Medium to large | **High** without the check in section 4 |
| 4 | Stop replaying M007; M009 receipt replaces M008 rather than adding a third step | macOS about -3 min after #2 | Small code, a policy decision | Low (same tests run in `checks`); loses the fresh M007 receipt |
| 5 | `t.Parallel` in slow, isolated `session` tests | unknown; also speeds local runs | Medium, needs profile | Low for coverage, medium for flakiness |
| 6 | Fix or disable the Go cache | under 1 min per job (estimate) | Trivial | **High if `-count=1` is forgotten** |

### 1. Split race

`checks` keeps vet, build, guards and `go test ./...` (about 16 min on macOS). `race` needs setup, clang, libc++ and the race command (about 26 min). No `needs:` between them.

**Trap.** `TestPhase32HostedCIEnv` slices from `checks:` to `evidence-aggregate:` and uses `Contains`. A new job placed there without `SCHWAY_REQUIRE_NATIVE: "1"` would still pass that test while native tests skip. `phase42WorkflowProblems` would reject the layout today, but it has to be edited for this change, so the protection can be edited away with it. Parse jobs by name and assert the env on every suite job.

### 2. Hex lines

In the M007 and M008 workflow steps:

```sh
sh scripts/verify-phase32.sh --milestone M008 2>&1 | tee "$RUNNER_TEMP/...log" | grep -v -- '-control-events-hex '
```

The artifact stays the same bytes, `pipefail` stays, and the `2>&1 | tee` substring stays. `phase42ProducerStep` pins the exact block and must change with it. Check that no consumer reads hex rows from job logs; `check-milestone-binding.sh` reads downloaded artifacts.

### 3. Shard `session`

- **Profile first.** `go test -json -count=1` on `session` for both OSes, locally or as a one-off uploaded artifact.
- **Use separate jobs.** macOS has 3 vCPU and 7 GB, so several race processes in one job will contend.
- **Mind the macOS limit of 5 concurrent jobs** on [Free and Pro](https://docs.github.com/en/actions/reference/limits), account-wide. This run already queued one macOS job for 13 min (cause not established).
- **Suggested layout per OS:** `rest` (all other packages, test then race) plus 3 `session` shards (test then race), plus the aggregate: 5 macOS jobs. Rough shard time is (767 + 1118) / 3, about 10.5 min plus setup. A push and a dispatch together will queue.
- Keep `session` as one package. Splitting it into real packages would touch the inventory and ownership meta-tests for no extra speed.

### 6. Cache

`cache-dependency-path: go.mod` would enable it. It would also restore Go's test result cache, and `go test ./...` has no `-count=1`, so results could print `(cached)`. [Cache reuse tracks files and environment variables the test reads](https://pkg.go.dev/cmd/go#hdr-Testing_flags), not the installed clang. Add `-count=1` to both suite commands or set `cache: false`. The key only changes with `go.mod`, so the benefit is small. I would set `cache: false` to remove the warning.

## 4. Proving no test is lost

Put the partition in one script (for example `scripts/shard-go-tests.sh PKG INDEX COUNT`), usable locally and in CI.

1. **Discover, never hand-list:** `go test -list .` on the package, keep `^(Test|Fuzz|Example)`, sort with `LC_ALL=C`. Refuse an empty list. Lists are per OS because of build constraints.
2. **Assign totally:** round-robin by sorted position, or by hash. A new test lands in a shard automatically. If timing weights are added, unknown names still get a default shard.
3. **Run** `-run '^(A|B|...)$' -count=1 -json`. Anchors matter. Matched parents run all subtests ([`go help testflag`](https://pkg.go.dev/cmd/go#hdr-Testing_flags)).
4. **Fan-in job** (`if: always()`, fails unless every needed job is `success`): download each shard's list and events; require that all shards saw the same full list, that top-level `run` events are pairwise disjoint, and that their union equals the list, with no `fail`. Do this for test and race separately.
5. **One-time equivalence before switching:** compare the `(test or subtest, final action)` set from an unsharded `-json` run with the union of shards at the same commit and OS. The `skip` sets must match, not only the pass sets.
6. **Armed controls:** drop one name, duplicate one name, omit one shard artifact, turn one pass into a skip. Each must be refused.
7. **Order dependence:** try `-shuffle=on` several times first. Sharding changes which tests share a process.

`-list` shows top-level names only, so step 5 is what covers subtests. `scripts/assert-go-tests.sh` already has the discovery and exact-name pattern to copy.

## 5. Meta-tests and gates that must change

All under `internal/compiler/session/` unless noted.

| File | Test or check | What it pins |
|---|---|---|
| `session_phase6_test.go` | `TestCIWorkflowRunsCurrentAggregateGate` | vet, test, race and repeat text before `evidence-aggregate:`; this is what justifies `SCHWAY_PHASE6_SUITE: covered-by-checks` |
| `session_phase32_ci_test.go` | `TestPhase32HostedCIEnv` | env per job, job order, `GOFLAGS` on phase6 |
| same | `TestPhase32CIHostMatrix` | aggregate slice ends at `phase26-focused:` |
| `session_phase27_host_test.go` | `TestPhase27CIHostMatrix` | literal `- run: go test ./...` and `- run: go test -race -timeout=30m ./...` |
| `session_phase24_model_test.go` | `TestPhase24ReadmeAndVerifierScriptContract` | aggregate slice ends at `validation-corpus-receipt:` |
| `session_phase38_receipts_test.go` | `TestPhase38WorkflowFailureControls`; four-job fixture | M007 step text; job names |
| `session_phase42_receipts_test.go` | `TestPhase42WorkflowControls`, `phase42ChecksHeader`, `phase42FullSuiteSteps`, `phase42ProducerStep`; job fixture | exact job headers and step blocks; M008 follows M007 |
| `scripts/check-milestone-binding.sh` | `required_jobs`, `required_steps` | **exactly 4 jobs**, `checks (os)` with `full` and `race` |

- The `ci.yml` guard step runs most of these, so a mistake fails fast. Add any new guard to that list.
- `scripts/codedigest.sh` hashes `ci.yml` and `scripts/`, so these edits change the digest. Do them before the M009 freeze, never between freeze and receipt.
- The binder needs a new M009 job set. Leave M007 and M008 validation unchanged so their fixtures still pass.
- Branch protection was not checked. If it names `checks (...)` as required, update it.

## 6. Its own first phase?

**Yes.** A short Phase 1 of M009, before any language work.

- Every later phase pays the hosted loop on each dispatch, including failed ones (the previous attempt ran 58 min and failed).
- It changes gate and receipt wiring. Mixing that with language changes makes a red run ambiguous.
- M009's receipt job set should be defined once, against the final job layout.

Suggested order:

1. Hex lines out of the step log; profile `session`; `cache: false`.
2. Race job split; meta-tests parse jobs by name; M009 binder job set.
3. Shard with the completeness check, sized from the profile.

Exit criteria: two green dispatches, wall time reported for both with queue time separate, the equivalence comparison from step 5 archived, and all armed controls refusing. Target under 20 min wall excluding queue; treat that as a goal to check, not a promise.

**Needs an owner decision first:** `PROJECT.md` says to change CI only after the M008 evidence no longer needs re-checking, because the binder rejects source changes after its ingest base. Any M009 source change has the same effect, so confirm M008 will only be re-checked at its freeze.

## 7. Open gaps

- Per-test `session` timings (blocks sizing the shards).
- Whether the hex-line cost is runner log processing or pipe backpressure (one dispatch after change 2 settles it).
- Cause of the 13 min macOS queue.
- Whether any `session` test depends on order or on another test's state.
- Not considered in depth: dropping macOS race on pull requests. It saves time but removes darwin/arm64 race coverage.

## Sources

- Hosted runs of this repo: 49445076540, 49430534707, 49430515853, 39305431405, 38335175306, 38315799626
- https://go.dev/doc/articles/race_detector
- https://pkg.go.dev/cmd/go#hdr-Testing_flags and local `go help testflag`
- https://docs.github.com/en/actions/reference/limits
- https://docs.github.com/en/actions/reference/runners/github-hosted-runners
- https://github.com/actions/setup-go (current docs cover v6+; the v5 `go.sum` behaviour is taken from this repo's log warning)
