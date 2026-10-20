---
phase: 41-explicit-file-output-and-wc
verified: 2026-10-20T22:24:04Z
status: human_needed
score: "9/12 deduplicated truth groups verified"
covered_files: [".planning/phases/41-explicit-file-output-and-wc/41-01-PLAN.md",".planning/phases/41-explicit-file-output-and-wc/41-01-SUMMARY.md",".planning/phases/41-explicit-file-output-and-wc/41-02-PLAN.md",".planning/phases/41-explicit-file-output-and-wc/41-02-SUMMARY.md",".planning/phases/41-explicit-file-output-and-wc/41-03-PLAN.md",".planning/phases/41-explicit-file-output-and-wc/41-03-SUMMARY.md",".planning/phases/41-explicit-file-output-and-wc/41-04-PLAN.md",".planning/phases/41-explicit-file-output-and-wc/41-04-SUMMARY.md",".planning/phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json","cmd/schway/main.go","cmd/schway/main_phase37_file_run_test.go","cmd/schway/main_phase39_longest_line_test.go","cmd/schway/main_phase40_longest_line_test.go","cmd/schway/main_phase41_diagnostics_test.go","cmd/schway/main_phase41_discovery_test.go","cmd/schway/main_phase41_guide_test.go","cmd/schway/main_phase41_wc_test.go","examples/longest_line/README.md","examples/longest_line/adapter.c","examples/longest_line/adapter.h","examples/longest_line/file_bytes.bindings.json","examples/longest_line/lib/longest_line.schway","examples/longest_line/lib/scan.schway","examples/longest_line/longest_line.schway","examples/longest_line/wc.schway","internal/compiler/cgen/cgen.go","internal/compiler/cgen/cgen_phase40_product_test.go","internal/compiler/cgen/cgen_phase41_output_test.go","internal/compiler/cgen/cgen_phase41_unit_internal_test.go","internal/compiler/cgen/cgen_program.go","internal/compiler/cgen/export_test.go","internal/compiler/cgen/product_admission.go","internal/compiler/check/check.go","internal/compiler/check/check_phase41_unit_internal_test.go","internal/compiler/check/scalar.go","internal/compiler/corevalidate/corevalidate.go","internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go","internal/compiler/corevalidate/export_test.go","internal/compiler/interp/export_test.go","internal/compiler/interp/interp.go","internal/compiler/interp/interp_phase40_owner_controls_internal_test.go","internal/compiler/interp/interp_phase41_output_test.go","internal/compiler/interp/interp_phase41_unit_internal_test.go","internal/compiler/interp/product_admission.go","internal/compiler/native/bindings.go","internal/compiler/native/native_app.go","internal/compiler/native/native_phase39_longest_line_test.go","internal/compiler/native/native_phase40_product_test.go","internal/compiler/native/native_phase41_unit_test.go","internal/compiler/native/testdata/phase31_observer.c","internal/compiler/originvalidate/export_test.go","internal/compiler/originvalidate/originvalidate.go","internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go","internal/compiler/pathoracle/export_test.go","internal/compiler/pathoracle/pathoracle.go","internal/compiler/pathoracle/pathoracle_phase40_product_test.go","internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go","internal/compiler/session/session.go","internal/compiler/session/session_file_application.go","internal/compiler/session/session_moduledigests.go","internal/compiler/session/session_phase34_prechange_test.go","internal/compiler/session/session_phase36_prechange_test.go","internal/compiler/session/session_phase40_fixture_ledger_test.go","internal/compiler/session/session_phase40_product_test.go","internal/compiler/session/session_phase41_fixture_ledger_test.go","internal/compiler/session/session_phase41_identity_test.go","internal/compiler/session/session_phase41_unit_test.go","internal/compiler/surfacemanifest/manifest.go","internal/compiler/surfacemanifest/manifest_phase40_product_test.go","internal/compiler/surfacemanifest/manifest_phase41_unit_test.go","internal/compiler/syntax/parser.go","scripts/phase41-receipt-validator.js","scripts/verify-phase41.sh","testdata/phase41/diagnostic-examples.md","testdata/phase41/new-fixture-ledger.json","testdata/phase41/required-subjects.json"]
covered_digest: "v3:sha256:51b81f664a1041638014bd6acb07defbce85560f249bb5576dc80bcb770fa9ae"
behavior_unverified: 0
overrides_applied: 0
decision_coverage:
  honored: 12
  total: 12
  not_honored: []
