---
phase: "41"
slug: "explicit-file-output-and-wc"
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-10-20"
---

# Phase 41 — Validation Strategy

Validation completed on 2026-10-20. All twelve fixed task groups passed after
the independent inventory for task 41-01-02 was repaired from its plan and
source contract. The fresh evidence contains 23 package receipts and 632 exact
completed subjects, bound to current source hashes and raw-log digests in
[41-closeout-local-controls.json](evidence/41-closeout-local-controls.json). Scope is
local Darwin/Go 1.24 only; the backstop truths and descriptor-less prohibition
flags below remain explicitly unverified.

## Test Infrastructure

| Property | Value |
| --- | --- |
| Framework | Existing Go1.24 standard-library tests, C17/installed Clang and existing observers |
| Config | `go.mod`; existing test/fixture inventories |
| Quick command | Each task's exact named selectors, `GOCACHE=/tmp/ai-lang-verification-gocache`, `-count=1`, explicit timeout and expected reached inventory |
| Phase regression | Combined exact Phase41 and changed predecessor roots; reject missing/extra/duplicate/skipped required subjects |
| Full/race | Existing hosted macOS/Linux lane, final-source binding owned by Phase42; no full local or whole-package sweep |
| Runtime | Unmeasured; command timeouts are ceilings, not latency measurements |

## Sampling Rate

Run the task's meaningful check after its last source edit and before its
commit. After each plan, check its complete bounded inventory; repeat only
for changed source, failures or unresolved concerns. Final verification uses
source-hashed evidence with exact scopes. Do not substitute a full suite,
race sweep, native matrix or capture-pressure run for targeted evidence.

## Per-Task Verification Map

Every command is `bash scripts/verify-phase41.sh TASK-ID`; its fixed package/root
table is specified here and in its owning PLAN. No wildcard package discovery is
allowed. The runner invokes one package at a time with exact anchored roots,
`GOCACHE=/tmp/ai-lang-verification-gocache`, `-json -count=1`, and a 60s ceiling;
180s is allowed only for required native/public/guide subjects. Timeouts are
ceilings, not performance measurements. All new roots must be created by the
owning task before its guard can pass.

