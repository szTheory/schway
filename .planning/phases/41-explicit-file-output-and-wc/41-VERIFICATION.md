---
phase: 41-explicit-file-output-and-wc
verified: 2026-12-14T19:46:33Z
status: gaps_found
score: 11/12 must-haves verified
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md", ".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md", ".planning/phases/41-explicit-file-output-and-wc/41-UAT.md", ".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json", "README.md", "cmd/schway/main.go", "cmd/schway/main_phase32_routes_test.go", "cmd/schway/main_phase41_claims_test.go", "cmd/schway/main_phase41_diagnostics_test.go", "cmd/schway/main_phase41_discovery_test.go", "cmd/schway/main_phase41_guide_test.go", "cmd/schway/main_phase41_wc_test.go", "examples/longest_line/README.md", "examples/longest_line/adapter.c", "examples/longest_line/adapter.h", "examples/longest_line/file_bytes.bindings.json", "examples/longest_line/lib/longest_line.schway", "examples/longest_line/lib/scan.schway", "examples/longest_line/longest_line.schway", "examples/longest_line/wc.schway", "internal/compiler/cgen/cgen.go", "internal/compiler/cgen/cgen_exit_literals_test.go", "internal/compiler/cgen/cgen_phase40_product_test.go", "internal/compiler/cgen/cgen_phase41_output_test.go", "internal/compiler/cgen/cgen_phase41_unit_internal_test.go", "internal/compiler/cgen/cgen_program.go", "internal/compiler/cgen/export_test.go", "internal/compiler/cgen/product_admission.go", "internal/compiler/check/check.go", "internal/compiler/check/check_phase41_unit_internal_test.go", "internal/compiler/core/core_convention_absence_test.go", "internal/compiler/corevalidate/corevalidate.go", "internal/compiler/corevalidate/corevalidate_phase40_product_test.go", "internal/compiler/corevalidate/corevalidate_phase40_uninitialized_internal_test.go", "internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go", "internal/compiler/corevalidate/export_test.go", "internal/compiler/interp/export_test.go", "internal/compiler/interp/interp.go", "internal/compiler/interp/interp_phase40_owner_controls_internal_test.go", "internal/compiler/interp/interp_phase41_output_test.go", "internal/compiler/interp/interp_phase41_unit_internal_test.go", "internal/compiler/interp/product_admission.go", "internal/compiler/native/native_phase41_unit_test.go", "internal/compiler/originvalidate/export_test.go", "internal/compiler/originvalidate/originvalidate.go", "internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go", "internal/compiler/pathoracle/export_test.go", "internal/compiler/pathoracle/pathoracle.go", "internal/compiler/pathoracle/pathoracle_phase40_product_test.go", "internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go", "internal/compiler/session/session.go", "internal/compiler/session/session_phase272_identity_test.go", "internal/compiler/session/session_phase28_manifest_test.go", "internal/compiler/session/session_phase30_prechange_test.go", "internal/compiler/session/session_phase34_prechange_test.go", "internal/compiler/session/session_phase34_surface_test.go", "internal/compiler/session/session_phase35_admission_mutation_test.go", "internal/compiler/session/session_phase35_prechange_test.go", "internal/compiler/session/session_phase36_prechange_test.go", "internal/compiler/session/session_phase36_surface_test.go", "internal/compiler/session/session_phase39_longest_line_test.go", "internal/compiler/session/session_phase40_fixture_ledger_test.go", "internal/compiler/session/session_phase40_product_test.go", "internal/compiler/session/session_phase41_fixture_ledger_test.go", "internal/compiler/session/session_phase41_identity_test.go", "internal/compiler/session/session_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest.go", "internal/compiler/surfacemanifest/manifest_phase40_product_test.go", "internal/compiler/surfacemanifest/manifest_phase41_unit_test.go", "internal/compiler/surfacemanifest/manifest_test.go", "internal/compiler/syntax/parser.go", "internal/compiler/testsupport/testsupport.go", "internal/compiler/testsupport/testsupport_internal_test.go", "scripts/phase41-receipt-validator.js", "scripts/verify-phase41.sh", "testdata/phase16/public-emitter-consumers.json", "testdata/phase40/surface-census.json", "testdata/phase40/surface-witnesses.json", "testdata/phase41/diagnostic-examples.md", "testdata/phase41/new-fixture-ledger.json", "testdata/phase41/required-subjects.json", "testdata/phase41/surface-witnesses.json"]
covered_digest: "v4:sha256:ed7cb618b154bcfb989ea1dea2a193889493fc0f624bd54ac57825ec44907e7d"
behavior_unverified: 0
overrides_applied: 0
gaps:
  - truth: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    status: partial
    reason: "The installed surface is accurate, but several refused Unit-route neighbors get diagnostics that are unlocated, misleading, or name no route rule or correction. A consumer defined in the entry module is refused with core.file_bytes_owner_lifecycle at [0:0] and only a function ID. Writes with no projection report type.scalar_signature. An extra scalar call reports 'each declared U64 product field must be projected once', although a subset of fields is accepted. A value tail, an owner result, output before release and a post-release view each report only the parser message expected rbrace. 41-UAT.md lists the first three as still open; no override accepts them."
    artifacts:
      - path: "internal/compiler/corevalidate/corevalidate.go"
        issue: "core.file_bytes_owner_lifecycle is the only refusal for a local consumer function; the checker does not refuse it with a source span (same output from the pre-phase compiler at a53777e6 for the U64 form, so the code path is inherited)"
      - path: "internal/compiler/check/check.go"
        issue: "projection-count message is reused for the extra-scalar-call case; a Unit entry with writes and no projection falls through to the scalar CFG signature refusal"
      - path: "internal/compiler/syntax/parser.go"
        issue: "a non-write statement or tail after the first write is refused as expected rbrace with no Unit-route guidance"
      - path: "testdata/phase41/surface-witnesses.json"
        issue: "freezes the local-scan and extra-scalar-call diagnostics as expected output; a fix must update them"
    missing:
      - "A located checker diagnostic for a consumer that is not an imported function, naming the import requirement"
      - "A Unit-route diagnostic for an entry that writes without projecting"
      - "A message for extra entry calls that states the rule actually enforced"
      - "Route-naming guidance for statements or tails after the first write, or an accepted override for the parser message"