unverified_noninferable_items:
  - truth: "Edge APP-18/concurrency: review that the finite route adds no shared owner/output state or promise for arbitrary interruption; only D-06/D-07 process cases are claimed."
    status: insufficient_spec
    reason: "No held-out/property test or directly observed evidence proves this non-inferable claim."
  - truth: "Edge DX-26/concurrency: installed discovery/diagnostics must not promise execution guarantees for arbitrary interruption or shared stdout outside the tested process table."
    status: insufficient_spec
    reason: "No held-out/property test or directly observed evidence proves this non-inferable claim."
  - truth: "Edge DX-27/concurrency: guide must not imply transactional stdout, timing equivalence, cleanup on arbitrary interruption, or final two-host evidence from local runs."
    status: insufficient_spec
    reason: "No held-out/property test or directly observed evidence proves this non-inferable claim."
unverified_prohibitions:
  - statement: "MUST NOT present Schway's byte-defined wc profile as POSIX, Unicode or locale compatibility."
    plan_status: unresolved
    verdict: flagged_unverified
    evidence: "README.md lines 17–18 explicitly disclaims POSIX, Unicode and locale wc behavior; no verification descriptor or enforcement metadata is declared."
  - statement: "MUST NOT present the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect."
    plan_status: unresolved
    verdict: flagged_unverified
    evidence: "README.md lines 30–32 explicitly scopes out arbitrary abort-like cleanup; the inherited checked-defect exception has a named control, but no verification descriptor or enforcement metadata is declared."
human_verification:
  - test: "Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases."
    expected: "Record a human decision or an explicit verification specification; keep the backstop unverified unless direct held-out/property evidence is supplied."
    why_human: "This is tagged verification: backstop and is non-inferable from symbol presence. No held-out/property test or direct observation establishes the broad boundary claim."
  - test: "Resolve the DX-26 concurrency backstop by reviewing the installed discovery and diagnostics wording against the tested process table."
    expected: "Confirm the surface does not promise arbitrary-interruption or shared-stdout guarantees outside the observed cases, or preserve the unresolved flag."
    why_human: "The declared backstop is a scope/claim judgment; automated surface controls cover stated forms and exact outputs, not every implication a reader may infer."
  - test: "Resolve the DX-27 concurrency backstop by reviewing the guide's claims about transactional stdout, timing, cleanup and cross-host evidence."
    expected: "Keep the guide limited to the exact tested local contract and record a human decision for the unresolved backstop."
    why_human: "Local receipts cannot infer broad absence of implied guarantees; no held-out claim review or final two-host evidence is in Phase 41 scope."
  - test: "Review the unresolved prohibition against presenting this byte-defined wc profile as POSIX, Unicode or locale compatible."
    expected: "Confirm the current boundary disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow."
    why_human: "The README explicitly disclaims POSIX, Unicode and locale compatibility, but the PLAN prohibition is marked unresolved and has no verification tier/descriptor; it cannot be silently cleared."
  - test: "Review the unresolved prohibition against describing the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect."
    expected: "Confirm the current exception disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow."
    why_human: "The guide and validation scope the exception out, and a named checked-defect control exists, but the PLAN prohibition remains unresolved without verification-tier/descriptor metadata."
---

# Phase 41: Explicit file output and wc Verification Report

**Phase Goal:** A developer can run wc PATH with exact three-field byte semantics using the same scan as longest_line, through a file-backed Unit entry whose stdout consists solely of explicit writes.

**Verified:** 2026-10-20T22:24:04Z
**Status:** human_needed
**Re-verification:** No — no prior Phase 41 verification report existed.

## Goal Achievement

