---
phase: 41-explicit-file-output-and-wc
verified: 2026-12-14T20:32:05Z
status: passed
score: 12/12 must-haves verified
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-UAT.md", ".planning/phases/41-explicit-file-output-and-wc/deferred-items.md", ".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json", "README.md", "cmd/schway/main.go", "cmd/schway/main_phase32_routes_test.go", "cmd/schway/main_phase41_claims_test.go", "cmd/schway/main_phase41_diagnostics_test.go", "cmd/schway/main_phase41_discovery_test.go", "cmd/schway/main_phase41_guide_test.go", "cmd/schway/main_phase41_wc_test.go", "examples/longest_line/README.md", "examples/longest_line/adapter.c", "examples/longest_line/adapter.h", "examples/longest_line/file_bytes.bindings.json", "examples/longest_line/lib/longest_line.schway", "examples/longest_line/lib/scan.schway", "examples/longest_line/longest_line.schway", "examples/longest_line/wc.schway", "internal/compiler/cgen/cgen.go", "internal/compiler/cgen/cgen_exit_literals_test.go", "internal/compiler/cgen/cgen_phase40_product_test.go", "internal/compiler/cgen/cgen_phase41_output_test.go", "internal/compiler/cgen/cgen_phase41_unit_internal_test.go", "internal/compiler/cgen/cgen_program.go", "internal/compiler/cgen/export_test.go", "internal/compiler/cgen/product_admission.go", "internal/compiler/check/check.go", "internal/compiler/check/check_phase41_unit_internal_test.go", "internal/compiler/core/core_convention_absence_test.go", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/corevalidate/corevalidate_phase40_product_test.go", "internal/compiler/corevalidate/corevalidate_phase40_uninitialized_internal_test.go", "internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go", "internal/compiler/corevalidate/export_test.go", "internal/compiler/interp/export_test.go", "internal/compiler/interp/interp.go", "internal/compiler/interp/interp_phase40_owner_controls_internal_test.go", "internal/compiler/interp/interp_phase41_output_test.go", "internal/compiler/interp/interp_phase41_unit_internal_test.go", "internal/compiler/interp/product_admission.go", "internal/compiler/native/native_phase41_unit_test.go", "internal/compiler/originvalidate/export_test.go", "internal/compiler/originvalidate/originvalidate.go", "internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go", "internal/compiler/pathoracle/export_test.go", "internal/compiler/pathoracle/pathoracle.go", "internal/compiler/pathoracle/pathoracle_phase40_product_test.go", "internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go", "internal/compiler/session/session.go", "internal/compiler/session/session_phase272_identity_test.go", "internal/compiler/session/session_phase28_manifest_test.go", "internal/compiler/session/session_phase30_prechange_test.go", "internal/compiler/session/session_phase34_prechange_test.go", "internal/compiler/session/session_phase34_surface_test.go", "internal/compiler/session/session_phase35_admission_mutation_test.go", "internal/compiler/session/session_phase35_prechange_test.go", "internal/compiler/session/session_phase36_prechange_test.go", "internal/compiler/session/session_phase36_surface_test.go", "internal/compiler/session/session_phase39_longest_line_test.go", "internal/compiler/session/session_phase40_fixture_ledger_test.go", "internal/compiler/session/session_phase40_product_test.go", "internal/compiler/session/session_phase41_fixture_ledger_test.go", "internal/compiler/session/session_phase41_identity_test.go", "internal/compiler/session/session_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest.go", "internal/compiler/surfacemanifest/manifest_phase40_product_test.go", "internal/compiler/surfacemanifest/manifest_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest_test.go", "internal/compiler/syntax/parser.go", "internal/compiler/testsupport/testsupport.go", "internal/compiler/testsupport/testsupport_internal_test.go", "scripts/phase41-receipt-validator.js", "scripts/verify-phase41.sh", "testdata/phase16/public-emitter-consumers.json", "testdata/phase40/surface-census.json", "testdata/phase40/surface-witnesses.json", "testdata/phase41/diagnostic-examples.md", "testdata/phase41/new-fixture-ledger.json", "testdata/phase41/required-subjects.json", "testdata/phase41/surface-witnesses.json"]
covered_digest: "v4:sha256:ccfab97ba839633c3698268529efd4b7eb9fd310991969bfe8e5e82b0bc7c249"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    reason: "Every named neighbor is refused. Known diagnostic limits, listed in deferred-items.md (entry if/while before the last projection, and four weak messages), are accepted as follow-up work; they change no behaviour."
    accepted_by: "szTheory"
    accepted_at: "2026-12-14T20:31:29Z"
