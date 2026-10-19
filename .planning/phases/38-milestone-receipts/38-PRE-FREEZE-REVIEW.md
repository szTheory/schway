---
phase: 38-milestone-receipts
reviewed: 2026-10-19T03:47:37Z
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
source_sha: 7a5761040850e085c4a783396eb624db240f5bf9
codedigest: 096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a
source_hashes:
  .github/workflows/ci.yml: a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b
  scripts/verify-phase32.sh: bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece
  scripts/check-milestone-binding.sh: 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba
  testdata/receipts/M007.manifest: 5a110d3c4c8fa64a7287da2398e685c1b6eb5cdef1080308be5117fdf8a14690
  internal/compiler/session/session_phase38_receipts_test.go: 81acdb6bd67d88f6ba764e8bf4bf6bf8ab5a6cf014b25a523580e723f86964e3
  internal/compiler/interp/interp_phase37_test.go: 697c2d00a928ea1cb025ba437ca1ba14cb52133034dcacbc15454b52949a3f0c
  testdata/phase16/public-emitter-consumers.json: 5caddec4798337ef6d2679ab00656d5e13a8b19c5b8221df781ccb74680bc124
findings:
  critical: 0
  warning: 0
  info: 0
  total: 0
status: clean
---
<!-- phase38-preparation/1 kind=review source_sha=1058d299827867b21f7ef0edeeda9f47fa7e5e76 codedigest=096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a disposition=clear -->

# Phase 38: Pre-freeze Code Review

**Reviewed:** 2026-10-19T03:47:37Z
**Depth:** standard
**Files Reviewed:** 7 source bindings; current delta is 2 files
**Status:** clean

## Summary

This independent incremental review covers the two-file correction from the code reviewed at `83dc33cfbe469e770b30f679b946409f32776b81` and frozen at `5e0cd0ee897914650e4ecb232f19bb6670bc72a5` to current source `7a5761040850e085c4a783396eb624db240f5bf9`. Commit `cb052ae197ca44ad630d1788c016d4355b127c54` adds the closed C-generation inventory oracle and its controls; `7a576104` removes three phantom direct counted-reason lane rows. Current source hashes and canonical digest were inspected. The latest dated validation and Plan01 summary amendments were read. This is a bounded incremental review, not a new broad review.

## Narrative Findings (AI reviewer)

No current findings. Independent source enumeration confirms exactly 94 C-generation names: 77 under `TestPhase371CountedDefectReasonBytes`, 4 under `TestPhase371NoCallScalarDefectNativeConformance`, and 13 under `TestPhase33ScalarExplicitDefectShells`. Counted-reason lanes occur below witness/reason, with all three lanes for the first four reasons and O0 for the remaining four. Scalar explicit-defect lanes occur below entry/helper and native. The new closed oracle matches those source declarations and the entire manifest inventory, rejecting extra, absent and duplicate names.

Three inline negative controls exercise a phantom direct lane, removal of the entire no-call subtree and duplication of a real counted-reason row. The selected actual counted-reason source capture independently checks root/no_call/ascii/O0 nesting. It also executes the selected reason's application check and the parent's unconditional sanitizer code; it does not execute the full 94-name matrix. Existing actual NUL and no-call O0 comparisons remain intact. The existing final phase371-session join still compares all 32 source names, independently checked during this review.

The manifest removes exactly `TestPhase371CountedDefectReasonBytes/O0`, `/O3` and `/O3-LTO`: 800 to 797 total events and 97 to 94 phase371-cgen events. The other 16 inventories, including 361 crc-public events, remain unchanged. The 17 roots, 106 distinct cases, 119 reached bindings, 10 structured declarations and 39 inherited M006 rows are preserved. Production semantics, producer/binder/gate/workflow, registry/classifications, original golden/fixture answers, classifier/debt/frontier/floor and dependencies are unchanged.

The earlier 83dc assessment checked the missing no-call O0 subtree but missed three phantom siblings under the counted-reason root. Its partial source projection did not establish the complete C-generation tree. That historical review limitation is preserved here; the reached new RED and closed oracle address it directly. Earlier NUL CR-01 diagnosis and original reviewer-executed witness remain in `51ca0bdd`, with their existing closure unchanged.

Verdict: PASS
Open findings: 0

## Validation

The following are parent/executor executions independently inspected here. This reviewer ran no Go or Node tests.