The implementation and its named local behavior are present and pass the current source-bound checks. I merged plan claims that restate or refine a roadmap criterion into that criterion to avoid counting the same observable behavior twice. The five additional 41-02 generic-route/refusal/budget truths remain distinct. The score is 9/12 deduplicated truth groups: the four roadmap criteria and five additional plan truths are verified; three tagged backstops abstain as insufficient_spec. The two unresolved prohibition flags are separate from the truth score and remain human-needed.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | Roadmap SC1: wc prints exactly LINES WORDS BYTES plus LF, without a filename, using LF count, maximal runs outside ASCII bytes 9–13 and 32, and raw byte count. Both public engines match independent expected empty, whitespace, final-word, CRLF, NUL, non-ASCII and maximum-size cases, and reached semantic/field-order mutants disagree with the literal answers. | VERIFIED | examples/longest_line/lib/scan.schway uses byte_len/byte_at and ASCII byte comparisons; TestPhase41WCIndependentByteAnswers has 19 fixed input/answer cases on both engines; TestPhase41WCReachedMutationControls reaches wrong-whitespace, lost-final-word and swapped-field mutants on both engines. Current receipt task 41-03-01 validates 58 passing terminal events. |
| 2 | Roadmap SC2: longest_line and wc import the same ordinary-source scan and consume its ScanStats; no duplicate scan loop replaces it. | VERIFIED | Both tracked entries import lib.scan and call scan(view); longest_line projects longest_line_bytes and wc projects lines/words/bytes. TestPhase41WCSharedScanIdentity and TestPhase41WCReachedMutationControls verify shared module identity, one mutation reaching both consumers, and expected output. |
| 3 | Roadmap SC3: the file-backed Unit route produces only explicit writes, has no implicit Unit serialization/newline, preserves the exact file/write/output-limit results and binding cap, applies effects once, and releases each acquired owner once on admitted success and failures. | VERIFIED | wc.schway is main(PathToken) -> Unit and explicitly writes U64/text/LF. checkFileBytesUnitEntry admits the finite route and supplies generated release before writes; the C emitter has explicit byte/U64 helpers and final flush, and the Go writer checks short count/error. TestPhase41UnitFilePublicOutcomes, TestPhase41GeneratedCWriteAndFlushFailures, TestPhase41UnitFilePhysicalCleanup, TestPhase41UnitFileBrokenPipeOutcomes, and interpreter sink controls check exact tuples, cap/transport precedence, no replay, and physical release-before-output. The D-07 process distinction is observed: direct native default yields raw SIGPIPE; direct inherited-ignore yields EPIPE/exit 3 with the exact diagnostic; Go 1.24 public CLI under default and inherited-ignore launchers exits 141 without an app diagnostic, with a positive child-launcher witness; evidence capture may report wrapper 125/incomplete while retaining raw child SIGPIPE. |
| 4 | Roadmap SC4: the installed surface and actionable diagnostics accurately describe the finite Unit route and refused neighbors while U64 behavior remains intact; the clean-checkout guide executes both utilities with exact output/error examples without tracked-file dirtiness. | VERIFIED | Installed surface and diagnostic controls pass; TestPhase41WCCleanCheckoutGuide executes both utilities on interpreter/native in a clean tracked copy, verifies exact outputs/errors and ignored artifacts, and rejects source/result drift. Current closeout group 41-04-03 has 35 terminal events: 34 under TestPhase41WCCleanCheckoutGuide and 1 legacy Phase37 root. The guide disclaims POSIX/Unicode/locale compatibility, transactional stdout, arbitrary abort-like cleanup and arbitrary-host signal policy. |
| 5 | 41-02 D-03/D-04: a renamed ordinary-source product/field layout runs through the same finite Unit route without wc/ScanStats/metric/order recognition. | VERIFIED | TestPhase41UnitGenericRouteTracer and renamed-fields controls in the independent consumers pass under task 41-02-01 through 41-02-03. |
| 6 | 41-02 D-04/D-09: checker, core, origin, path, interpreter and emitter each reject forged Unit/product/projection/owner/view/release facts using local acceptance, not another peer's result. | VERIFIED | TestPhase41UnitFileOwnerRoute, TestPhase41UnitFileOwnerLifecycle, TestPhase41UnitFileOwnerOriginControls, TestPhase41UnitFileOwnerPaths, TestPhase41UnitFileInterpreterControls and TestPhase41UnitFileEmitterControls each include peer-local forged/refusal controls; all current task receipts validate. |
| 7 | 41-02 D-05/D-09: reachable pre-release helper closure checks catch hidden direct/transitive owner/output effects including untaken branches, while scalar helper loops/branches remain available. | VERIFIED | Each peer's named controls include hidden-direct-write, hidden-transitive-write, hidden-resource-effect and hidden-untaken-branch cases, plus scalar helper preservation cases. Current 41-02 receipts pass. |
| 8 | 41-02 D-04/D-05/D-09: traversal, writes, projections and malformed raw cells are charged before iteration/clone work, with exact-limit and over-limit controls. | VERIFIED | The current peer-local receipt roots exercise closure-work exact/over, projection/write-work exact/over and malformed-before-clone controls across checker, core, origin, path, interpreter and C emitter; task groups 41-02-01/02/03 pass. |
| 9 | 41-02 D-05/D-09: the inherited pre-release checked-defect/no-unwinder exception is reached and exposed; cleanup claims exclude it. | VERIFIED | TestPhase41PreReleaseDefectLimit passes three named subjects; validation, guide and security documents preserve the explicit exception rather than asserting a universal unwinder. |
| 10 | APP-18 backstop: no added shared owner/output state or promise is made for arbitrary interruption beyond D-06/D-07. | UNCERTAIN — insufficient_spec | This plan truth is explicitly tagged verification: backstop. The exact process matrix is tested, but a local test of named cases cannot prove this broader non-inferable absence claim. |
| 11 | DX-26 backstop: installed discovery/diagnostics do not imply arbitrary-interruption or shared-stdout guarantees outside the tested process table. | UNCERTAIN — insufficient_spec | Surface and diagnostics are exercised, but this broad claim-boundary backstop has no held-out/property test or direct observation. |
| 12 | DX-27 backstop: the guide does not imply transactional stdout, timing equivalence, arbitrary-interruption cleanup, or final two-host evidence from local runs. | UNCERTAIN — insufficient_spec | The guide explicitly disclaims these claims; the backstop remains non-inferable without a specified verification descriptor or direct claim-review evidence. |

