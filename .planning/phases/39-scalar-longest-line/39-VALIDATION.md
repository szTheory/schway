---
phase: "39"
slug: "scalar-longest-line"
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-10-19"
---

# Phase 39 — Validation Strategy

Execution audit — 2026-10-19. Both plans are complete. Fresh bounded acceptance
passed 139 test/subtest executions across three packages, plus two Phase36
baseline roots, with zero failures/skips. Raw current logs: `/tmp/schway39-final-acceptance.jsonl`
and `/tmp/schway39-regression.jsonl`; stderr files are empty. Planning statements
below retain their original design rationale; the per-task map now records actual execution.
No full/race suite, hosted two-host receipt or latency distribution is claimed.

## Test Infrastructure

| Property | Value |
|---|---|
| Framework | Go testing, existing Go 1.24 module and public CLI harness |
| Config file | go.mod; no additional dependency or framework |
| Quick command | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway ./internal/compiler/session -run '^TestPhase39LongestLine' -count=1 -v -timeout=120s` |
| Physical lane | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$' -count=1 -v -timeout=600s` |
| Full/race | Existing hosted jobs; no local whole-project suite in this planning task |
| Latency | Unmeasured; timeouts are ceilings, not measured runtimes |

## Sampling Rate

Use the owning task's exact focused selector after the change. Require actual
RUN/PASS for each root and nonzero subjects; a successful no-match or skip is
not acceptance. Bound each subprocess with the existing harness deadlines.
Use the physical lane only for the owner/fault obligations; do not repeat all
old Phase 37 suites. Final-source macOS/Linux receipt binding belongs to 42.

## Per-Task Verification Map

Final allocation: two sequential plans, three tasks each. Plan02 depends on
Plan01 and shares its public test file; no same-wave file overlap. Two census
tasks are concrete preservation obligations for exactly two added source files.

Plan01's ten-file scope is explicit: two source files, three exact binding
copies, two focused tests, two existing inventory files and one live census
document. Its task file counts are 3/5/3 (one shared test), within the per-task
limit; no production Go/compiler semantics change. Its 28,000-token estimate
is below budget with factor1/zero samples/low confidence, not an observed cost.
The file-count advisory is retained with this D-05 preservation rationale,
not hidden by dropping file declarations or adding an unauthorized third plan.
Research now explicitly records source-level fit as resolved for planning;
the generic ByteView-to-U64 helper selection and existing scalar loop close
the design prerequisite. Tracer execution remains future acceptance, and no
runtime evidence was fabricated to close the research question.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure behavior | Type | Automated verification | File exists | Status |
|---|---|---|---|---|---|---|---|---|---|
| 39-01-01 | 01 | 1 | APP-15 | T-39-01 | Source-owned LF scan and existing owner route | integration | TestPhase39LongestLinePublicFileRunTracer; interpreter-with-clang-unavailable and native-private-one-shot must execute | Yes | PASS |
| 39-01-02 | 01 | 1 | APP-15, APP-16 | T-39-01, T-39-02 | Independent literal answers and unchanged binding bytes | integration/mutation | TestPhase39LongestLinePublicFileMatrix, TestPhase39LongestLinePublicMutationControls, TestPhase39LongestLineAnswersAndDefects, TestPhase39LongestLineBindingIdentity; rerun tracer with local manifest | Yes | PASS |
| 39-01-03 | 01 | 1 | APP-15 | T-39-03 | Exact live source admission; frozen goldens retained | census | TestPhase28EntryExitClassManifest, TestPhase28EntryExitClassManifestIsNotInert, TestPhase30PreChangeGolden, TestPhase30PreChangeGoldenIsNotInert, TestLanguageMaturityCountsAreCurrent | Yes | PASS |
| 39-02-01 | 02 | 2 | APP-16 | T-39-04 | Cap/cap-plus-one, real unreadable regular file, exact path-free outcomes | integration | TestPhase39FileRunOutcomes; both engines and all fixed rows must execute | Yes | PASS |
| 39-02-02 | 02 | 2 | APP-16 | T-39-05 | Physical free and close independently observed on success and faults | native observer | TestPhase39LongestLinePhysicalCleanup; six named physical/fault/mutation subjects | Yes | PASS |
| 39-02-03 | 02 | 2 | APP-15, APP-16 | T-39-06 | Exact addition-ledger admission cannot hide old-source changes | census/mutation | TestPhase39FixtureLedgerAdmissions, TestPhase39FixtureLedgerControls; both historical consumers and fixed controls execute | Yes | PASS |

