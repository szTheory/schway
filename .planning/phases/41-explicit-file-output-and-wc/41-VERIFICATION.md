---
phase: 41-explicit-file-output-and-wc
verified: 2026-12-14T20:30:41Z
status: gaps_found
score: 11/12 must-haves verified
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-05-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-UAT.md", ".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json", "README.md", "cmd/schway/main.go", "cmd/schway/main_phase32_routes_test.go", "cmd/schway/main_phase41_claims_test.go", "cmd/schway/main_phase41_diagnostics_test.go", "cmd/schway/main_phase41_discovery_test.go", "cmd/schway/main_phase41_guide_test.go", "cmd/schway/main_phase41_wc_test.go", "examples/longest_line/README.md", "examples/longest_line/adapter.c", "examples/longest_line/adapter.h", "examples/longest_line/file_bytes.bindings.json", "examples/longest_line/lib/longest_line.schway", "examples/longest_line/lib/scan.schway", "examples/longest_line/longest_line.schway", "examples/longest_line/wc.schway", "internal/compiler/cgen/cgen.go", "internal/compiler/cgen/cgen_exit_literals_test.go", "internal/compiler/cgen/cgen_phase40_product_test.go", "internal/compiler/cgen/cgen_phase41_output_test.go", "internal/compiler/cgen/cgen_phase41_unit_internal_test.go", "internal/compiler/cgen/cgen_program.go", "internal/compiler/cgen/export_test.go", "internal/compiler/cgen/product_admission.go", "internal/compiler/check/check.go", "internal/compiler/check/check_phase41_unit_internal_test.go", "internal/compiler/core/core_convention_absence_test.go", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/corevalidate/corevalidate_phase40_product_test.go", "internal/compiler/corevalidate/corevalidate_phase40_uninitialized_internal_test.go", "internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go", "internal/compiler/corevalidate/export_test.go", "internal/compiler/interp/export_test.go", "internal/compiler/interp/interp.go", "internal/compiler/interp/interp_phase40_owner_controls_internal_test.go", "internal/compiler/interp/interp_phase41_output_test.go", "internal/compiler/interp/interp_phase41_unit_internal_test.go", "internal/compiler/interp/product_admission.go", "internal/compiler/native/native_phase41_unit_test.go", "internal/compiler/originvalidate/export_test.go", "internal/compiler/originvalidate/originvalidate.go", "internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go", "internal/compiler/pathoracle/export_test.go", "internal/compiler/pathoracle/pathoracle.go", "internal/compiler/pathoracle/pathoracle_phase40_product_test.go", "internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go", "internal/compiler/session/session.go", "internal/compiler/session/session_phase272_identity_test.go", "internal/compiler/session/session_phase28_manifest_test.go", "internal/compiler/session/session_phase30_prechange_test.go", "internal/compiler/session/session_phase34_prechange_test.go", "internal/compiler/session/session_phase34_surface_test.go", "internal/compiler/session/session_phase35_admission_mutation_test.go", "internal/compiler/session/session_phase35_prechange_test.go", "internal/compiler/session/session_phase36_prechange_test.go", "internal/compiler/session/session_phase36_surface_test.go", "internal/compiler/session/session_phase39_longest_line_test.go", "internal/compiler/session/session_phase40_fixture_ledger_test.go", "internal/compiler/session/session_phase40_product_test.go", "internal/compiler/session/session_phase41_fixture_ledger_test.go", "internal/compiler/session/session_phase41_identity_test.go", "internal/compiler/session/session_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest.go", "internal/compiler/surfacemanifest/manifest_phase40_product_test.go", "internal/compiler/surfacemanifest/manifest_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest_test.go", "internal/compiler/syntax/parser.go", "internal/compiler/testsupport/testsupport.go", "internal/compiler/testsupport/testsupport_internal_test.go", "scripts/phase41-receipt-validator.js", "scripts/verify-phase41.sh", "testdata/phase16/public-emitter-consumers.json", "testdata/phase40/surface-census.json", "testdata/phase40/surface-witnesses.json", "testdata/phase41/diagnostic-examples.md", "testdata/phase41/new-fixture-ledger.json", "testdata/phase41/required-subjects.json", "testdata/phase41/surface-witnesses.json"]
covered_digest: "v4:sha256:9a544963aad720e22db672d4085132dde74b1fa4d4722d5de10b984a1405b0b2"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: gaps_found
  previous_score: 11/12
  gaps_closed:
    - "A consumer whose record is declared in the entry module is refused with a located checker diagnostic on both routes"
    - "A Unit entry that writes without projecting gets a located Unit-route diagnostic whose advice works"
    - "Extra calls after the consumer call state the rule the checker enforces"
    - "A statement or value tail after the first write gets route-naming guidance"
  gaps_remaining:
    - "An entry if or while placed before the last projection is reported on a valid projection line (same roadmap SC4 truth; not listed in the previous report)"
  regressions: []
gaps:
  - truth: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    status: partial
    reason: "The installed surface is accurate and the four neighbors named in the previous report are fixed. Entry loops and branches, which D-03 and the installed surface list as refused, are diagnosed correctly only after the last projection. Placed anywhere between acquire and the last projection, they produce syntax.expected_linear_result 'expected identifier' at the dot of a later, valid projection line. It does not name the if or while, the route or any correction. Same output from the compiler at 31b9c58a, so this predates plan 41-05."
    artifacts:
      - path: "internal/compiler/syntax/parser.go"
        issue: "an entry-level if or while before the projections makes a following `let x = stats.field` unparseable, so the checker's control-flow refusal is never reached"
      - path: "cmd/schway/main_phase41_diagnostics_test.go"
        issue: "entry-loop and entry-branch cases place the construct only after the projections"
    missing:
      - "A diagnostic located at the entry-level if or while, naming the Unit route rule, for every position in the entry body"
      - "A test that places the loop and the branch before the consumer call and between two projections"
human_accepted_items:
  - source: 41-UAT.md
    items: "APP-18, DX-26 and DX-27 concurrency backstops; POSIX/Unicode/locale and abort-like cleanup prohibitions"
    accepted_by: "user"
    accepted_at: "2026-12-14"
---

# Phase 41: Explicit file output and wc Verification Report

**Phase Goal:** A developer can run `wc PATH` with exact three-field byte semantics using the same scan as `longest_line`, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Verified:** 2026-12-14T20:30:41Z
**Status:** gaps_found
**Re-verification:** Yes, after gap-closure plan 41-05 and the review fixes in bea0d448.

## Goal Achievement

The runnable goal is achieved and unchanged. Plan 41-05 closed everything the previous report listed. Probing further neighbors found one more refused shape with a wrong diagnostic location, so roadmap SC4 (DX-26) is still only partly met.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | SC1: `wc PATH` prints exactly LINES WORDS BYTES plus LF with the stated byte rules on both engines; wrong-semantics controls fail | VERIFIED | Phase 41 byte-answer and mutation-control tests pass. One fresh input gave the expected `3 7 30` on interpreter, native and app run. |
| 2 | SC2: both utilities import the same `scan` and consume its `ScanStats` | VERIFIED | Both entries import `lib.scan`; shared-identity test passes; examples unchanged since 31b9c58a. |
| 3 | SC3: only explicit writes, exact file/write/cap outcomes, effects once, owner released once | VERIFIED | Outcome, write-failure, cleanup and broken-pipe tests pass. |
| 4 | SC4: installed surface and actionable diagnostics identify the Unit route and refused neighbors, U64 behavior intact, clean-checkout guide runs | FAILED (partial) | Surface, U64 behavior and guide verified. Entry loop or branch before the projections is misreported; see Gaps Summary. |
| 5 | A renamed product and field layout runs through the same route | VERIFIED | Generic route tracer test passes. |
| 6 | Six consumers each reject forged Unit, product, projection, owner, view and release facts | VERIFIED | Peer-local control tests pass. |
| 7 | Reachable pre-release helper closure refuses hidden output and owner effects | VERIFIED | Hidden direct, transitive, resource and untaken-branch tests pass. |
| 8 | Traversal, writes, projections and malformed cells are charged before work | VERIFIED | Exact-limit and over-limit tests pass. |
| 9 | The inherited pre-release checked-defect exception is exposed | VERIFIED | Pre-release defect limit test passes. |
| 10 | APP-18 backstop: no shared owner/output state or arbitrary-interruption promise | VERIFIED (human) | UAT item 1. Plan 41-05 changed only diagnostic and surface text paths. |
| 11 | DX-26 backstop: surface and diagnostics promise nothing about interruption or shared stdout | VERIFIED (human) | UAT item 2. The new messages make no such promise. |
| 12 | DX-27 backstop: guide implies no transactional stdout, timing, cleanup or two-host evidence | VERIFIED (human) | UAT item 3. Guide unchanged; guide test passes. |

**Score:** 11/12 truths verified (0 present, behavior-unverified).

### Previous Gap: Closure Check

Probed with CLIs built from 31b9c58a and from bea0d448 into a temporary directory, mutating copies of `examples/longest_line`.