**Score:** 9/12 deduplicated truth groups verified (3 insufficient_spec abstentions; behavior_unverified: 0).

The 35 non-backstop plan truths were all accounted for: the 30 that refine or repeat the four roadmap criteria are mapped into rows 1–4; the five generic-route, independent-refusal, helper-closure, budget and checked-defect truths are rows 5–9. The three backstops remain rows 10–12. The two Plan 41-04 prohibitions are listed separately below.

Plan-detail ledger for the merged rows: 41-01 has 13 ordinary truths mapped to rows 1–3, covering the shared import and explicit output; generated release after last view and before output; hidden reachable effects and charged traversal; the D-06/D-07 outcome table with legacy U64 behavior retained; zero/one/exact-cap/crossing writes and the 65,535/65,536/65,537 file boundary; empty input, zero-write and absent/NUL path behavior; raw byte semantics; exact U64 decimal and the conservative 18-byte output ceiling; whole-chunk rejection, adjacency and no implicit separator; acquisition failure, no replay, release/output/diagnostic order, checked cap arithmetic, short writes and flush precedence. Its remaining APP-18 concurrency backstop is row 10. 41-03 has 10 ordinary truths merged into rows 1–3: literal byte answers, reached whitespace/final-word/field-order mutants, generated-C and Go transport failures, default/ignored SIGPIPE plus wrapper classification, physical exactly-once release, shared-scan identity/mutation, all six delimiters, empty/final-word/CRLF/NUL/non-ASCII cases, 65,535/65,536/65,537 inputs and exact field order/decimal expectations. 41-04 has seven ordinary truths merged into row 4: truthful installed surface, located actionable diagnostics, executable clean-copy guide, refused neighboring forms, declaration/field coordinates and exact cap, guide boundary examples, independent expected bytes, tracked-source hashes and ignored artifact paths. Its two concurrency backstops are rows 11–12; its two prohibitions remain separately flagged.