| Task / command argument | Requirements | Exact package → roots | Required evidence | Threat refs | Status |
| --- | --- | --- | --- | --- | --- |
| 41-01-01 | APP-18, APP-19, APP-20 | `./cmd/schway` → `TestPhase41WCPublicTracer`, existing `TestPhase40SharedScanPublicTracer` | Actual wc interpreter/native and legacy U64, safe independent peers active before admission | T-41-01, T-41-02 | green — 9/9 exact subjects |
| 41-01-02 | APP-18, APP-20 | `./internal/compiler/interp` → new `TestPhase41UnitFileApplicationTracer`, `TestPhase41UnitFileApplicationOutputCap`; existing `TestPhase27OutputExactLimit`, `TestPhase27OutputCrossingWrite`, `TestPhase27OutputProductionLimit`. `./internal/compiler/cgen` → new `TestPhase41UnitFileOutputLowering`; existing same three Phase27 roots plus `TestPhase27OutputFailureStopsExecution`, `TestPhase31FileErrorStderrTable`. `./cmd/schway` → new `TestPhase41UnitFilePublicOutcomes`; existing `TestPhase39LongestLinePublicFileMatrix`, `TestPhase39FileRunOutcomes` | Zero writes/no implicit LF, reduced cap C-1/C/C+1, short-count/Go transport precedence, exact file tuples and legacy bytes | T-41-02, T-41-03 | green — 86/86 exact subjects, including 12 public outcome children |
| 41-01-03 | APP-19 | `./internal/compiler/session` → new `TestPhase41FixtureLedgerAdmissions`, `TestPhase41FixtureLedgerControls`; existing `TestPhase40SharedScanSourceIdentity` | Both current census consumers; exact additive wc ledger; historical bytes unchanged; missing/extra/duplicate/hash/frozen controls | T-41-04 | green — 35/35 exact subjects |
| 41-02-01 | APP-18, APP-20 | `./internal/compiler/session` → new `TestPhase41UnitGenericRouteTracer`, `TestPhase41PreReleaseDefectLimit`. `./cmd/schway` → `TestPhase41WCPublicTracer` (created41-01) | Renamed product/fields/order and zero-write routes on both engines; reached designated pre-release defect with no universal unwind claim | T-41-05, T-41-08 | green — 12/12 exact subjects |
| 41-02-02 | APP-18, APP-20 | `./internal/compiler/check` → new `TestPhase41UnitFileOwnerRoute`, existing `TestPhase40ProductFileOwnerRoute`. `./internal/compiler/corevalidate` → new `TestPhase41UnitFileOwnerLifecycle`, existing `TestPhase40ProductCoreOwnerLifecycle`. `./internal/compiler/originvalidate` → new `TestPhase41UnitFileOwnerOriginControls`, existing `TestPhase40ProductOriginAndOwnerControls` | Independently authored local forgery/effect/closure/bounds tables, malformed-before-clone, clean before/after | T-41-05, T-41-06, T-41-07 | green — 130/130 exact subjects |
| 41-02-03 | APP-18, APP-20 | `./internal/compiler/pathoracle` → new `TestPhase41UnitFileOwnerPaths`, existing `TestPhase40ProductFileOwnerPaths`. `./internal/compiler/interp` → new `TestPhase41UnitFileInterpreterControls`, existing `TestPhase40ProductInterpreterOwnerControls`. `./internal/compiler/cgen` → new `TestPhase41UnitFileEmitterControls`, existing `TestPhase40ProductEmitterOwnerControls` | Raw facts directly reach each intended consumer; source effects/C emission cannot precede local refusal; bounded work/clone controls | T-41-05, T-41-06, T-41-07 | green — 148/148 exact subjects |
| 41-03-01 | APP-19 | `./cmd/schway` → new `TestPhase41WCIndependentByteAnswers`, `TestPhase41WCReachedMutationControls` | Every ASCII whitespace byte, adjacency/final-word/CRLF/NUL/non-ASCII/empty/max literal answer, actual three mutant executions, both engines | T-41-09 | green — 58/58 exact subjects |
| 41-03-02 | APP-18, APP-20 | `./internal/compiler/interp` → new `TestPhase41UnitFileSinkTransportControls`. `./internal/compiler/cgen` → new `TestPhase41GeneratedCWriteAndFlushFailures`. `./internal/compiler/native` → new `TestPhase41UnitFilePhysicalCleanup`, `TestPhase41UnitFileBrokenPipeOutcomes`, existing `TestPhase40SharedScanPhysicalCleanup`. `./cmd/schway` → `TestPhase41UnitFilePublicOutcomes` (created41-01) | Actual compiled C fwrite/fflush faults; Go sink separate from CLI writer; physical release-before-output; default/ignored pipe and raw-signal/wrapper125 distinction | T-41-10, T-41-11, T-41-12 | green — 55/55 exact subjects |
| 41-03-03 | APP-19, APP-20 | `./internal/compiler/session` → new `TestPhase41WCSharedScanIdentity`, `TestPhase41ControlInventoryIntegrity`; existing `TestPhase40SharedScanSourceIdentity` | One physical source mutation changes both consumer identities and outputs; strict missing/extra/duplicate/skip/empty/stale-hash receipt controls | T-41-12, T-41-13 | green — 28/28 exact subjects |
| 41-04-01 | DX-26 | `./internal/compiler/surfacemanifest` → new `TestPhase41UnitOwnerRouteSurface`. `./cmd/schway` → new `TestPhase41InstalledUnitSurface` | Actual installed surface and runnable described route; independent stale/overbroad/missing-refusal/wrong-cap controls | T-41-14 | green — 10/10 exact subjects |
| 41-04-02 | DX-26 | `./cmd/schway` → new `TestPhase41UnitFileDiagnosticGuidance`, `TestPhase41UnitDiagnosticExamples`; existing `TestPhase40ProductDiagnosticGuidance` | Offending form/field coordinates, short multiline snippets, minimal correction actually checks; staging language | T-41-15 | green — 26/26 exact subjects |
| 41-04-03 | DX-27 | `./cmd/schway` → new `TestPhase41WCCleanCheckoutGuide`; existing `TestPhase37GuideCleanCheckout` | Tracked-only clean checkout, both utilities/engines, exact empty/success/file-error tuples, ignored artifacts, negative guide controls | T-41-15, T-41-16 | green — 33/33 exact subjects |

The runner must immediately fail on nonzero Go/process status, malformed JSON,
missing/extra/duplicate completed test names, any skip, no-tests/empty selection,
or a required native subject that never executes. Each task's `<verify>` has the
specific observable `fails_when` condition. The independently authored expected
root/descendant set lives in `testdata/phase41/required-subjects.json`; it is not
generated from the passing log. Each owning task expanded this fixed inventory
before running, and the final run matched every expected terminal name. The
phase has28 new roots, all declared in PLAN artifact lists.

The exact outcome table is copied into41-01-PLAN.md and remains owned by
41-CONTEXT.md D-06/D-07. Existing Phase39/40 reports remain historical. The exact predecessor roots
listed in the current fixed task groups were re-executed against the final
reviewed source; this is targeted regression evidence, not a full predecessor
suite. Research test names alone are not evidence; current receipts enumerate
the actual root and descendant events.

## Wave 0 and Controls

The existing Go 1.24 standard-library runner, installed Clang, C fault seams,
and physical observers executed successfully; no dependency installation or
new framework was needed. The fixed inventory contains 28 unique Phase41 roots.
All twelve exact groups passed after the task 41-01-02 child inventory repair,
with 23 package receipts covering 632 exact terminal subjects. The project
receipt validator confirmed current source hashes, exact expected/actual
terminal names, and matching raw-log SHA-256 values. A Go failing writer is
distinct from emitted C stdio failure. Exactly-once cleanup needs physical
observation; event agreement alone is insufficient.

