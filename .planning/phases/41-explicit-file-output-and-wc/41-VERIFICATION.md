---
phase: 41-explicit-file-output-and-wc
verified: 2026-12-15T03:35:41Z
status: passed
score: 12/12 must-haves verified
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-UAT.md", ".planning/phases/41-explicit-file-output-and-wc/deferred-items.md", ".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json", "README.md", "cmd/schway/main.go", "cmd/schway/main_phase32_routes_test.go", "cmd/schway/main_phase41_claims_test.go", "cmd/schway/main_phase41_diagnostics_test.go", "cmd/schway/main_phase41_discovery_test.go", "cmd/schway/main_phase41_guide_test.go", "cmd/schway/main_phase41_wc_test.go", "examples/longest_line/README.md", "examples/longest_line/adapter.c", "examples/longest_line/adapter.h", "examples/longest_line/file_bytes.bindings.json", "examples/longest_line/lib/longest_line.schway", "examples/longest_line/lib/scan.schway", "examples/longest_line/longest_line.schway", "examples/longest_line/wc.schway", "internal/compiler/cgen/cgen.go", "internal/compiler/cgen/cgen_exit_literals_test.go", "internal/compiler/cgen/cgen_phase40_product_test.go", "internal/compiler/cgen/cgen_phase41_output_test.go", "internal/compiler/cgen/cgen_phase41_unit_internal_test.go", "internal/compiler/cgen/cgen_program.go", "internal/compiler/cgen/export_test.go", "internal/compiler/cgen/product_admission.go", "internal/compiler/check/check.go", "internal/compiler/check/check_phase41_unit_internal_test.go", "internal/compiler/core/core_convention_absence_test.go", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/corevalidate/corevalidate_phase40_product_test.go", "internal/compiler/corevalidate/corevalidate_phase40_uninitialized_internal_test.go", "internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go", "internal/compiler/corevalidate/export_test.go", "internal/compiler/interp/export_test.go", "internal/compiler/interp/interp.go", "internal/compiler/interp/interp_phase40_owner_controls_internal_test.go", "internal/compiler/interp/interp_phase41_output_test.go", "internal/compiler/interp/interp_phase41_unit_internal_test.go", "internal/compiler/interp/phase40_work_testhook.go", "internal/compiler/interp/product_admission.go", "internal/compiler/native/native.go", "internal/compiler/native/native_app_test.go", "internal/compiler/native/native_phase41_unit_test.go", "internal/compiler/originvalidate/export_test.go", "internal/compiler/originvalidate/originvalidate.go", "internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go", "internal/compiler/pathoracle/export_test.go", "internal/compiler/pathoracle/pathoracle.go", "internal/compiler/pathoracle/pathoracle_phase40_product_test.go", "internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go", "internal/compiler/session/session.go", "internal/compiler/session/session_phase272_identity_test.go", "internal/compiler/session/session_phase28_manifest_test.go", "internal/compiler/session/session_phase30_prechange_test.go", "internal/compiler/session/session_phase34_prechange_test.go", "internal/compiler/session/session_phase34_surface_test.go", "internal/compiler/session/session_phase35_admission_mutation_test.go", "internal/compiler/session/session_phase35_prechange_test.go", "internal/compiler/session/session_phase36_prechange_test.go", "internal/compiler/session/session_phase36_surface_test.go", "internal/compiler/session/session_phase39_longest_line_test.go", "internal/compiler/session/session_phase40_fixture_ledger_test.go", "internal/compiler/session/session_phase40_product_test.go", "internal/compiler/session/session_phase41_fixture_ledger_test.go", "internal/compiler/session/session_phase41_identity_test.go", "internal/compiler/session/session_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest.go", "internal/compiler/surfacemanifest/manifest_phase40_product_test.go", "internal/compiler/surfacemanifest/manifest_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest_test.go", "internal/compiler/syntax/format.go", "internal/compiler/syntax/format_roundtrip_test.go", "internal/compiler/syntax/parser.go", "internal/compiler/testsupport/testsupport.go", "internal/compiler/testsupport/testsupport_internal_test.go", "scripts/phase41-receipt-validator.js", "scripts/verify-phase41.sh", "testdata/phase16/public-emitter-consumers.json", "testdata/phase40/surface-census.json", "testdata/phase40/surface-witnesses.json", "testdata/phase41/diagnostic-examples.md", "testdata/phase41/new-fixture-ledger.json", "testdata/phase41/required-subjects.json", "testdata/phase41/surface-witnesses.json"]
covered_digest: "v4:sha256:38ef8b5670e22358c273628bada73404f84738cdd1300d861bc3a29e215549df"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    reason: "Every named neighbor is refused. Known diagnostic limits, listed in deferred-items.md (entry if/while before the last projection, and four weak messages), are accepted as follow-up work; they change no behaviour."
    accepted_by: "szTheory"
    accepted_at: "2026-12-14T20:31:29Z"
re_verification:
  previous_status: passed
  previous_score: 12/12
  gaps_closed: []
  gaps_remaining: []
  regressions: []