Each task's PLAN contains the exact executable selector plus its immediate
fails_when. The shell guards require zero test status, every named root PASS,
the specified named subjects where applicable, and no SKIP. Test bodies also
assert exact nonempty table/engine/control counts, preventing root-only no-ops.
The preliminary quick command above is convenience only: it omits
TestPhase39FileRunOutcomes and the census gates, and cannot complete the phase.

## Wave 0 Requirements

Existing infrastructure covers the phase; owning tasks create their actual
test files before their verify commands run. No standalone stub/Wave 0 plan.
Planned test files: cmd/schway/main_phase39_longest_line_test.go,
internal/compiler/session/session_phase39_longest_line_test.go,
internal/compiler/native/native_phase39_longest_line_test.go, and
internal/compiler/session/session_phase39_fixture_ledger_test.go. The new
testdata/phase39/new-fixture-ledger.json is data, not a test runner. A path probe
must classify these as pending_creation, never pretend they already exist.

Task39-01-01 uses the existing CRC32 manifest for its full native tracer;
39-01-02 adds byte-identical local adapter/header/manifest copies and reruns
the tracer. This keeps each task at five modified files or fewer without
inventing a preliminary host adapter. First-plan live maintenance owns only
session_phase28_manifest_test.go, session_phase30_prechange_test.go and the
live LANGUAGE-MATURITY corpus sentence/dating note. Second-plan maintenance
owns only the Phase34/36 prechange test seams, the new Phase39 ledger test,
and the new Phase39 JSON. Historical fixture JSON/bindings/receipt bytes stay
unchanged; no golden regeneration. Ledger admission requires the two sources
to be tracked through the normal implementation staging/commit workflow.

## Exact Acceptance Tuples and Physical Subjects

| Subject | Exit | Stdout | Stderr | Evidence |
|---|---|---|---|---|
| Success | 0 | Independent decimal plus LF | Empty | Both public engines |
| 65,537 bytes | 65 | Empty | FileError.FileTooLarge plus LF | Both public engines; native physical receipt |
| Missing path | 65 | Empty | FileError.FileUnavailable plus LF | Both public engines |
| Actually unreadable mode-000 regular file | 65 | Empty | FileError.FileUnavailable plus LF | Both public engines; opening fixture must first fail |
| Injected read-eio | 65 | Empty | FileError.FileUnavailable plus LF | Native application with existing observer in private copy |
| Injected malloc-null | 65 | Empty | FileError.AllocFailed plus LF | Native application with existing observer in private copy |

Unreadable-fixture bypass is an environment blocker, not a passing row or a
skip. Directory refusal is a separate subject. The native injected allocation
case does not assert that interpreter/public allocation injection exists.
Every failure tuple excludes supplied path markers from both streams.

Physical subjects are success-and-consumer-release, cap-and-cap-plus-one,
read-eio, malloc-null, missing-free-mutant and short-read-mutant. Success/cap
and cap-plus-one require one actual allocation/free/close and zero double frees;
the cap-plus-one receipt records 65,537 actual bytes. Allocation failure has
zero successful allocations/frees and one close; read failure frees its one
allocated buffer and closes once. Neither failure is mislabeled successful
owner acquisition. Missing-free must retain the plausible typed error but
show zero frees; short-read must reach truncated success and fail the faithful
cap-plus-one refusal/read comparator. Model events cannot substitute.

## SPEC-less Edge Coverage

The supplied raw probe has four items. Two have explicit source-contract
criteria; two generic concurrency questions remain flagged assumptions. The
equality is 4 = 2 authored explicit truths + 2 flagged assumptions; none was
auto-dismissed or silently resolved.

