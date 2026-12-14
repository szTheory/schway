---
phase: 41-explicit-file-output-and-wc
verified: 2026-12-14T23:58:57Z
status: passed
score: 12/12 must-haves verified
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-UAT.md", ".planning/phases/41-explicit-file-output-and-wc/deferred-items.md", ".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json", "README.md", "cmd/schway/main.go", "cmd/schway/main_phase32_routes_test.go", "cmd/schway/main_phase41_claims_test.go", "cmd/schway/main_phase41_diagnostics_test.go", "cmd/schway/main_phase41_discovery_test.go", "cmd/schway/main_phase41_guide_test.go", "cmd/schway/main_phase41_wc_test.go", "examples/longest_line/README.md", "examples/longest_line/adapter.c", "examples/longest_line/adapter.h", "examples/longest_line/file_bytes.bindings.json", "examples/longest_line/lib/longest_line.schway", "examples/longest_line/lib/scan.schway", "examples/longest_line/longest_line.schway", "examples/longest_line/wc.schway", "internal/compiler/cgen/cgen.go", "internal/compiler/cgen/cgen_exit_literals_test.go", "internal/compiler/cgen/cgen_phase40_product_test.go", "internal/compiler/cgen/cgen_phase41_output_test.go", "internal/compiler/cgen/cgen_phase41_unit_internal_test.go", "internal/compiler/cgen/cgen_program.go", "internal/compiler/cgen/export_test.go", "internal/compiler/cgen/product_admission.go", "internal/compiler/check/check.go", "internal/compiler/check/check_phase41_unit_internal_test.go", "internal/compiler/core/core_convention_absence_test.go", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/corevalidate/corevalidate_phase40_product_test.go", "internal/compiler/corevalidate/corevalidate_phase40_uninitialized_internal_test.go", "internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go", "internal/compiler/corevalidate/export_test.go", "internal/compiler/interp/export_test.go", "internal/compiler/interp/interp.go", "internal/compiler/interp/interp_phase40_owner_controls_internal_test.go", "internal/compiler/interp/interp_phase41_output_test.go", "internal/compiler/interp/interp_phase41_unit_internal_test.go", "internal/compiler/interp/product_admission.go", "internal/compiler/native/native.go", "internal/compiler/native/native_app_test.go", "internal/compiler/native/native_phase41_unit_test.go", "internal/compiler/originvalidate/export_test.go", "internal/compiler/originvalidate/originvalidate.go", "internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go", "internal/compiler/pathoracle/export_test.go", "internal/compiler/pathoracle/pathoracle.go", "internal/compiler/pathoracle/pathoracle_phase40_product_test.go", "internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go", "internal/compiler/session/session.go", "internal/compiler/session/session_phase272_identity_test.go", "internal/compiler/session/session_phase28_manifest_test.go", "internal/compiler/session/session_phase30_prechange_test.go", "internal/compiler/session/session_phase34_prechange_test.go", "internal/compiler/session/session_phase34_surface_test.go", "internal/compiler/session/session_phase35_admission_mutation_test.go", "internal/compiler/session/session_phase35_prechange_test.go", "internal/compiler/session/session_phase36_prechange_test.go", "internal/compiler/session/session_phase36_surface_test.go", "internal/compiler/session/session_phase39_longest_line_test.go", "internal/compiler/session/session_phase40_fixture_ledger_test.go", "internal/compiler/session/session_phase40_product_test.go", "internal/compiler/session/session_phase41_fixture_ledger_test.go", "internal/compiler/session/session_phase41_identity_test.go", "internal/compiler/session/session_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest.go", "internal/compiler/surfacemanifest/manifest_phase40_product_test.go", "internal/compiler/surfacemanifest/manifest_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest_test.go", "internal/compiler/syntax/format.go", "internal/compiler/syntax/format_roundtrip_test.go", "internal/compiler/syntax/parser.go", "internal/compiler/testsupport/testsupport.go", "internal/compiler/testsupport/testsupport_internal_test.go", "scripts/phase41-receipt-validator.js", "scripts/verify-phase41.sh", "testdata/phase16/public-emitter-consumers.json", "testdata/phase40/surface-census.json", "testdata/phase40/surface-witnesses.json", "testdata/phase41/diagnostic-examples.md", "testdata/phase41/new-fixture-ledger.json", "testdata/phase41/required-subjects.json", "testdata/phase41/surface-witnesses.json"]
covered_digest: "v4:sha256:7d5c707dc09a5c6ab3b43a6a73140fba1ae82e78e2278ba3afef078b68b7f241"
behavior_unverified: 0
overrides_applied: 1
overrides:
  - must_have: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    reason: "Every named neighbor is refused. Known diagnostic limits, listed in deferred-items.md (entry if/while before the last projection, and four weak messages), are accepted as follow-up work; they change no behaviour."
    accepted_by: "szTheory"
    accepted_at: "2026-12-14T20:31:29Z"