human_accepted_items:
  - source: 41-UAT.md
    items: "APP-18, DX-26 and DX-27 concurrency backstops; POSIX/Unicode/locale and abort-like cleanup prohibitions"
    accepted_by: "user"
    accepted_at: "2026-12-14"
  - source: "deferred-items.md, Accepted limits, 2026-12-14 (pre-freeze review)"
    items: "Weak refusals for write_u64(stats.lines), a write in a U64 entry and in an entry returning ScanStats; unchecked native longest_line output write; exit 125 for a missing input with --evidence=events"
    accepted_by: "szTheory"
    accepted_at: "2026-12-14"
---

# Phase 41: Explicit file output and wc Verification Report

**Phase Goal:** A developer can run `wc PATH` with exact three-field byte semantics using the same scan as `longest_line`, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Verified:** 2026-12-15T03:35:41Z (commit c0694f10, plus uncommitted planning edits)
**Status:** passed
**Re-verification:** Yes, scoped to what changed. The previous report was `passed` (2026-12-15T01:46:44Z, commit d3427a7e); one covered file changed after it.

## Goal Achievement

The goal is still achieved. Results not listed as re-checked below are carried forward from the previous report and were not run again.

### Changes since the previous report

Compared: commit d3427a7e against the working tree, over the 96 covered files and over `cmd`, `internal`, `scripts`, `examples`, `testdata`, `README.md` and `.github`.

| Change | Covered | Effect checked | Result |
|---|---|---|---|
| `deferred-items.md`, three added `status: acknowledged` lines, one per section (uncommitted, milestone closeout) | Yes, the only covered file that moved | Diff and full file | No existing line changed. The override's heading and every listed limit read as before. Acknowledged does not mean fixed |
| b9ff679d, `.github/workflows/ci.yml` adds a 20-count race repeat of `TestPhase40ProductInterpreterOwnerControls` to the `checks` job | No | Diff, job placement, local run of that test under `-race` | Adds a step and removes none. 20 local runs passed |
| b9ff679d, `session_phase6_test.go` requires the repeat step in the `checks` job | No | Diff, focused run | Stricter guard; passes |

No product source, example, script or testdata file differs from d3427a7e. Later commits also changed planning documents outside the covered set, including a new witness entry in Phase 40's `deferred-items.md`. Apart from that entry, those documents were not reviewed here.

### Race coverage

The previous report recorded that the race fixed in 085b4a8b shows only on some schedules, and that CI ran the race suite once per host after d3427a7e. b9ff679d adds 20 repeats of the concurrency test on each host. `42-HOST-RUN.json` records run 49445076540 at edb5109e, which contains that step, as successful in both `checks` jobs. That record was read, not queried from GitHub. edb5109e has no difference from the current commit in the code paths listed above. Passing repeats lower the chance of a missed race and do not rule one out.

### Observable Truths

Carried forward. No file behind these truths changed, apart from the acknowledgment lines.

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | SC1: `wc PATH` prints exactly LINES WORDS BYTES plus LF with the stated byte rules on both engines; wrong-semantics controls fail | VERIFIED | Byte-answer and mutation-control tests passed in the previous focused Phase 41 run |
| 2 | SC2: both utilities import the same `scan` and consume its `ScanStats` | VERIFIED | Both entries import `lib.scan`; shared-identity test passes |
| 3 | SC3: only explicit writes, exact file/write/cap outcomes, effects once, owner released once | VERIFIED | Outcome, write-failure, cleanup and broken-pipe tests pass. The route under this criterion is the Unit one |
| 4 | SC4: installed surface and actionable diagnostics identify the Unit route and refused neighbors, U64 behavior intact, clean-checkout guide runs | PASSED (override) | Surface, U64 route and guide tests pass. Override accepted by szTheory on 2026-12-14 |
| 5 | A renamed product and field layout runs through the same route | VERIFIED | Generic route tracer test passes |
| 6 | Six consumers each reject forged Unit, product, projection, owner, view and release facts | VERIFIED | Peer-local control tests pass |
| 7 | Reachable pre-release helper closure refuses hidden output and owner effects | VERIFIED | Hidden direct, transitive, resource and untaken-branch tests pass |
| 8 | Traversal, writes, projections and malformed cells are charged before work | VERIFIED | Exact-limit and over-limit tests pass |
| 9 | The inherited pre-release checked-defect exception is exposed | VERIFIED | Pre-release defect limit test passes |
| 10 | APP-18 backstop: no shared owner/output state or arbitrary-interruption promise | VERIFIED (human) | UAT item 1. The two variables made atomic are test witnesses, not owner or output state |
| 11 | DX-26 backstop: surface and diagnostics promise nothing about interruption or shared stdout | VERIFIED (human) | UAT item 2; diagnostic and surface text unchanged since |
| 12 | DX-27 backstop: guide implies no transactional stdout, timing, cleanup or two-host evidence | VERIFIED (human) | UAT item 3; guide unchanged since |