re_verification:
  previous_status: gaps_found
  previous_score: 11/12
  gaps_closed:
    - "Roadmap SC4 / DX-26 diagnostics: closed by developer override, not by a code change"
  gaps_remaining: []
  regressions: []
human_accepted_items:
  - source: 41-UAT.md
    items: "APP-18, DX-26 and DX-27 concurrency backstops; POSIX/Unicode/locale and abort-like cleanup prohibitions"
    accepted_by: "user"
    accepted_at: "2026-12-14"
---

# Phase 41: Explicit file output and wc Verification Report

**Phase Goal:** A developer can run `wc PATH` with exact three-field byte semantics using the same scan as `longest_line`, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Verified:** 2026-12-14T20:32:05Z
**Status:** passed
**Re-verification:** Yes, to apply a developer override. No source has changed since bea0d448.

## Goal Achievement

The runnable goal is achieved. The one open item, the diagnostics half of roadmap SC4, is accepted by override. The code still has the limit; it is recorded, not fixed.

Evidence below was gathered at bea0d448 and reused. A diff from that commit shows changes under `.planning` only. This pass added one check of the override's scope, described under the accepted limits.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | SC1: `wc PATH` prints exactly LINES WORDS BYTES plus LF with the stated byte rules on both engines; wrong-semantics controls fail | VERIFIED | Phase 41 byte-answer and mutation-control tests pass. One fresh input gave the expected `3 7 30` on interpreter, native and app run. |
| 2 | SC2: both utilities import the same `scan` and consume its `ScanStats` | VERIFIED | Both entries import `lib.scan`; shared-identity test passes; examples unchanged since 31b9c58a. |
| 3 | SC3: only explicit writes, exact file/write/cap outcomes, effects once, owner released once | VERIFIED | Outcome, write-failure, cleanup and broken-pipe tests pass. |
| 4 | SC4: installed surface and actionable diagnostics identify the Unit route and refused neighbors, U64 behavior intact, clean-checkout guide runs | PASSED (override) | Surface, U64 behavior and guide verified; every probed neighbor refused. Override: known diagnostic limits accepted as follow-up work, accepted by szTheory on 2026-12-14. |
| 5 | A renamed product and field layout runs through the same route | VERIFIED | Generic route tracer test passes. |
| 6 | Six consumers each reject forged Unit, product, projection, owner, view and release facts | VERIFIED | Peer-local control tests pass. |
| 7 | Reachable pre-release helper closure refuses hidden output and owner effects | VERIFIED | Hidden direct, transitive, resource and untaken-branch tests pass. |
| 8 | Traversal, writes, projections and malformed cells are charged before work | VERIFIED | Exact-limit and over-limit tests pass. |
| 9 | The inherited pre-release checked-defect exception is exposed | VERIFIED | Pre-release defect limit test passes. |
| 10 | APP-18 backstop: no shared owner/output state or arbitrary-interruption promise | VERIFIED (human) | UAT item 1. Plan 41-05 changed only diagnostic and surface text paths. |
| 11 | DX-26 backstop: surface and diagnostics promise nothing about interruption or shared stdout | VERIFIED (human) | UAT item 2. The new messages make no such promise. |
| 12 | DX-27 backstop: guide implies no transactional stdout, timing, cleanup or two-host evidence | VERIFIED (human) | UAT item 3. Guide unchanged; guide test passes. |

**Score:** 12/12 truths pass, one of them by override (0 present, behavior-unverified).

### Accepted Limits (Override)

The override was matched to truth 4: its `must_have` text is the wording of the gap in the previous report. `deferred-items.md` lists these limits.

| Limit | In deferred-items.md |
|---|---|
| Entry `if` or `while` between acquire and the last field projection is reported as `syntax.expected_linear_result` on a later, valid projection line | Yes |
| Entry `if` or `while` before acquire is reported as `syntax.expected_scalar_operand` and `syntax.expected_rbrace` on the valid acquire line | Yes |
| A write before acquire, or between acquire and view: advice omits that acquire and view must also precede the first write | Yes |
| Unit `main` with no projection and no write gets the U64 route message | Yes |
| `main` returning `FileBytes` or `ByteView` gets the U64 record route message | Yes |
| Stray `let` before acquire is reported at the `path` parameter with record-construction advice | Yes |

The before-acquire case was found in this pass, with a CLI built from the current source and `if 1 < 2` or `while 1 < 2` inserted into a copy of `examples/longest_line/wc.schway`. The program is refused and the override's wording, "before the last projection", covers it. `deferred-items.md` was then widened to include it.

The follow-up also owes a test that places a loop and a branch before the projections; the current cases place them only after.