| Neighbor | New diagnostic | Advice applied | Result |
|---|---|---|---|
| Record declared in the entry module, Unit and U64 | `check.file_bytes_owner_product_route` at the consumer call (was `[0:0]`) | Import the record from a library | Checks. Closed |
| Writes with no projection, or no consumer call | `check.file_bytes_owner_product_projection` at the first write | Add the call and `let n = result.field` | Checks. Closed |
| Extra call after a projection | Same code, at the call; wording is true | Remove the call | Checks. Closed |
| Extra call between the consumer call and the first projection | `check.file_bytes_owner_shape_unsupported`, Unit-route wording, spans the whole body | Remove the call | Checks. Closed (coarse span) |
| Value or owner tail, post-release view, loop, branch or call, projection after a write | `syntax.expected_rbrace` with route guidance, on the offending token, one diagnostic | Move projections up or remove the text | Checks. Closed |
| Write between view and the consumer call | Same guidance | Move the write down | Checks. Closed |
| Write before acquire, or between acquire and view | Same guidance | Advice names only the call and projections | Incomplete, see warnings |
| Missing entry brace before a declaration | Plain brace message | n/a | Correct (review WR-01 fixed) |

Review warnings WR-01 to WR-05 in 41-05-REVIEW.md are fixed in the code; no "imported product call" or "imported scan" wording remains.

### Admission and Compiled Output (against 31b9c58a)

| Check | Result |
|---|---|
| `check`, core interface and debug map on 173 tracked `.schway` files | No exit-status drift. Accepted outputs byte-identical (97, 101 and 105 accepted). Diagnostics on refused files unchanged |
| 121 sources embedded in surface witnesses, `check` | No exit-status drift |
| All neighbor probes | Same accept or refuse decision from both compilers |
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
| Refused neighbors | `schway check` on mutated copies | all refused; one misreported class | FAIL (diagnostics) |

No full suite, whole-package sweep or race run was made.

### Probe Execution

No `probe-*.sh` scripts are declared or present.

### Requirements Coverage

| Requirement | Source plan | Status | Evidence |
|---|---|---|---|
| APP-18 | 41-01 to 41-04 | SATISFIED | Truths 3, 5 to 8 |
| APP-19 | 41-01, 41-03, 41-04 | SATISFIED | Truths 1 and 2 |
| APP-20 | 41-01 to 41-04 | SATISFIED | Truth 3 |
| DX-26 | 41-04, 41-05 | BLOCKED (partial) | Surface satisfied; entry loop or branch is not locatably diagnosed at most positions |
| DX-27 | 41-04 | SATISFIED | Truth 4 guide evidence |

No requirement is orphaned. REQUIREMENTS.md marks DX-26 complete, which is ahead of this finding.

### Anti-Patterns Found

No TBD, FIXME or XXX debt markers in the changed non-planning files. Every row below is a refusal whose accept or refuse decision is correct.

| File | Pattern | Severity | Impact |
|---|---|---|---|
| `internal/compiler/syntax/parser.go` | A write before acquire or between acquire and view gets "keep the consumer call and projections above it, remove the rest" | Warning | True rule, but followed literally it drops acquire and view. It should say the whole acquire, view, call and projection prefix |
| `internal/compiler/check/check.go` | A Unit entry with no projection and no write is told the route "returns that U64 result" | Warning | Wrong route for a Unit entry |
| `internal/compiler/check/check.go` | A `main` returning FileBytes or ByteView gets the U64 product route message | Warning | Does not mention the authority-bearing result |
| `internal/compiler/check/check.go` | A stray `let` before acquire is reported at the path parameter with record-construction advice | Warning | Mislocated and unrelated advice; also occurs on the U64 route |
| `internal/compiler/check/check.go` | `write_u64(7)` refused as "permits only explicit writes after release" | Info | Does not say the operand must be a bound local |
| `internal/compiler/check/check.go` | Assigning to an immutable `let` reports the projection message | Info | Listed as open in 41-UAT.md |
| `internal/` | `gofmt -l` lists eight files | Info | Predates 31b9c58a; recorded in deferred-items.md |

### Advisory (New Scope, Unevidenced)

None.

### Human Verification Required

None outstanding. The five claim reviews were accepted in 41-UAT.md.

### Gaps Summary

One gap, confined to diagnostics. Every probed neighbor is refused, so this is not a safety or behavior failure, and no later phase covers it (Phase 42 is evidence only).

To reproduce, insert this into a copy of `examples/longest_line/wc.schway` (with its `lib` directory) between `let lines = stats.lines` and `let words = stats.words`, then run `schway check`:

```
  if lines < 1 {
    write_newline()
  } else {
    write_text("x")
  }
```

The output is `syntax.expected_linear_result`, "expected `identifier`", with the caret on the dot in `let words = stats.words`. A `while` behaves the same way, as does either construct anywhere between acquire and the first projection. After the last projection the diagnostic is correct: "the Unit file route does not admit entry-level if control flow".

If the developer prefers to ship with this, add to the frontmatter:

```yaml
overrides:
  - must_have: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    reason: "All neighbors are refused; the remaining diagnostic quality work is tracked separately"
    accepted_by: "{name}"
    accepted_at: "{ISO timestamp}"
```

---

_Verified: 2026-12-14T20:30:41Z_
_Verifier: Claude (gsd-verifier)_