### Required Artifacts

| Plan | Declared artifacts | Status | Details |
|---|---|---|---|
| 41-01 | examples/longest_line/wc.schway; internal/compiler/check/check.go; internal/compiler/cgen/cgen.go; cmd/schway/main_phase41_wc_test.go; cmd/schway/main.go; internal/compiler/interp/interp_phase41_output_test.go; internal/compiler/cgen/cgen_phase41_output_test.go; scripts/verify-phase41.sh; testdata/phase41/required-subjects.json; testdata/phase41/new-fixture-ledger.json; internal/compiler/session/session_phase41_fixture_ledger_test.go | VERIFIED 11/11 | GSD artifact query: all exist, substantive, no stub/pattern issues. Runtime links are independently traced below. |
| 41-02 | internal/compiler/session/session_phase41_unit_test.go (two declarations); internal/compiler/check/check_phase41_unit_internal_test.go; internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go; internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go; internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go; internal/compiler/interp/interp_phase41_unit_internal_test.go; internal/compiler/cgen/cgen_phase41_unit_internal_test.go | VERIFIED 8/8 | The session test path is declared twice for distinct helpers and both artifact checks passed. Each peer's named route/refusal tests execute in current receipts. |
| 41-03 | cmd/schway/main_phase41_wc_test.go; internal/compiler/interp/interp_phase41_output_test.go; internal/compiler/cgen/cgen_phase41_output_test.go; internal/compiler/native/native_phase41_unit_test.go; internal/compiler/session/session_phase41_identity_test.go; .planning/phases/41-explicit-file-output-and-wc/evidence/41-local-controls.json | VERIFIED 6/6 | Independent literal oracles, reached mutants, transport faults, physical owner observation, scan identity and the original scoped receipt artifact are present. |
| 41-04 | internal/compiler/surfacemanifest/manifest_phase41_unit_test.go; cmd/schway/main_phase41_discovery_test.go; cmd/schway/main_phase41_diagnostics_test.go; examples/longest_line/README.md; cmd/schway/main_phase41_guide_test.go; testdata/phase41/diagnostic-examples.md | VERIFIED 6/6 | Public surface, actionable examples, clean-checkout guide and drift controls are substantive and exercised. |

**Artifact query total:** 31/31 declared checks pass. One path is repeated in the plan; the query counts both declarations. The query checks existence/substance; the wiring evidence below supplies Level 3.

### Key Link Verification

The SDK path-based link query reports 0/13 because several PLAN endpoints are descriptive phrases rather than repository-relative files. I treated that as a parser limitation, not evidence of disconnection, and traced each link in source and its named receipt-backed test:

| From | To | Via | Status | Evidence |
|---|---|---|---|---|
| examples/longest_line/wc.schway | examples/longest_line/lib/scan.schway | Import and scan(view) | WIRED | Same import and call in both entries; WC public tracer and shared-scan identity tests. |
| internal/compiler/check/check.go | core/origin/path/interpreter/C validators | Locally derived route facts, no shared admission boolean | WIRED | Separate peer implementations and corresponding 41-02 forged-fact controls. |
| generated owner release | explicit Unit output helpers and public CLI | Release before writes; exact terminal mapping | WIRED | Checker/C emitter/CLI source trace; physical ACFO observer and public outcome tests. |
| renamed ordinary source | session check/run and independent peers | Nominal identities and selected U64 locals | WIRED | Generic-route tracer with renamed fields and successful public execution. |
| forged raw route | each independent validator | Test hooks bypass producer only | WIRED | Six peer-local forged/refusal control roots. |
| helper closure | charged traversal and refusal | Call identities, visited work and reached operations | WIRED | Transitive and untaken-branch effects plus exact/over budget controls. |
| literal input/answer table | public interpreter/native commands | Exact tuple comparison against fixed literals | WIRED | 19 cases per engine, 39 terminal events including root. |
| generated-C fwrite/fflush injection | native outcome and physical observer | Real compiled C runtime plus observer channel | WIRED | Native failure controls and physical cleanup task roots. |
| subprocess signal disposition | raw child and wrapper/capture result | Distinct status, stderr and evidence report | WIRED | Native signal root checks direct/public dispositions and wrapper-125 raw-child witness. |
| shared scan mutation | both consumer identities and output | Temporary one-source mutation | WIRED | Scan identity and paired public semantic controls. |
| installed surface JSON | actual checker/runtime admission | Stale/overstated manifest controls and CLI | WIRED | Surface manifest and installed CLI roots, with legacy U64 control. |
| diagnostic examples | public check and accepted corrections | Real coordinates and bounded source snippets | WIRED | Public diagnostic roots and guide accepted/refused checks. |
| tracked guide commands | clean tracked copy and both public engines | Literal table, ignored outputs and hash guard | WIRED | 41-04-03 clean-checkout guide root passes. |