Required output controls distinguish prior complete cap-accepted chunks from
arbitrary transport-accepted prefixes; failing prefix flush overrides cap
diagnosis. Native success checks final fflush. Default SIGPIPE evidence-disabled
public141, direct ignored-native EPIPE/3 and raw-child-SIGPIPE/wrapper125 are
separate subjects. Under the user-approved 2026-10-20 D-07 amendment, retain
`ignored-public` as a positive Go-startup-boundary control: the tested Go1.24
CLI replaces inherited ignored SIGPIPE and produces public141. No production
signal policy is added. Phase42 checks both hosts and records any runtime/host
difference explicitly. See41-03-CHECKPOINT.md; its old-contract failure stays
historical and does not become a passing receipt. Real pipe prefix lengths/
visibility timing are not portable promises.
Physical success/output-failure discharge excludes the named inherited
pre-release abort-like checked-defect exception. No general unwinder is added.

Fresh receipts record exact source hashes, commands, root/child inventories,
statuses and scoped raw outputs/digests. Historical ledgers/reports/receipts/
goldens are byte-preserved. Final host/full/race evidence remains Phase42.

## Requirement Coverage

| Requirement | Passing tasks and named roots |
| --- | --- |
| APP-18 | 41-01-01 `TestPhase41WCPublicTracer`; 41-01-02 `TestPhase41UnitFileApplicationTracer`, `TestPhase41UnitFileApplicationOutputCap`, `TestPhase41UnitFilePublicOutcomes`; 41-02-01 `TestPhase41UnitGenericRouteTracer`, `TestPhase41PreReleaseDefectLimit`; 41-02-02/03 independent Unit owner-route consumers; 41-03-02 sink, emitted-C, native cleanup/pipe and CLI outcome roots |
| APP-19 | 41-01-01/03 public tracer and current source-census roots; 41-03-01 `TestPhase41WCIndependentByteAnswers`, `TestPhase41WCReachedMutationControls`; 41-03-03 `TestPhase41WCSharedScanIdentity`; 41-04-03 clean-checkout guide |
| APP-20 | 41-01-01/02 output route and exact outcome roots; 41-02-01/02/03 generic route and independent consumers; 41-03-02 emitted-C/Go transport/physical process controls |
| DX-26 | 41-04-01 installed surface roots; 41-04-02 `TestPhase41UnitFileDiagnosticGuidance`, `TestPhase41UnitDiagnosticExamples` |
| DX-27 | 41-04-03 `TestPhase41WCCleanCheckoutGuide` and `TestPhase37GuideCleanCheckout` |

All listed task commands and full expected/actual subject inventories are
retained in [41-closeout-local-controls.json](evidence/41-closeout-local-controls.json).

## Spec-less Probe and Source Coverage

All22 applicable raw edge questions are authored:19 explicit truths and3
flat `verification: backstop` truths (APP-18 concurrency, DX-26 concurrency,
DX-27 concurrency). None is dismissed or unclassified. Unconfirmed backstops
abstain to human_needed; they never imply invented concurrency guarantees.
Two descriptor-less prohibition-recall transparency items remain unresolved
and flagged-unverified; the phase verifier must preserve those flags without
inventing enforcement metadata or automatic dismissals. The four-source audit
and recall/disposition details are in41-04-PLAN.md. Requirements5/5 and locked
decisions12/12 have explicit task owners. All twelve local task groups passed;
the three backstop truths and two prohibition flags remain unverified.

## Manual-Only Verification

No objective phase criterion requires manual UAT. Three concurrency/backstop
truths remain human-needed and unverified, as shown above; do not claim
arbitrary-interruption or shared-output guarantees. Preserve genuine wording
feedback if reported; do not claim an unassisted readability study. Concrete
remote actions/final hosted binding remain Phase42 authority checkpoints.

## Validation Sign-Off

- [x] Every real task is mapped to exact automated verification and threat refs.
- [x] Every new selector's test is created by its owning task; legacy names exist.
- [x] Required controls are actually reached and accepted inventories checked.
- [x] No implicit Unit/LF, legacy U64 drift, helper effect or cleanup gap is hidden.
- [x] No watch mode, broad local suite or unmeasured latency claim.
- [x] Post-execution audit sets validated/compliance fields from actual evidence.

Validation sign-off is complete for the five requirements and twelve planned task
groups. The three backstop truths and two descriptor-less prohibitions remain
visible as unverified flags and do not gain mechanical-proof claims.

## Validation Audit 2026-10-20

| Metric | Count |
|---|---|
| Gaps found | 1 |
| Resolved | 1 |
| Escalated | 0 |

## Final reviewed-source refresh — 2026-10-20

After the security repairs and WR-01 guide correction, all 12 fixed groups
were executed again: 23 receipts, 632 test/subtest executions, 10 packages,
zero failures/skips and exact inventory agreement. The previous 628-subject
aggregate remains historical at its embedded hashes. The new closeout
aggregate embeds raw receipts and binds 67 source/input files; receipt
validation rechecked current blobs and raw-log digests. The three backstop
truths and two prohibition flags above remain unverified.
