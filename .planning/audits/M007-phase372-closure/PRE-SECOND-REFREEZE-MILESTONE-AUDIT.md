---
milestone: M007
milestone_name: Bitwise Checksum and Composable Scalar Helpers
audited: "2026-10-17T08:04:17.998081+00:00"
audited_head: ca5f78a40eb7640b016a8f0a040044f3c1377171
source_sha: ca5f78a40eb7640b016a8f0a040044f3c1377171
codedigest: 9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3
audit_stage: phase372-source-closure-before-phase38-refreeze
status: gaps_found
terminal_closure: passed
scores:
  requirements: 18/19
  owner_verifications: 6/6
  phases_at_audit: 7/8
  traced_source_connections: 7/7
gaps:
  requirements:
    - id: EVD-17
      status: unsatisfied
      phase: "38"
      orphan_kind: expected_unfinished_owner
      evidence: New-freeze successful Ubuntu/macOS full/race/producer receipts and final retained-byte binding are pending.
  integration: []
  flows: []
new_blocking_regressions: []
closure_finalization:
  phase: "37.2"
  status: completed_with_incremental_source_recheck_and_pending_metadata_join
  original_failed_roots: 27
  fresh_capture_specs: 24
  local_pass_roots: 23
  bounded_partial_host_pending_roots: 4
manual_joins_resolved: [CALL-01, CALL-02, DX-24]
unintended_implemented_requirement_orphans: []
nyquist:
  compliant_phases: ["33", "34", "35", "36", "37", "37.1", "37.2"]
  partial_phases: ["38"]
  not_validated_phases: []
---
<!-- phase38-preparation/1 kind=audit source_sha=cdd959fd77ce285c5770172c51e1530ead9968de codedigest=9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3 disposition=EVD-17-pending -->

# M007 source-closure milestone audit

Eighteen of nineteen requirements have satisfied owner/consumer joins. EVD-17 remains the only pending requirement, owned by Phase38. No unrepaired source connection or implementation blocker was found in the independent integration audit. The milestone remains gaps_found 18/19 and is not ready to archive.

Phase37.2 completed with independent26/26 goal verification and all four roadmap criteria at its recorded bcfc source. The later Phase38 test-only portability correction has fresh bounded captures and independent incremental review/security/integration clearance. Final source/report/audit hash joins and canonical fingerprint reconciliation must precede the replacement freeze. Phase38 still requires a new actual freeze, its own exact-SHA remote approval, a successful complete hosted attempt and planning-only retained-byte/final-descendant binding. Phase38 remains incomplete; this audit does not complete EVD-17.

The previous canonical audit, including the failed-freeze amendment, is preserved byte-for-byte in [PRE-CLOSURE-MILESTONE-AUDIT.md](audits/M007-phase372-closure/PRE-CLOSURE-MILESTONE-AUDIT.md), SHA256`fc78d3bdd374eed3515c2f5b9e4f16f175dbed0cd5bfd673034f7d169efba469`. Older archived decisions and failed evidence remain historical.

## Three-source requirement joins

Current REQUIREMENTS, six requirement-owner reports, the Phase37.2 goal report and48 SDK summary extractions were cross-referenced; the additional05SUMMARY completes no requirement. Fifteen requirements have direct summary metadata; CALL-01, CALL-02 and DX-24 retain explicit owner-verification/consumer joins because their archived summary metadata omits those IDs. Those archives were not rewritten. EVD-17 is an expected unfinished owner, not an unintended implemented orphan.

| Requirement | Owner | Owner verification | Summary/consumer join | Disposition |
|---|---|---|---|---|
| QLT-13 | 33 | passed | direct metadata | satisfied |
| QLT-14 | 33 | passed | direct metadata | satisfied |
| QLT-15 | 33 | passed | direct metadata | satisfied |
| EVD-16 | 33 | passed | direct metadata | satisfied |
| DX-20 | 34 | passed | direct metadata | satisfied |
| DX-21 | 34 | passed | direct metadata | satisfied |
| DX-22 | 34 | passed | direct metadata | satisfied |
| DX-23 | 34 | passed | direct metadata | satisfied |
| BIT-01 | 35 | passed | direct metadata | satisfied |
| BIT-02 | 35 | passed | direct metadata | satisfied |
| BIT-03 | 35 | passed | direct metadata | satisfied |
| BIT-04 | 35 | passed | direct metadata | satisfied |
| CALL-01 | 36 | passed | manual owner/consumer | satisfied |
| CALL-02 | 36 | passed | manual owner/consumer | satisfied |
| APP-13 | 37 | passed | direct metadata | satisfied |
| MOD-07 | 37 | passed | direct metadata | satisfied |
| APP-14 | 37 | passed | direct metadata | satisfied |
| DX-24 | 37 | passed | manual owner/consumer | satisfied |
| EVD-17 | 38 | missing, expected pending | expected unfinished owner | pending |

Actual source rows and summary/report paths are retained in [REQUIREMENT-JOINS.json](audits/M007-phase372-closure/REQUIREMENT-JOINS.json); the original47-extraction snapshot sits beside it; current48-extraction data is in REFREEZE-SUMMARY-EXTRACTION.json. Six predecessor statuses were queried passed after independent regeneration. Phase37.2 has no requirement IDs; its SDK completion is recorded at50f76165, so seven of eight phases are complete. Current-source fingerprint reconciliation follows the metadata join and does not invent new behavioral receipts. Phase38 remains incomplete.

## Integration and closure evidence