### Data-Flow Trace (Level 4)

| Artifact | Data variable | Source | Produces real data | Status |
|---|---|---|---|---|
| wc.schway | ByteView → ScanStats → lines/words/bytes → output writes | File binding reads the supplied path into FileBytes, view exposes those bytes, ordinary-source scan computes all fields in one pass, wc projects and explicitly formats them | Yes; public interpreter/native execution and independent literal file fixtures | FLOWING |

### Behavioral Spot-Checks

| Behavior | Current source-bound check | Result | Status |
|---|---|---|---|
| Byte semantics and boundaries | TestPhase41WCIndependentByteAnswers, task 41-03-01 | 19 independent expected cases × 2 engines; all exact status/stdout/stderr tuples pass | PASS |
| Semantic mutants | TestPhase41WCReachedMutationControls, task 41-03-01 | Wrong whitespace, lost final word and swapped fields are reached on both engines and produce the independently predicted wrong values | PASS |
| File/write failure and physical discharge | TestPhase41UnitFilePublicOutcomes, TestPhase41GeneratedCWriteAndFlushFailures, TestPhase41UnitFilePhysicalCleanup, tasks 41-01-02/41-03-02 | Short/failing writes, C fwrite/fflush faults, cap-prefix precedence and success/failure release order all match exact expected observers | PASS |
| D-07 process outcomes | TestPhase41UnitFileBrokenPipeOutcomes, task 41-03-02 | Direct native default/ignored, public Go launcher default/ignored and capture-wrapper outcome remain distinguished | PASS |
| Generic Unit route and independent peers | TestPhase41UnitGenericRouteTracer plus six peer roots, tasks 41-02-01/02/03 | Renamed fields execute; forged inputs, hidden effects and budget controls are refused locally | PASS |
| Installed API, diagnostics and guide | TestPhase41InstalledUnitSurface, TestPhase41UnitFileDiagnosticGuidance, TestPhase41UnitDiagnosticExamples, TestPhase41WCCleanCheckoutGuide, tasks 41-04-01/02/03 | Surface, actionable correction and both-engine clean-copy guide pass current checks | PASS |

These are from the final reviewed-source local refresh at evidence/41-closeout-local-controls.json, not the historical 628-event 41-final-local-controls.json. I independently ran the project receipt validator against current git hash-object inputs and raw log SHA-256 values: 67 input/source hashes, 23 package receipts, 632 terminal events, zero mismatches and zero non-pass actions. The current scope is local Darwin arm64 with Go 1.24.0. No fresh named behavior command was started during this verifier turn; the exact current-source receipts are the behavioral evidence. No full suite, race suite, hosted run or broad capture-pressure matrix was run.

### Probe Execution

| Probe | Command | Result | Status |
|---|---|---|---|
| Conventional and plan-declared scripts/probe-*.sh | Discovery with rg --files scripts and PLAN/SUMMARY scan | None present or declared | N/A |

### Requirements Coverage