re_verification:
  previous_status: human_needed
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

**Verified:** 2026-12-14T23:58:57Z
**Status:** passed
**Re-verification:** Yes. The previous report was `human_needed` on three weak refusal messages.

## Goal Achievement

The goal is achieved and no must-have fails. The one open decision is now made.

### Changes since the previous report

| Change | Effect checked | Result |
|---|---|---|
| 21d9b506, Unit capture validator | A value return is allowed only from an invocation other than the last event's | Fixed. A second value return in the entry frame is refused again; a genuine `wc` capture is accepted |
| 21d9b506, two unit cases | Run against the previous `native.go` through `-overlay` | The forged-entry case fails there and passes now, so it pins the fix |
| 7f011891, formatter joins | One-line statements, constructor fields and generic field types | Format tests pass, including the collapsed-source round trip and the generic field layout |
| 4fd5241c, `match` after a statement starts its own line | Format tests; the new fixture against the previous `format.go` through `-overlay` | Tests pass; the fixture fails there. The four `longest_line` and `wc` sources format to the same bytes as before today's formatter commits |
| History rewrite (local home-directory path replaced) | Covered files compared between the pre-rewrite and current commits | Among covered code, only a pinned content hash in the Phase 30 prechange test and a commit ID in a Phase 35 prechange test comment changed. The covered planning files differ only in replaced paths and commit IDs. Commit IDs here are the rewritten ones |
| 0bf48a17, accepted limits | `deferred-items.md` against the previous open items | All are recorded, accepted by szTheory |

### The capture validator

Forged variants of a genuine `wc` capture (temporary test injected with `-overlay`; nothing added to the repository):

| Forged document | Result |
|---|---|
| Last return carries a source place, or lacks a type | refused |
| Callee return lacks a type, or carries input, output or a target | refused |
| A second value return in the entry frame | refused |
| The same, with the last event relabelled to the callee invocation | refused |
| Callee return with no `function.called` | accepted |
| Callee return, then `function.failed` last while the outcome says `returned` | accepted |

The last two are checks the decoder never had, not something 21d9b506 loosened in the entry frame. The report stays `verified: false`. They are recorded as information only.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | SC1: `wc PATH` prints exactly LINES WORDS BYTES plus LF with the stated byte rules on both engines; wrong-semantics controls fail | VERIFIED | Byte-answer and mutation-control tests pass in the focused Phase 41 run |
| 2 | SC2: both utilities import the same `scan` and consume its `ScanStats` | VERIFIED | Both entries import `lib.scan`; shared-identity test passes |
| 3 | SC3: only explicit writes, exact file/write/cap outcomes, effects once, owner released once | VERIFIED | Outcome, write-failure, cleanup and broken-pipe tests pass. The route under this criterion is the Unit one |
| 4 | SC4: installed surface and actionable diagnostics identify the Unit route and refused neighbors, U64 behavior intact, clean-checkout guide runs | PASSED (override) | Surface, U64 route and guide tests pass. Override accepted by szTheory on 2026-12-14. Its reason does not list the three messages below |
| 5 | A renamed product and field layout runs through the same route | VERIFIED | Generic route tracer test passes |
| 6 | Six consumers each reject forged Unit, product, projection, owner, view and release facts | VERIFIED | Peer-local control tests pass |
| 7 | Reachable pre-release helper closure refuses hidden output and owner effects | VERIFIED | Hidden direct, transitive, resource and untaken-branch tests pass |
| 8 | Traversal, writes, projections and malformed cells are charged before work | VERIFIED | Exact-limit and over-limit tests pass |
| 9 | The inherited pre-release checked-defect exception is exposed | VERIFIED | Pre-release defect limit test passes |
| 10 | APP-18 backstop: no shared owner/output state or arbitrary-interruption promise | VERIFIED (human) | UAT item 1 |
| 11 | DX-26 backstop: surface and diagnostics promise nothing about interruption or shared stdout | VERIFIED (human) | UAT item 2; diagnostic and surface text unchanged since |
| 12 | DX-27 backstop: guide implies no transactional stdout, timing, cleanup or two-host evidence | VERIFIED (human) | UAT item 3. The one guide sentence changed since adds a limit and promises nothing new |

**Score:** 12/12 truths pass, one of them by override (0 present, behavior-unverified).

### Accepted Limits

The override is unchanged. It covers the limits listed under "Accepted Unit-route diagnostic limits" in `deferred-items.md`.

szTheory separately accepted these on 2026-12-14 ("Accepted limits, 2026-12-14 (pre-freeze review)" in `deferred-items.md`), with no code change planned in M008:

- `write_u64(stats.lines)` reports "expected `)`"; a write in a `U64` entry, and in an entry returning `ScanStats`, report "expected `}`".
- Native `longest_line` does not check its implicit `U64` output write and can exit 0 after stdout refused the bytes, where the interpreter exits 3. Follow-up belongs to the next milestone.
- With `--evidence=events`, a missing input exits 125, not 65.

The refusal and native-output behaviour was reproduced in the previous pass; the code behind it has not changed.

### Prohibitions

| Prohibition | Status | Evidence |
|---|---|---|
| No POSIX, Unicode or locale compatibility claim | Satisfied (human, UAT 4) | Guide disclaimer test passes |
| No claim of destructor execution on every terminal defect | Satisfied (human, UAT 5) | The changed guide sentence makes no such claim |

### Required Artifacts

`verify.artifacts` passes every declared artifact: 41-01 11/11, 41-02 8/8, 41-03 6/6, 41-04 6/6, 41-05 4/4.

### Key Link Verification

`verify.key-links` reports 0 verified for every plan. The declared `from` and `to` values are mostly descriptions rather than file paths, so the links were judged by tests.

| From | To | Status | Evidence |
|---|---|---|---|
| `examples/longest_line/wc.schway` | `examples/longest_line/lib/scan.schway` | WIRED | Import and `scan(view)` call; shared-identity test |
| Checker | Core, origin, path, interpreter and C validators | WIRED | Forged-fact controls |
| Generated owner release | Explicit output helpers and CLI | WIRED | Cleanup and outcome tests |
| Checker messages | Surface witness `expected_hint` rows | WIRED | Witness tests pass |
| Guide commands | Both public engines | WIRED | Clean-checkout guide test |
| Native capture | `app run` evidence report | WIRED | Complete capture for `wc` at c39e65e3 |

### Data-Flow Trace (Level 4)

The path argument is read into the owner, the view exposes its bytes, `scan` computes all fields, and `wc` projects and writes them. Status: FLOWING.

### Behavioral Spot-Checks

All runs used `GOCACHE=/tmp/ai-lang-verification-gocache`.

| Behavior | Command | Result | Status |
|---|---|---|---|
| All Phase 41 tests in the ten packages that have them | `go test -count=1 -run Phase41 ./cmd/schway ./internal/compiler/cgen ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/interp ./internal/compiler/native ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/session ./internal/compiler/surfacemanifest` | 445 pass, 0 fail, 0 skip | PASS |
| Application return-event shape | `go test -count=1 -run TestPhase27ApplicationReturnShapeCoupling ./internal/compiler/native` | pass | PASS |
| Execution contract refusals | `go test -count=1 -run TestValidateExecution ./internal/compiler/native` | pass | PASS |
| Formatter | `go test -count=1 -run Format ./internal/compiler/syntax` | pass | PASS |
| Session prechange pins | `go test -count=1 -run 'Phase30\|Phase35' ./internal/compiler/session` | pass | PASS |
| `wc` with evidence capture | `schway app run ARTIFACT --report REPORT --evidence=events -- INPUT` | complete, exit 0 | PASS |

All rows were rerun at c39e65e3, after the history rewrite. No full suite, whole-package sweep or race run was made.

### Probe Execution

No `probe-*.sh` scripts are declared or present.

### Requirements Coverage

| Requirement | Source plan | Status | Evidence |
|---|---|---|---|
| APP-18 | 41-01 to 41-04 | SATISFIED | Truths 3, 5 to 8 |
| APP-19 | 41-01, 41-03, 41-04 | SATISFIED | Truths 1 and 2 |
| APP-20 | 41-01 to 41-04 | SATISFIED | Truth 3 |
| DX-26 | 41-04, 41-05 | SATISFIED (override) | Surface satisfied; weak messages accepted |
| DX-27 | 41-04 | SATISFIED | Truth 4 guide evidence |

No requirement is orphaned.

### Anti-Patterns Found

No TBD, FIXME or XXX markers in the files changed since the previous report. No row below blocks.

| File | Pattern | Severity | Impact |
|---|---|---|---|
| `internal/compiler/check/check.go`, `internal/compiler/syntax/parser.go`, `internal/compiler/cgen/cgen_program.go` | Three weak refusals and the unchecked `longest_line` write | Info | Accepted by szTheory, 2026-12-14 |
| `internal/compiler/native/native_app.go` | Missing input with `--evidence=events` exits 125 | Info | Accepted by szTheory, 2026-12-14 |
| `internal/compiler/native/native.go` | No pairing of callee return with `function.called`; `function.failed` allowed under a `returned` outcome | Info | A forged capture of these shapes decodes; execution and output are unaffected |

### Human Verification Required

None. The five claim reviews in 41-UAT.md and the limits above are accepted.

### Gaps Summary

No gaps and no open human decision.

---

_Verified: 2026-12-14T23:58:57Z_
_Verifier: Claude (gsd-verifier)_