### Admission and Compiled Output (against 31b9c58a)

| Check | Result |
|---|---|
| `check`, core interface and debug map on 173 tracked `.schway` files | No exit-status drift. Accepted outputs byte-identical (97, 101 and 105 accepted). Diagnostics on refused files unchanged |
| 121 sources embedded in surface witnesses, `check` | No exit-status drift |
| All neighbor probes of the previous pass | Same accept or refuse decision from both compilers |
| Native `wc` built by both compilers | Same size; differs in 48 bytes, the same count as two builds by one compiler |
| Source diff over lowering, peer validators, interpreter, session and examples | Empty |

On the one local-record program, the debug map now reports invalid source where it reported an operational failure, and `query` now answers as it does for any checker-refused program. Neither admits or compiles anything new.

### Prohibitions

| Prohibition | Status | Evidence |
|---|---|---|
| No POSIX, Unicode or locale compatibility claim | Satisfied (human, UAT 4) | Guide unchanged; disclaimer test passes. |
| No claim of destructor execution on every terminal defect | Satisfied (human, UAT 5) | Guide unchanged; diagnostic examples still do not promise cleanup on abort-like defects. |

### Required Artifacts

`verify.artifacts` passes every declared artifact: 41-01 11/11, 41-02 8/8, 41-03 6/6, 41-04 6/6, 41-05 4/4.

### Key Link Verification

| From | To | Status | Evidence |
|---|---|---|---|
| `examples/longest_line/wc.schway` | `examples/longest_line/lib/scan.schway` | WIRED | Import and `scan(view)` call; shared-identity test |
| Checker | Core, origin, path, interpreter and C validators | WIRED | Forged-fact controls; new checker refusal matches the peers' imported-record rule on the probes |
| Generated owner release | Explicit output helpers and CLI | WIRED | Physical cleanup and outcome tests |
| Checker messages | Surface witness `expected_hint` rows | WIRED | Witness tests pass |
| Guide commands | Both public engines | WIRED | Clean-checkout guide test |

### Data-Flow Trace (Level 4)

The path argument is read into the owner, the view exposes its bytes, `scan` computes all fields, and `wc` projects and writes them. Status: FLOWING.

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| All Phase 41 tests in the packages that have them | focused run selecting the Phase 41 name prefix | 445 pass events across 10 packages, 0 fail, 0 skip | PASS |
| Surface, census, limit and recovery tests | focused runs over session, surfacemanifest, syntax, testsupport and the CLI | pass | PASS |
| Drift guards | focused inventory, groundedness, reconciliation and lifecycle run | pass | PASS |
| Refused neighbors | `schway check` on mutated copies | all refused; diagnostic limits as listed above | PASS (override) |

No full suite, whole-package sweep or race run was made.

### Probe Execution

No `probe-*.sh` scripts are declared or present.

### Requirements Coverage

| Requirement | Source plan | Status | Evidence |
|---|---|---|---|
| APP-18 | 41-01 to 41-04 | SATISFIED | Truths 3, 5 to 8 |
| APP-19 | 41-01, 41-03, 41-04 | SATISFIED | Truths 1 and 2 |
| APP-20 | 41-01 to 41-04 | SATISFIED | Truth 3 |
| DX-26 | 41-04, 41-05 | SATISFIED (override) | Surface satisfied; diagnostic limits accepted |
| DX-27 | 41-04 | SATISFIED | Truth 4 guide evidence |

No requirement is orphaned.

### Anti-Patterns Found

No TBD, FIXME or XXX debt markers in the changed non-planning files. No row below blocks.

| File | Pattern | Severity | Impact |
|---|---|---|---|
| `internal/compiler/syntax/parser.go`, `internal/compiler/check/check.go` | The limits in the accepted table | Warning | Accepted by override; all are refusals |
| `internal/compiler/check/check.go` | `write_u64(7)` refused as "permits only explicit writes after release" | Info | Does not say the operand must be a bound local; not in deferred-items.md |
| `internal/compiler/check/check.go` | Assigning to an immutable `let` reports the projection message | Info | Listed as open in 41-UAT.md |
| `internal/` | `gofmt -l` lists eight files | Info | Predates 31b9c58a; recorded in deferred-items.md |

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None outstanding. The five claim reviews were accepted in 41-UAT.md.

### Gaps Summary

No gaps remain. One must-have passes by override rather than by the code meeting it. Phase 42 covers evidence only and does not schedule the diagnostic follow-up, so `deferred-items.md` is its only record.

---

_Verified: 2026-12-14T20:32:05Z_
_Verifier: Claude (gsd-verifier)_