human_accepted_items:
  - source: 41-UAT.md
    items: "APP-18, DX-26 and DX-27 concurrency backstops; POSIX/Unicode/locale and abort-like cleanup prohibitions"
    accepted_by: "user"
    accepted_at: "2026-12-14"
---

# Phase 41: Explicit file output and wc Verification Report

**Phase Goal:** A developer can run `wc PATH` with exact three-field byte semantics using the same scan as `longest_line`, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Verified:** 2026-12-14T19:46:33Z
**Status:** gaps_found
**Re-verification:** No. The 2026-10-20 report had no `gaps:` section, so this is a full pass that replaces it.

## Goal Achievement

The runnable goal is achieved. `wc` works on both engines, shares one scan with `longest_line`, and prints only its explicit writes. One roadmap criterion is only partly met: the diagnostics half of SC4 (requirement DX-26). The old report passed that row without trying refused neighbors outside the tested diagnostic table.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | SC1: `wc PATH` prints exactly LINES WORDS BYTES plus LF with the stated byte rules on both engines; wrong-semantics controls fail | VERIFIED | `TestPhase41WCIndependentByteAnswers` and `TestPhase41WCReachedMutationControls` pass. An extra probe of 65 inputs (all 256 bytes, 65,536-byte cases, random delimiter mixes) on interpreter and native gave 130/130 matches against an independent Python count. |
| 2 | SC2: both utilities import the same `scan` and consume its `ScanStats` | VERIFIED | Both entries import `lib.scan`; `TestPhase41WCSharedScanIdentity` passes. |
| 3 | SC3: only explicit writes, exact file/write/cap outcomes, effects once, owner released once | VERIFIED | `TestPhase41UnitFilePublicOutcomes`, `TestPhase41GeneratedCWriteAndFlushFailures`, `TestPhase41UnitFilePhysicalCleanup`, `TestPhase41UnitFileBrokenPipeOutcomes` and the interpreter sink controls pass. Probe: 65,537 bytes gives status 65, empty stdout, `FileError.FileTooLarge` on both engines; a missing file gives `FileError.FileUnavailable`. |
| 4 | SC4: installed surface and actionable diagnostics identify the Unit route and refused neighbors, U64 behavior intact, clean-checkout guide runs | FAILED (partial) | Surface, U64 behavior and guide verified (`TestPhase41InstalledUnitSurface`, `TestPhase41WCCleanCheckoutGuide`). Diagnostics are not accurate or located for several neighbors; see Gaps Summary. |
| 5 | A renamed product and field layout runs through the same route | VERIFIED | `TestPhase41UnitGenericRouteTracer` passes. |
| 6 | Six consumers each reject forged Unit, product, projection, owner, view and release facts | VERIFIED | The six peer-local control roots pass. |
| 7 | Reachable pre-release helper closure refuses hidden output and owner effects | VERIFIED | Hidden direct, transitive, resource and untaken-branch subtests pass. |
| 8 | Traversal, writes, projections and malformed cells are charged before work | VERIFIED | Exact-limit and over-limit subtests pass in the same roots. |
| 9 | The inherited pre-release checked-defect exception is exposed | VERIFIED | `TestPhase41PreReleaseDefectLimit` passes. |
| 10 | APP-18 backstop: no shared owner/output state or arbitrary-interruption promise | VERIFIED (human) | UAT item 1. Re-checked: no thread, lock, atomic or signal primitive was added to non-test code since a53777e6. |
| 11 | DX-26 backstop: surface and diagnostics promise nothing about interruption or shared stdout | VERIFIED (human) | UAT item 2. Cited surface and diagnostic tests still pass. |
| 12 | DX-27 backstop: guide implies no transactional stdout, timing, cleanup or two-host evidence | VERIFIED (human) | UAT item 3. Guide text still carries the disclaimers; guide test passes. |