The independent [INTEGRATION.md](audits/M007-phase372-closure/INTEGRATION.md) traces seven WIRED source connections in its table: generic receipt consumers, diagnostic/surface consumers, bitwise execution, scalar calls, shared CRC module consumers, file-app CLI routes and legacy terminal failure closure. Five product source flows remain wired; receipt delivery is still pending. Source tracing is not a fresh engine/matrix execution.

The actual Phase37.2 ledger contains24 sequential bounded GoJSON captures against the declared source/digest:198 named test run/pass pairs,958 JSON events,54 fixed input rows,27 original failed roots. Twenty-three roots have full selected local coverage; four remain bounded_partial_host_pending with exact named Phase38 parent residuals. All24 captures exited zero, with no skips/failures, empty stderr and independent stream bounds. The bcfc audit join subsequently passed and enabled the independently verified closure. After the Phase38 test-only correction, all24 captures were rerun at current sourceca5f with the same198observations/958events and no failure/skip/stderr,25,474ms summed child elapsed. Current audit/report bytes are rebound only after this actual audit record exists; only the subsequent gate establishes the current final join.

The independent code review is clean and ASVS1/high security closes19/19 authored threats at the exact committed gate/test bytes. Final gate controls cover46 standard-library Node cases, including unique report keys, independently attributed input-byte corruption and source edit/revert history. Those synthetic controls establish validator consistency, not log authentication. Actual GoJSON captures are distinct from synthetic fixtures.

The M007 manifest retains106 process rows, including39 inherited M006 rows, and17 required control roots with693 exact events. The old480-event count belongs to the failed freeze history. Full producer/optimization/host executions were not run locally. Changed native and mutation test parents remain explicit Phase38 obligations; historical receipts are not relabeled current passes.

## Failed hosted attempt and authority

Freeze24cfc63461f9438a275e405c264688d7cb032dd8/run38991888297/attempt1 remains failed history: four required jobs failed,27 Linux roots and25 macOS roots failed, and race did not run. Retained ZIP digests, logs and observations remain in the failed-freeze directory. No retry of that deterministic failed freeze or successful current hosted result is claimed.

The new freeze must include finalized planning metadata before selection and use the final code digest. Old approval for24cfc634 was consumed and cannot authorize another SHA. No37.2 remote write or new freeze is authorized by this audit. EVD-17 stays unchecked/Pending until the successful same-attempt hosted evidence and final planning-only retained-byte gate pass.

## Living capability and seed transition

The seven-field top-three capability table in37.2-CONTEXT remains the scoped recommendation: existing CRC/checksum/helper programs with final two-host receipts; proposed wc/longest_line shared-module program; bounded fixed-schema key=value checker. Final hosted receipts remain first because they close the current runnable consumers. No next-milestone requirement is promoted.

z1g remains dormant for QueryCommandFile/source search and CRC-helper review without a measured navigation gap; trz remains dormant for readApplicationCapture/replay and diagnosis now explained by source/logs; z1s remains dormant for syntax.Format/checked-source review without contested source form. The Dashbit appraisal remains historical. No scheduler, dependency, backend or general planning framework was introduced.

## Required next actions

Bind this actual audit's bytes in the current ledger, run the final gate and reconcile canonical covered-input fingerprints. Then select the committed, validated Phase38 replacement freeze and bind its preparation markers. Keep the existing full/race/native/producer residuals in the hosted lane. Select and verify the actual replacement freeze before presenting the concrete remote checkpoint. Archive only after EVD-17 is complete.

Verdict: READY_FOR_PHASE38
Open implementation blockers: 0
Requirement status: gaps_found 18/19
Only pending requirement: EVD-17

```phase372-acceptance
{
  "schema": "phase372.acceptance/1",
  "kind": "audit",
  "status": "ready_for_phase38",
  "source_sha": "ca5f78a40eb7640b016a8f0a040044f3c1377171",
  "codedigest": "9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3",
  "producer": "gsd-audit-milestone M007 replacement-freeze aggregation with independent incremental integration audit",
  "open_findings": [],
  "expected_pending_requirements": [
    "EVD-17"
  ],
  "threats": []
}
```

## Replacement-freeze audit amendment — 2026-10-17

Independent integration review carries forward seven wired seams and five product flows after verifying the sole bcfc→ca5f code delta is the Phase38 test wrapper. The old host-dependent missing-Go assertion is removed; the isolated refusal remains, and the real capture now requires the actual supported host label. Independent review is clear; Phase38 preparation security closes7/7 and incremental Phase37.2 security retains19/19 dispositions. All46finite gate controls passed after the change. These new observations do not relabel historical engine/optimization/hosted receipts or promote the four partial parent scopes.

Three-source requirement joins remain18satisfied/19total:15direct summary joins,3documented manual owner/consumer joins and onlyEVD-17pending exclusivelyPhase38. No unintended orphan, implementation blocker or new language requirement was found. The previous canonical audit bytes are preserved in PRE-REFREEZE-MILESTONE-AUDIT.md; its initial pending-finalization wording remains historical. The actual-SHA checkpoint remains mandatory.

## Replacement actual-freeze source-equivalence binding — 2026-10-17

The preparation marker now binds actual freeze `cdd959fd77ce285c5770172c51e1530ead9968de` to inspected/executed code source `ca5f78a40eb7640b016a8f0a040044f3c1377171`, with identical canonical codedigest `9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3`. Every intervening commit changes planning metadata only and excludes protected config; the freeze tree contains status:validated preparation. Reviews, executions and the phase372 acceptance block retain their real source identity; this is a checked source-equivalence binding, not rerun or relabeled evidence. Earlier actual-freeze sections remain historical. Final hosted approval/execution/binding and EVD-17 remain pending.