| Requirement/category | Disposition | Predicate or flagged assumption | Plan/task |
|---|---|---|---|
| APP-16 boundary | Explicit | Inputs 0,1,65535,65536 bytes run; 65537 refuses. LF-only maximum-size and final-LF adjacency have independently pinned results. | 39-01-02, 39-02-01/02 |
| APP-16 precision | Explicit | U64 maximum length remains in [0,65536]; all raw bytes except LF count exactly, with no float/rounding policy. | 39-01-02, 39-02-01; Plan02 truth |
| APP-15 concurrency | Flagged assumption; unresolved beyond approved single invocation | Tests use stable fixture bytes and one invocation at a time. No promised snapshot coherence under external file mutation, cancellation, or abrupt-exit cleanup. | Final claim review; no fabricated concurrent acceptance test |
| APP-16 concurrency | Flagged assumption; unresolved beyond approved normal acquisition/return paths | Exactly-once observations apply to the named normal-return/acquisition-failure subjects; they do not settle parallel writers, cancellation or abnormal process death. | Final claim review; preserve limits in summaries |

The flagged rows do not add a concurrent feature to APP-15/16. If a later claim
depends on them, the verifier must abstain/report insufficient specification
and obtain the owning contract; it may not silently pass those claims.

## SPEC-less Prohibition Recall and Precision

Recall candidates for APP-15: host counting, Unicode normalization, treating
CR as delimiter, counting LF, dropping final suffix, printing filenames,
two engines sharing a wrong answer, introducing dependencies, broad compiler
widening, misleading proof scope. APP-16: unbounded acquisition, cap truncation,
path disclosure, partial acquisition stdout, leaked owner, duplicate free,
missing close, masking allocation errors, unsafe path authority, claiming
abrupt-exit cleanup. Stage2 drops ordinary algorithm/output/bounds/lifecycle
engineering to the explicit requirement/edge tests and scope contract above;
canon-security path disclosure/authority candidates refer to ASVS1 input and
information-disclosure controls in T-39-04/05 rather than minting a separate
values prohibition. Proof-scope transparency remains the existing evidence
discipline and honest SUMMARY limits, not a new scalar-example values policy.
No bespoke values/safety/ethics item survives precision: zero kept
prohibitions, zero auto-dismissals, no invented wired check descriptor.

## Multi-source Coverage Audit

| Source | ID/item | Plan/task | Status |
|---|---|---|---|
| GOAL | Runnable exact byte-defined longest_line on both public engines | 39-01-01/02, 39-02-01 | COVERED |
| REQ | APP-15: ordinary-source unary helper, public answers and reached delimiter/suffix controls | 39-01-01/02 | COVERED |
| REQ | APP-16: exact bytes, cap/error/privacy and physical discharge | 39-01-02, 39-02-01/02 | COVERED |
| RESEARCH | Existing scalar loop and acquire/view/unary-call/U64-return architecture | 39-01-01 | COVERED |
| RESEARCH | Byte-identical local binding, no host algorithm or dependency | 39-01-02 | COVERED |
| RESEARCH | Hand-authored empty/LF/CRLF/NUL/high-byte/final-suffix answers, each engine checked separately | 39-01-02 | COVERED |
| RESEARCH | Reached delimiter and dropped-suffix mutants, zero-work guards | 39-01-02 | COVERED |
| RESEARCH | Cap-plus-one, exact FileError tuples and path secrecy | 39-02-01/02 | COVERED |
| RESEARCH | Actual free/close/read receipts and reached physical controls | 39-02-02 | COVERED |
| RESEARCH | Existing inventory/maturity consumers remain exact after source additions | 39-01-03, 39-02-03 | COVERED |
| RESEARCH | Existing APIs only; authoring friction, no runtime/latency claims from planning | Both execution contracts/outputs | COVERED |
| CONTEXT | D-01 raw-byte semantics and exact decimal output | 39-01-01/02, 39-02-01 | COVERED |
| CONTEXT | D-02 source helper/current unary route, no semantics/host/dependency expansion | 39-01-01/02 | COVERED |
| CONTEXT | D-03 cap/errors/private streams and discharge | 39-01-02, 39-02-01/02 | COVERED |
| CONTEXT | D-04 independent answers and reached semantic controls | 39-01-02 | COVERED |
| CONTEXT | D-05 two plans, runnable tracer first, scoped review on widening | Both objectives/tasks/execution contracts | COVERED |

