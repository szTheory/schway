---
phase: 38-milestone-receipts
plan: "02"
status: failed_deterministic
run_id: 39181251608
attempt: 1
freeze_sha: 93f80a43e57ce505209f5805d822ce40bdaad018
retry_used: 0
---

# Hosted observation — approved corrective freeze

Actual user response “yes” approved precisely10commits/42paths fromcdd959fd77ce285c5770172c51e1530ead9968de to93f80a43e57ce505209f5805d822ce40bdaad018 onrefs/heads/phase26-validation, non-force. Approval was recorded at2026-10-19T00:32:13.731066+00:00, an executor recording time, not an inferred message timestamp. The exact push succeeded. A live git ls-remote immediately before dispatch required full freeze equality. The ci.yml dispatch succeeded with record_validation_corpus=false,phase26_focused=false,spike008_strict=false and returned [run39181251608](https://github.com/szTheory/schway/actions/runs/39181251608), attempt1. Dispatch started2026-10-19T00:32:43.926892+00:00 and finished2026-10-19T00:32:45.251349+00:00; run created2026-10-19T00:32:45Z.

The bounded pre-dispatch run query for this exact workflow/event/branch on2026-10-19 returned zero IDs. Exactly one new run matched source/ref/workflow/time, so selection was unambiguous. An independent authenticated run GET confirmed repositoryszTheory/schway,workflow369735719,path.github/workflows/ci.yml,eventworkflow_dispatch,head_branchphase26-validation,fullhead_sha93f80a43e57ce505209f5805d822ce40bdaad018 andattempt1. Private staging is/tmp/schway-phase38-39181251608-1. dispatch-provenance.json retains the minimal snapshot/command/run projection; OBSERVATION.json retains bounded run and attempt-job projections. No actor/profile/environment fields are retained.

Observation is ongoing. Four required jobs are checked independently; optional false-input jobs may properly skip. Full/race/fullproducer run hosted only. No successful complete attempt or final binding is claimed. A deterministic failure forbids redispatch at this freeze. At most one diagnosed transient infrastructure retry is authorized; none used. Both older deterministic failures remain immutable in38-FAILED-FREEZE-24cfc634 and38-FAILED-FREEZE-cdd959fd. EVD-17 stays Pending; Plan03 has not started.

Artifact retrieval requires exactly the two full-SHA/run/attempt-named M007 artifacts by ID, authenticated archive digest/size verification, bounded single-member inspection without path extraction and unchanged raw byte hashes. After success, bounded repository-contained temporary copies are hash-compared to private originals before the unchanged runchecker; the dated38-02pathclarification preserves its strict path contract. Plan03 alone owns durable filenames and actual ingest_base_sha/current-final binding.

API semantics follow official [attempt-specific jobs](https://docs.github.com/en/rest/actions/workflow-jobs#list-jobs-for-a-workflow-run-attempt), [workflow runs](https://docs.github.com/en/rest/actions/workflow-runs#get-a-workflow-run), and [artifact downloads](https://docs.github.com/en/rest/actions/artifacts#download-an-artifact). Actual authenticated API observations establish origin; byte-consistency gates alone do not.

## Aggregate failure observed — 2026-10-19T00:38Z

Both required aggregate jobs failed at scripts/verify-phase32.sh M007. Each passed the first15required controls, including the complete361-event CRC control, helper and bitwise optimization controls, physical CRC cleanup, and Phase37.1execution-peer controls. Both then rejected unexpected TestPhase371NoCallScalarDefectNativeConformance/O0 in phase371-cgen. Source inspection identifies a literal three-lane table(O0,O3,O3-LTO) whose children are absent from the manifest; the parent alone is declared. This is deterministic inventory incompleteness, so no retry/redispatch is permitted for this freeze. Existing semantics and prior native witnesses are not inferred defective from an inventory error.

Both attempt-named M007 artifacts were downloaded by authenticated ID and independently matched API archive SHA256/size, single regular log member, full source/run/attempt/codedigest/clean identity, and unchanged raw-log hashes. ARTIFACTS.json and raw bytes remain private under the stated stage until terminal archival. Full-suite checks are still in progress at this observation; their eventual outcomes must not be fabricated. No successful run projection/final binding/EVD-17 completion or new-source authorization exists.

## Terminal attempt outcome — 2026-10-19

Run39181251608/attempt1 is completed/failure. All4requiredjobs failed; both full suites failed and race did not execute. Linux reports4top-level guard failures;macOS reports only the emitter-inventory failure. The4Linux roots are: TestPhase16PublicEmitterConsumerInventory, TestReconciliationVerdictsCarryTheirObligations, TestVerificationGroundednessFrontierIsPinned, TestVerificationGroundednessThreeClassesAreEmpty. Registry AST enforcement detects11shifted callsite coordinates; classifications/witnesses remain unchanged. Documentation failures identify two non-executable illustrative command strings and four grouped-regex command examples that the established per-branch classifier cannot resolve. These are concrete prerequisites, not authority to weaken scanner/ledger/frontier/floor checks or rewrite frozen originals. Independent read-only scoped investigations identified minimal current-registry/document corrections; their bounded positives and existing armed controls must pass before new review/audit/freeze.

Exactly two verified raw M007 artifacts plus their archive/log identities, terminal job projections, failure blocks and consumed authorization/proposal are retained in38-FAILED-FREEZE-93f80a43. Full raw job logs remain private under the stated/tmpstage. Fifteen M007 controls passed on each host at this failed source; those are historical scoped successes and cannot be promoted to a successful full attempt or new-source receipt. No retry/redispatch was used. Plan02 ends withEVD-17Pending, Plan03unstarted, and Plan01 reopened. The source correction for the3missing no-call lane events is committed separately and has a reached RED/GREEN exactO0source witness; it is not authorized for remote use. Any additional correction requires current source-bound validation/review/security/audit, new actualfreeze and explicit newSHAcheckpoint.