| Requirement | Source plan | Description | Status | Evidence |
|---|---|---|---|---|
| APP-18 | 41-01, 41-02, 41-03, 41-04 | Explicit-output bounded Unit file entry and admitted output/failure cleanup behavior | SATISFIED | Source route, exact-output/failure and physical cleanup tests in current receipts. |
| APP-19 | 41-01, 41-03, 41-04 | Full byte-defined wc over the same scan, independent inputs/mutants on both engines | SATISFIED | Shared scan, literal case table and reached mutation controls. |
| APP-20 | 41-01, 41-02, 41-03, 41-04 | File/output failure composition and exactly-once discharge on admitted outcomes | SATISFIED | Failure table, transport tests and physical observer. |
| DX-26 | 41-04 | Truthful installed Unit boundary and actionable refusal diagnostics | SATISFIED | Surface and diagnostic roots plus independent drift controls. |
| DX-27 | 41-04 | Executable clean-checkout guide for both utilities and engines | SATISFIED | TestPhase41WCCleanCheckoutGuide current 34-event root. |

The plan requirement union is exactly APP-18, APP-19, APP-20, DX-26 and DX-27. REQUIREMENTS.md maps each once to Phase 41; no Phase 41 requirement is orphaned.

### Test Quality Audit

| Test file/group | Linked requirement | Active terminal events | Skipped | Circular | Assertion level | Verdict |
|---|---|---:|---:|---|---|---|
| cmd/schway/main_phase41_wc_test.go | APP-18, APP-19, APP-20 | 92 | 0 | No | Independent literal tuples; reached mutants have distinct predicted values | PASS |
| internal/compiler/check/check_phase41_unit_internal_test.go | APP-18, APP-20 | 29 | 0 | No | Consumer-local forged route, lifecycle, closure and budget assertions | PASS |
| internal/compiler/corevalidate/corevalidate_phase41_unit_internal_test.go | APP-18, APP-20 | 28 | 0 | No | Raw-core invariant and negative-control assertions | PASS |
| internal/compiler/originvalidate/originvalidate_phase41_unit_internal_test.go | APP-18, APP-20 | 28 | 0 | No | Origin facts independently rejected/accepted | PASS |
| internal/compiler/pathoracle/pathoracle_phase41_unit_internal_test.go | APP-18, APP-20 | 34 | 0 | No | Path/lifetime/closure refusal controls | PASS |
| internal/compiler/interp/interp_phase41_unit_internal_test.go | APP-18, APP-20 | 34 | 0 | No | Runtime peer-local lifecycle and budget controls | PASS |
| internal/compiler/cgen/cgen_phase41_unit_internal_test.go | APP-18, APP-20 | 34 | 0 | No | Emitter peer-local admission and malformed-input controls | PASS |
| internal/compiler/interp/interp_phase41_output_test.go | APP-18, APP-20 | 16 | 0 | No | Explicit output, cap, transport and no-replay controls | PASS |
| internal/compiler/cgen/cgen_phase41_output_test.go | APP-18, APP-20 | 8 | 0 | No | Generated C assertions plus actual write/flush fault outcomes | PASS |
| internal/compiler/native/native_phase41_unit_test.go | APP-18, APP-20 | 18 | 0 | No | Physical observer and real subprocess disposition assertions | PASS |
| internal/compiler/session/session_phase41_identity_test.go | APP-18, APP-19 | 13 | 0 | No | Shared-source identity and paired dependency mutation | PASS |
| cmd/schway/main_phase41_guide_test.go | DX-26, DX-27 | 34 | 0 | No | Clean tracked-copy execution, exact tuples and drift controls | PASS |

**Disabled tests on required behaviors:** 0. **Circular patterns detected:** 0. **Insufficient assertions:** 0. Current fixed receipts record 632 pass terminal events and no skipped/non-pass events. Expected wc answers are fixed literals, not computed from scan output. Physical cleanup mutants use the same independent physical acceptance predicate as the faithful run.

### Decision Coverage

All trackable CONTEXT.md decisions are honored by shipped artifacts. The decision-coverage gate reports 12/12 honored and not_honored=[].

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---|---|---|---|
| None | — | No unreferenced TBD/FIXME/XXX debt markers in the 67 receipt-bound source/input files | — | No blocker. Two occurrences of placeholder are explanatory checker comments about a consumed source slot; empty-slice/diagnostic-return matches are legitimate control values and do not flow to user output. No console.log-only implementation or stubbed route found. |

### Supporting Closeout Gates and Limits

The required security re-audit reports 17/17 threats closed (16 mitigated, 1 documented accepted risk), with zero open threats. The clean incremental code review covers the 3-file delta after the original 48-file review; WR-01 is fixed and canonical disposition open=0. The D-07 amendment is documented at its approved scope; no production signal policy was added.

Current PRODUCT-ROADMAP.md, LANGUAGE-MATURITY.md and 41-TRANSITION.md agree with the source and final local receipt; corpus census is 173 programs / 5,752 source lines, and both exact documentation guard roots passed after that correction. Seeds remain dormant as recorded. Phase 42 owns final same-source hosted macOS/Linux full/race evidence. No remote action, final-host claim, human readability study, latency distribution, universal cleanup claim or arbitrary-interruption result is inferred here.

## Human Verification Required

### 1. Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases.

**Test:** Resolve the APP-18 concurrency backstop: review whether the finite route adds shared owner/output state or promises arbitrary-interruption behavior beyond the D-06/D-07 process cases.
**Expected:** Record a human decision or an explicit verification specification; keep the backstop unverified unless direct held-out/property evidence is supplied.
**Why human:** This is tagged verification: backstop and is non-inferable from symbol presence. No held-out/property test or direct observation establishes the broad boundary claim.

### 2. Resolve the DX-26 concurrency backstop by reviewing the installed discovery and diagnostics wording against the tested process table.

**Test:** Resolve the DX-26 concurrency backstop by reviewing the installed discovery and diagnostics wording against the tested process table.
**Expected:** Confirm the surface does not promise arbitrary-interruption or shared-stdout guarantees outside the observed cases, or preserve the unresolved flag.
**Why human:** The declared backstop is a scope/claim judgment; automated surface controls cover stated forms and exact outputs, not every implication a reader may infer.

### 3. Resolve the DX-27 concurrency backstop by reviewing the guide's claims about transactional stdout, timing, cleanup and cross-host evidence.

**Test:** Resolve the DX-27 concurrency backstop by reviewing the guide's claims about transactional stdout, timing, cleanup and cross-host evidence.
**Expected:** Keep the guide limited to the exact tested local contract and record a human decision for the unresolved backstop.
**Why human:** Local receipts cannot infer broad absence of implied guarantees; no held-out claim review or final two-host evidence is in Phase 41 scope.

### 4. Review the unresolved prohibition against presenting this byte-defined wc profile as POSIX, Unicode or locale compatible.

**Test:** Review the unresolved prohibition against presenting this byte-defined wc profile as POSIX, Unicode or locale compatible.
**Expected:** Confirm the current boundary disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
**Why human:** The README explicitly disclaims POSIX, Unicode and locale compatibility, but the PLAN prohibition is marked unresolved and has no verification tier/descriptor; it cannot be silently cleared.

### 5. Review the unresolved prohibition against describing the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect.

**Test:** Review the unresolved prohibition against describing the inherited pre-release abort-like exception as guaranteed destructor execution on every terminal defect.
**Expected:** Confirm the current exception disclaimer is sufficient or specify the required enforcement/check and update the descriptorless flag through the owning workflow.
**Why human:** The guide and validation scope the exception out, and a named checked-defect control exists, but the PLAN prohibition remains unresolved without verification-tier/descriptor metadata.

## Gaps Summary

No observable truth is failed and no required artifact is missing or stubbed. The runnable byte scan, finite Unit path, exact output contracts, independent peer controls and installed guide are source-backed and current-receipt-backed. Overall status remains human_needed because three non-inferable concurrency/backstop truths and two descriptorless unresolved prohibitions cannot be cleared by the exact local tests without a human decision or a more specific verification contract.

---

_Verified: 2026-10-20T22:24:04Z_
_Verifier: the agent (gsd-verifier)_