**Score:** 12/12 truths pass, one of them by override (0 present, behavior-unverified).

### Accepted Limits

The override still applies and covers "Accepted Unit-route diagnostic limits" in `deferred-items.md`. The three items under "Accepted limits, 2026-12-14 (pre-freeze review)" were accepted by szTheory with no code change planned in M008. None is a new gap. The code behind them is unchanged and they were not reproduced again. The new `status: acknowledged` lines record that milestone closeout saw these entries; they do not change what was accepted.

### Prohibitions

| Prohibition | Status | Evidence |
|---|---|---|
| No POSIX, Unicode or locale compatibility claim | Satisfied (human, UAT 4) | Guide disclaimer test passes |
| No claim of destructor execution on every terminal defect | Satisfied (human, UAT 5) | Guide unchanged since the previous report |

### Required Artifacts

Carried forward; not re-run. `verify.artifacts` passed every declared artifact: 41-01 11/11, 41-02 8/8, 41-03 6/6, 41-04 6/6, 41-05 4/4.

### Key Link Verification

Carried forward; not re-run. `verify.key-links` reported 0 verified for every plan. The declared `from` and `to` values are mostly descriptions rather than file paths, so the links were judged by tests.

| From | To | Status | Evidence |
|---|---|---|---|
| `examples/longest_line/wc.schway` | `examples/longest_line/lib/scan.schway` | WIRED | Import and `scan(view)` call; shared-identity test |
| Checker | Core, origin, path, interpreter and C validators | WIRED | Forged-fact controls |
| Generated owner release | Explicit output helpers and CLI | WIRED | Cleanup and outcome tests |
| Checker messages | Surface witness `expected_hint` rows | WIRED | Witness tests pass |
| Guide commands | Both public engines | WIRED | Clean-checkout guide test |

### Data-Flow Trace (Level 4)

The path argument is read into the owner, the view exposes its bytes, `scan` computes all fields, and `wc` projects and writes them. Status: FLOWING.

### Behavioral Spot-Checks

Run in this pass, with `GOCACHE=/tmp/ai-lang-verification-gocache`:

| Behavior | Command | Result | Status |
|---|---|---|---|
| CI workflow guard, including the repeat step | `go test -count=1 -run '^TestCIWorkflowRunsCurrentAggregateGate$' ./internal/compiler/session` | pass | PASS |
| Concurrent independent file runs under the race detector | `go test -race -count=20 -run '^TestPhase40ProductInterpreterOwnerControls$' ./internal/compiler/interp` | pass | PASS |

Not re-run: the 445 Phase 41 tests, the Phase 40 witness readers, the native application shape tests, the formatter tests, the session prechange pins, the 41 planning and workflow guards as a set, `go vet` and `sh -n`. They passed in the previous report. No full or whole-package suite, full race run or `scripts/verify-phase6.sh` run was made.

### Probe Execution

No `probe-*.sh` scripts are declared or present.

### Requirements Coverage

Carried forward.

| Requirement | Source plan | Status | Evidence |
|---|---|---|---|
| APP-18 | 41-01 to 41-04 | SATISFIED | Truths 3, 5 to 8 |
| APP-19 | 41-01, 41-03, 41-04 | SATISFIED | Truths 1 and 2 |
| APP-20 | 41-01 to 41-04 | SATISFIED | Truth 3 |
| DX-26 | 41-04, 41-05 | SATISFIED (override) | Surface satisfied; weak messages accepted |
| DX-27 | 41-04 | SATISFIED | Truth 4 guide evidence |

No requirement is orphaned.

### Anti-Patterns Found

No TBD, FIXME or XXX markers in the lines added since the previous report. The rows below are carried forward and none blocks.

| File | Pattern | Severity | Impact |
|---|---|---|---|
| `internal/compiler/cgen/cgen.go`, `internal/compiler/check/check.go`, `internal/compiler/originvalidate/originvalidate.go`, `internal/compiler/pathoracle/pathoracle.go` | Test witnesses still written to plain package variables on each call | Info | Same shape as the fixed race. Not on the interpreter file path; a race only if a caller runs these concurrently. Now recorded in Phase 40 `deferred-items.md` |
| `internal/compiler/check/check.go`, `internal/compiler/syntax/parser.go`, `internal/compiler/cgen/cgen_program.go` | Three weak refusals and the unchecked `longest_line` write | Info | Accepted by szTheory, 2026-12-14 |
| `internal/compiler/native/native_app.go` | Missing input with `--evidence=events` exits 125 | Info | Accepted by szTheory, 2026-12-14 |
| `internal/compiler/native/native.go` | No pairing of callee return with `function.called`; `function.failed` allowed under a `returned` outcome | Info | From the previous pass; a forged capture of these shapes decodes, execution and output are unaffected |

### Human Verification Required

None. The five claim reviews in 41-UAT.md and the limits above are accepted.

### Gaps Summary

No gaps and no open human decision.

---

_Verified: 2026-12-15T03:35:41Z_
_Verifier: Claude (gsd-verifier)_