Deferred products/type imports/ScanStats/Unit/wc, separate compilation and
Phase42 receipt binding are excluded by ownership, not missing plan items.

## Transition Disposition and Next Capabilities

Source inspection confirms the loop and bounded unary route analogs, not
Phase39 runtime admission. M007 receipts remain historical. Living documents,
seed triggers and Dashbit appraisal informed this transition; no changed
semantic frontier was observed by planning alone.

| Program | Current blocker | Smallest complete slice | Guarantee changes | Evidence/debt | Owner/next action | Observation changing priority |
|---|---|---|---|---|---|---|
| longest_line PATH | Implementation/evidence absent | The two current plans | Existing checked byte/file route retained; new answer/physical controls | APP-15/16; named Phase39 tests | Phase39 executor under current authority | A concrete existing-operator or owner-route refusal |
| Shared scan and full wc PATH | Flat product/type import/owner-projection and Unit file-output contracts pending | Phase40 running longest_line refactor, then Phase41 second consumer | Independent flat-product/import and owner/output guarantees | REC-01/02, MOD-08/09, APP-17..20, DX-25..27; B1/D-13-02b remain separate compilation | Phase40/41 owners plan their semantic obligations | Consumer no longer needs shared data or current byte primitives refuse |
| Named-schema key=value checker | No named tool/schema consumer | One bounded schema/parser/refusal program | Only byte/index/control-flow guarantees required by the consumer | Living roadmap bounded-parser debt; no active M008 requirement | Future schema/consumer owner must supply a witness | Concrete consumer demand, unsupported needed operation, or direct JSON need |

Retain z1g dormant at QueryCommandFile/ordinary search for source/helper
navigation: no measured navigation gap. Retain trz dormant at bounded
readApplicationCapture/replay and existing observers for file-failure diagnosis:
no unexplained failure; Phase33 supersedes its old capture-allocation concern.
Retain z1s dormant at syntax.Format/checked-source review: no contested source
form. No experiment, new requirement, backend or general framework is promoted.

## Manual-Only Verifications

None is required by this objective byte/file contract. Scope or remote-action
authority remains distinct from program UAT. Do not promise abrupt-exit
cleanup, concurrent file snapshot consistency, Unicode semantics or measured
latency that the current single-invocation contract does not establish.

## Validation Sign-Off

- [x] Final plan tasks each have automated verify and observable fails_when.
- [x] APP-15/16 and D-01..05 are assigned without a dropped scope item.
- [x] Focused roots execute nonzero subjects; reached controls reject faults.
- [x] Physical cleanup is observed independently of model event logs.
- [x] Future summaries cite actual passing coverage references.
- [x] Actual execution evidence supports nyquist_compliant before completion.

**Approval:** Automated validation audited 2026-10-19; no gaps or manual-only requirement.

## Execution audit

APP-15 is covered by the public tracer, ten literal vectors per engine, reached
wrong-delimiter/final-suffix source controls, helper checks and exact binding identity.
APP-16 is covered by exact public file outcomes, six physical observer subjects,
and two independent ledger consumers with fourteen controls each. All six tasks
have executed automated coverage. Objective checks require no human UAT.
Phase36 no-call byte baselines and the Phase28/30/34 gates passed at the current source.
M008 has no earlier phase: the generic current-milestone regression discovery is
empty; these concrete older preservation checks supplement it. Retained M007
phase/receipt/golden paths are unchanged against activation HEAD73bf15e1.
Concurrency, abrupt exit and cross-host claims remain outside this acceptance.

## Validation Audit 2026-10-20

| Metric | Count |
|---|---|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |
