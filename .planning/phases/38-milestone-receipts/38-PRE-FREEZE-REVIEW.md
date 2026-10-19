---
phase: 38-milestone-receipts
reviewed: 2026-10-19T00:57:36Z
depth: standard
files_reviewed: 7
files_reviewed_list:
  - .github/workflows/ci.yml
  - scripts/verify-phase32.sh
  - scripts/check-milestone-binding.sh
  - testdata/receipts/M007.manifest
  - internal/compiler/session/session_phase38_receipts_test.go
  - internal/compiler/interp/interp_phase37_test.go
  - testdata/phase16/public-emitter-consumers.json
source_sha: 83dc33cfbe469e770b30f679b946409f32776b81
codedigest: 0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3
source_hashes:
  .github/workflows/ci.yml: a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b
  scripts/verify-phase32.sh: bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece
  scripts/check-milestone-binding.sh: 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba
  testdata/receipts/M007.manifest: f3ffc0bf2ef138bdfe10454a4f3765b0a7cc28b33f78c77c5f93ded380422f74
  internal/compiler/session/session_phase38_receipts_test.go: 6c383446eab5e7027b8690bec32454f172ae33894f49ebe7db8e0b2d5266e7d1
  internal/compiler/interp/interp_phase37_test.go: 697c2d00a928ea1cb025ba437ca1ba14cb52133034dcacbc15454b52949a3f0c
  testdata/phase16/public-emitter-consumers.json: 5caddec4798337ef6d2679ab00656d5e13a8b19c5b8221df781ccb74680bc124
findings:
  critical: 0
  warning: 0
  info: 0
  total: 0
status: clean
---
<!-- phase38-preparation/1 kind=review source_sha=5e0cd0ee897914650e4ecb232f19bb6670bc72a5 codedigest=0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3 disposition=clear -->

# Phase 38: Pre-freeze Code Review

**Reviewed:** 2026-10-19T00:57:36Z
**Depth:** standard
**Files Reviewed:** 7 source bindings; incremental inspection covers 3 changed source files and 2 active-document notation corrections
**Status:** clean

## Summary

This independent incremental review assesses the correction from `bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24` to `83dc33cfbe469e770b30f679b946409f32776b81`. The manifest adds the three real no-call C-generation lane events, the regression compares actual O0 source Go JSON and checks exact lane multiplicity, and the emitter registry refreshes eleven line coordinates. The two active-document corrections in `37.2-HARNESS-COMPAT-TRIAGE.md` and `37.2-VERIFICATION.md` were also inspected. The seven hashes above and canonical code digest were checked against current bytes. Unchanged CI, producer, binder and interpreter bindings retain their earlier review conclusions; this is not a new broad review.

## Narrative Findings (AI reviewer)

No open findings in the incremental scope. `TestPhase371NoCallScalarDefectNativeConformance` declares exactly O0, O3 and O3-LTO in `internal/compiler/cgen/cgen_phase371_legacy_defect_test.go`. The new source comparison selects the root and O0, whose child body declares no further tests. It compares the exact observed root/O0 names with that manifest projection; all three literal lane rows must independently occur exactly once. The added check uses the existing bounded source-capture helper and does not execute the counted-reason parent or the full optimization matrix.

The manifest delta contains exactly those three additions and no removals: 797 to 800 events, with phase371-cgen increasing from 94 to 97. All other 16 inventories, including 361 crc-public events, remain unchanged. The 17 root declarations, 106 distinct cases, 119 reached bindings, 10 structured declarations and 39 inherited M006 rows are retained. The prior NUL compound-name repair remains intact.

The registry still has 127 entries in the same order with identical call identities, classifications and witnesses after removing line-number suffixes. Each of its eleven changed coordinates resolves to the stated current emitter call. The document amendments replace invalid illustrative notation and flatten alternatives without changing selected test names or historical execution claims. No production/compiler semantics, workflow, gate, classifier, debt register, pinned frontier, corpus floor, original golden or independent fixture answer changes in this correction. Producer and binder continue to require real run/pass pairs and reject failures, skips, missing/duplicate names and malformed package lifecycles.

Verdict: PASS
Open findings: 0

## Validation and limits

This reviewer performed source/diff/hash inspection and independently checked the retained captures below. No additional Go or Node tests were executed by this reviewer. Parent/executor executions retain their actual source and execution attribution.