- `/tmp/schway-phase38-phantom-tree-red.jsonl` reaches the new 94-name oracle before the manifest correction: 1 selected name, 9 events, 1,806ms, and exactly the three phantom rows reported as unexpected with no missing names.
- `/tmp/schway-phase38-phantom-tree-green.jsonl` records 1 name/8 events in 10,338ms with no fail/skip. Its HEAD is cb052ae1 with corrected working bytes subsequently committed as 7a576104; it is not relabeled as a post-commit execution.
- At committed 7a576104, `/tmp/schway-phase38-closed-tree-protocol.jsonl` records 10 names/44 events in 15,156ms, no fail/skip/stderr. This combines ManifestConsumerBindings with only unavailable-Go, available-Go and inventory-protocol producer children, including the selected real NUL/no-call/counted source joins.
- `/tmp/schway-phase372-closed-tree-refreeze/refreeze-summary.json` records all 24 trusted fixed-spec captures at the current source/digest: 198 names, 958 events, 32,479ms summed child elapsed and no fail/skip/stderr. This reviewer compared every raw capture and sidecar against the ledger's embedded bytes, hashes, argv and input/source identity; they agree. The ledger retains 54 fixed inputs and the same 23 full-selected plus four partial root dispositions.
- `/tmp/schway-phase38-closed-tree-node.tap` records 46 passed, 0 failed/skipped, 31,086.48525ms. `/tmp/schway-phase38-closed-tree-input.json` aggregates the inspected current observations.

This review also decoded the actual first 15 control event streams in each retained 5e0cd0ee hosted aggregate log. All 671 required names per host have the exact run/pass pairs, no duplicates and no fail/skip; all match the unchanged current inventories. Static enumeration independently checks the remaining 94 C-generation and 32 session names, completing inspection of all 797 declarations without claiming a new full producer execution. Individual elapsed observations are not latency distributions.

## Historical scope and pending authority

The original 39-file review at `bcfc6c69db4f1bd9f47d37c80b4c2a5a80f7d094`, its six closures through `78a5fa2b797c8f16b674f3968bdca1d87666cab7` and bcfc6c69, and the ca5f78a4/bb42/83dc follow-ups retain their actual scope and source identities in repository history. Earlier reports at `6c9e9203`, `ac8105b3` and `51ca0bdd` remain historical. No earlier broad or native execution is transferred to 7a576104.

The three terminal failed attempts at 24cfc634, cdd959fd and 93f80a43 retain separate immutable archives. At 93f80a43 all four required jobs failed and neither race step ran. These historical results are distinct from the latest attempt.

Latest approved/pushed source `5e0cd0ee897914650e4ecb232f19bb6670bc72a5` ran as `39195111181/1`. The retained observation at `2026-10-19T03:44:45.705685+00:00` shows both aggregates completed with deterministic missing/partial phase371-cgen inventory failures after the 15 controls above. Both hosts' vet, build and full test steps passed; both race steps remained in progress and both checks jobs and the overall attempt remained in progress. This report makes no terminal or successful whole-attempt claim. The parent owns later terminal sealing. The approval is consumed; no retry or changed-source remote authority is granted.

Four partial parents—loader, census, producer and final—remain hosted obligations. This reviewer ran no full suite, race, whole-package, full producer, broad native optimization matrix, mutation-parent, capture-pressure or `TestPhase33CaptureReadBounded` check. The parent owns current report/audit hash joins, fresh 48-summary aggregation, fingerprints, closure-gate execution and a future actual-freeze binding. The passed review acceptance is not any of those results. EVD-17, complete successful same-attempt two-host evidence and final retained-byte ingest remain pending; Plan03 has not started.

## Preparation binding

The seven source hashes above bind current bytes; unchanged CI, producer, binder, interpreter and registry conclusions are carried from their earlier inspected scope. The existing contained staging-path clarification and Plan03 durable-ingest authority are unchanged. The preparation marker is provisional for inspected source 7a576104; no actual new freeze is claimed. The 5e0cd0ee source-equivalence binding and its later approval/run are historical.

---

_Reviewed: 2026-10-19T03:47:37Z_
_Reviewer: independent gsd-code-reviewer incremental invocation_
_Depth: standard_

## Actual terminal-corrective freeze binding — 2026-10-19

Preparation marker binds actual committed freeze 1058d299827867b21f7ef0edeeda9f47fa7e5e76 to inspected/executed source 7a5761040850e085c4a783396eb624db240f5bf9, identical canonical codedigest 096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a. Independently enumerated all-parent history from source tofreeze changes only planning paths and excludes protected config; committed digests agree. The freeze includes validated preparation and all seven current passed verification reports. Frontmatter/machine acceptance/executed captures retain real source identities and historical receipts. This source-equivalence binding is no rerun, no remote authorization and no successful hosted/final proof. Four failed freezes and consumed approvals remain immutable. New exact-SHA approval and whole same-attempt two-host full/race/producer plus durable final acceptance remain pending; EVD-17 stays Pending. The sealed5e0cd0ee/run39195111181/1 archive records both hosted full/race jobs passing and both aggregates failing the phantom C-generation inventory; these old-source results cannot satisfy this corrected freeze.