**Score:** 11/12 truths verified (0 present, behavior-unverified).

### Prohibitions

| Prohibition | Status | Evidence |
|---|---|---|
| No POSIX, Unicode or locale compatibility claim | Satisfied (human, UAT 4) | Disclaimer present in the guide and pinned by `TestPhase41WCCompatibilityDisclaimer`. UAT 4 mentions an armed control; ac8df308 removed it because it could not fail. The pin itself remains. |
| No claim of destructor execution on every terminal defect | Satisfied (human, UAT 5) | Guide and diagnostic examples state the exception; `TestPhase41PreReleaseDefectLimit` passes. |

### Required Artifacts

`verify.artifacts` passes every declared artifact: 41-01 11/11, 41-02 8/8, 41-03 6/6, 41-04 6/6. Wiring is shown by the tests above.

### Key Link Verification

| From | To | Status | Evidence |
|---|---|---|---|
| `examples/longest_line/wc.schway` | `examples/longest_line/lib/scan.schway` | WIRED | Import and `scan(view)` call; shared-identity test |
| Checker | Core, origin, path, interpreter and C validators | WIRED | Peer-local forged-fact controls |
| Generated owner release | Explicit output helpers and CLI | WIRED | Physical cleanup and outcome tests |
| Installed surface JSON | Checker admission | WIRED | Surface and witness tests; manifest states the imported-consumer requirement |
| Guide commands | Both public engines | WIRED | Clean-checkout guide test |

### Data-Flow Trace (Level 4)

The file path argument is read into the owner, the view exposes its bytes, `scan` computes all fields, and `wc` projects and writes them. Status: FLOWING (probe outputs vary correctly with input).

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|---|---|---|---|
| All Phase 41 roots in 10 packages | focused run selecting the Phase 41 root names | 430 pass events, 0 fail, 0 skip | PASS |
| Surface witnesses and manifest | focused Phase 34/36 surface roots in session | pass | PASS |
| Guard tests sensitive to drift | focused emitter inventory, route audit, groundedness, lifecycle and ledger roots | pass | PASS |
| `wc` semantics probe | built CLI and native app | 130/130 match | PASS |
| Refused neighbors | `schway check` on each Phase 41 refusal witness | all refused; diagnostic quality varies | FAIL (diagnostics) |

No full suite, whole-package sweep or race run was made here. The caller reports the full non-race suite passed at 90c43d62; only tests, test data, testsupport and the review file changed afterwards.

### Probe Execution

No `probe-*.sh` scripts are declared or present.

### Repair Review Disposition (41-REPAIR-REVIEW.md)

| Item | Claim | Result |
|---|---|---|
| WR-01 | Five grammar refusals pin the refused line; boundary says they are not ownership proofs | True. All five carry `expected_line`, and the witness checker compares it. |
| WR-02 | Removing either CFG check fails its own subtest | True. Reproduced with a Go build overlay that disabled each check in turn; only the matching subtest failed. |
| WR-03 | `RunBounded` sets `WaitDelay`, keeps the command error on overflow, no typed timeout | True. `TestRunBoundedFailures` passes. |
| IN-01, IN-03 | Fixed | True. |
| IN-02 | Noted in the witness boundary | True. |
| IN-04 | Left open; class names predate | True. The class name dates from Phase 16. |

The `cgen.go` change in the repair range is behavior-preserving on inspection.

### Requirements Coverage

| Requirement | Source plan | Status | Evidence |
|---|---|---|---|
| APP-18 | 41-01 to 41-04 | SATISFIED | Truths 3, 5 to 8 |
| APP-19 | 41-01, 41-03, 41-04 | SATISFIED | Truths 1 and 2 |
| APP-20 | 41-01 to 41-04 | SATISFIED | Truth 3 |
| DX-26 | 41-04 | BLOCKED (partial) | Surface satisfied; "locatable diagnostics" not met for some neighbors |
| DX-27 | 41-04 | SATISFIED | Truth 4 guide evidence |

The plan requirement union is exactly these five IDs, each mapped once to Phase 41 in REQUIREMENTS.md. None is orphaned. REQUIREMENTS.md marks DX-26 complete, which is ahead of this finding.

### Anti-Patterns Found

No TBD, FIXME or XXX debt markers in the changed non-planning files.

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| `internal/compiler/check/check.go` | n/a | `write_u64(7)` refused as "permits only explicit writes after release" | Info | Message does not say the operand must be a bound local |
| `internal/compiler/check/check.go` | n/a | Assigning to an immutable `let` reports the projection message | Info | Misleading; listed as open in 41-UAT.md |

### Human Verification Required

None outstanding. The five claim reviews were accepted in 41-UAT.md.

### Gaps Summary

One gap, confined to diagnostics. Every probed neighbor is refused, so this is not a safety or behavior failure, and no later phase covers it (Phase 42 is evidence only). The sharpest case is defining `scan` in the entry file, a natural thing to try, which gives `core.file_bytes_owner_lifecycle [0:0]` with no source line.

If the developer prefers to ship with these diagnostics, add to the frontmatter:

```yaml
overrides:
  - must_have: "The installed surface and actionable diagnostics accurately identify the newly admitted Unit route and refused neighbors (roadmap SC4, DX-26)"
    reason: "All neighbors are refused; the remaining diagnostic quality work is tracked separately"
    accepted_by: "{name}"
    accepted_at: "{ISO timestamp}"
```

---

_Verified: 2026-12-14T19:46:33Z_
_Verifier: Claude (gsd-verifier)_