- `/tmp/schway-phase38-cgen-lanes-red.jsonl` reaches the O0 source comparison and rejects the old inventory: the manifest contains only the root while real source emits the root and O0. The intermediate corrected capture `/tmp/schway-phase38-cgen-lanes-green.jsonl` has 1 root, 8 events and a successful package terminal in 7.632s; it predates the unrelated registry correction and is not relabeled as a new 83dc execution.
- `/tmp/schway-phase38-hosted-guards-green.jsonl` records the 15 selected guard roots and their existing controls against working bytes subsequently committed at 83dc: 72 run/pass names, 1,833 events, 2.717s, no failure or skip. Inspection confirms registry, reconciliation and groundedness controls were reached.
- At committed source 83dc, `/tmp/schway-phase38-terminal-manifest-protocol.jsonl` records 10 names, 44 events and a successful package terminal in 11.708s, with no failure or skip. It includes the actual NUL and new O0 source comparisons and only the selected unavailable-Go, available-Go and inventory-protocol children of the producer parent.
- `/tmp/schway-phase372-terminal-refreeze/refreeze-summary.json` records all 24 trusted fixed-spec captures at 83dc and the current code digest: 198 names, 958 events and 27,621ms summed child elapsed. This reviewer compared every raw stdout/stderr file and sidecar with the ledger's embedded capture bytes, hashes, argv, input identity and source binding; all agree, with no fail/skip/stderr. `/tmp/schway-phase372-terminal-node.tap` records 46 passed, 0 failed/skipped in 26,653.671125ms.

The earlier broad Phase 37.2 review at bcfc6c69 and the bb42 NUL correction review remain historical. CR-01's diagnosis and original reviewer-executed NUL witness remain preserved in `51ca0bdd`; its closure is unchanged. The dc3cb1b8 interpreter and paired empty/crc32 captures remain historical source-equivalent evidence for unchanged targets.

The four partial scopes—loader, census, producer and final—remain bounded and pending Phase 38. The parent still owns acceptance-report hash joins, the fresh 48-summary audit, fingerprint refreshes, current closure-gate execution and actual replacement-freeze binding. This clear review is not their verdict. No full suite, race, whole-package, full producer, broad native optimization, mutation-parent, capture-pressure or `TestPhase33CaptureReadBounded` run was performed by this reviewer. Recorded durations are individual observations.

## Hosted history and authority

Failed run `39181251608/1` at `93f80a43e57ce505209f5805d822ce40bdaad018` is sealed under `38-FAILED-FREEZE-93f80a43`. All four required jobs failed: Linux checks report the emitter registry plus three reconciliation/groundedness roots; macOS checks report the emitter registry only. Race steps were not run. Both aggregates passed 15 controls before rejecting the missing no-call O0 event. These failures are historical, not successful receipt evidence.

The earlier failed archives `38-FAILED-FREEZE-24cfc634` and `38-FAILED-FREEZE-cdd959fd` remain unchanged. Their approvals and the 93f80a43 approval are consumed; this review grants no retry or new remote authority. EVD-17, one complete successful same-attempt Ubuntu/macOS run and final retained-byte ingest remain pending.

The existing 38-02 path clarification continues to require private downloads, bounded repository-relative staged copies with equal hashes, unchanged contained-path checks and Plan03 durable ingest/final authority. The preparation marker above is provisional for inspected source 83dc. The parent must bind an actual future freeze only after the remaining current metadata joins; it does not claim that freeze already exists.

---

_Reviewed: 2026-10-19T00:57:36Z_
_Reviewer: independent gsd-code-reviewer incremental invocation_
_Depth: standard_

## Actual terminal-corrective freeze binding — 2026-10-19

Preparation marker binds actual committed freeze 5e0cd0ee897914650e4ecb232f19bb6670bc72a5 to inspected/executed source 83dc33cfbe469e770b30f679b946409f32776b81, identical canonical codedigest 0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3. Independently enumerated all-parent history from source tofreeze changes only planning paths and excludes protected config; committed digests agree. The freeze includes validated preparation and all seven current passed verification reports. Frontmatter/machine acceptance/executed captures retain real source identities and historical receipts. This source-equivalence binding is no rerun, no remote authorization and no successful hosted/final proof. Three failed freezes and consumed approvals remain immutable. New exact-SHA approval and whole same-attempt two-host full/race/producer plus durable final acceptance remain pending; EVD-17 stays Pending.
