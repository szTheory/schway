---
phase: 38-milestone-receipts
reviewed: 2026-10-19T00:07:01Z
depth: standard
files_reviewed: 6
files_reviewed_list:
  - .github/workflows/ci.yml
  - scripts/verify-phase32.sh
  - scripts/check-milestone-binding.sh
  - testdata/receipts/M007.manifest
  - internal/compiler/session/session_phase38_receipts_test.go
  - internal/compiler/interp/interp_phase37_test.go
source_sha: bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24
codedigest: 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b
source_hashes:
  .github/workflows/ci.yml: a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b
  scripts/verify-phase32.sh: bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece
  scripts/check-milestone-binding.sh: 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba
  testdata/receipts/M007.manifest: 1d502cd73332ccdac52b2daa1883e56cfee868897092793c29b4816a362285da
  internal/compiler/session/session_phase38_receipts_test.go: 62405c947503d8d29791e925ca0a66eab22c09c3c9ef5e101729e0940dc1e648
  internal/compiler/interp/interp_phase37_test.go: 697c2d00a928ea1cb025ba437ca1ba14cb52133034dcacbc15454b52949a3f0c
findings:
  critical: 0
  warning: 0
  info: 0
  total: 0
status: clean
---
<!-- phase38-preparation/1 kind=review source_sha=93f80a43e57ce505209f5805d822ce40bdaad018 codedigest=860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b disposition=clear -->

# Phase 38: Pre-freeze Code Review

**Reviewed:** 2026-10-19T00:07:01Z
**Depth:** standard
**Files Reviewed:** 6 source bindings; current incremental review covers the two changed files
**Status:** clean

## Summary

This independent narrow re-review assesses the two-file correction from blocked source `dc3cb1b86e8ac8de2e657b99f96695d2485cf26f` to `bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24`: remove exactly the 12 phantom NUL event rows and teach the regression the actual compound-name shape, including an exact source-Go-JSON comparison. CI, producer, binder, interpreter tests and testsupport are unchanged from dc3cb1b8. The six source hashes above were checked against current bytes. The original broad Phase 37.2 review and earlier incremental reviews remain historical; this is not a fresh broad re-review.

CR-01 is closed. The test derives the four consumer and eight engine prefixes from the existing CRC consumer inventory, rejects these prefixes as standalone events, requires their full descendants, and compares the entire NUL branch against actual source events. This covers the defect independently of inventory self-consistency. The unchanged producer and binder still require every real event's run/pass pair and reject failure, skip, missing, duplicate and package-lifecycle violations. No open finding remains in the corrective scope.

The current manifest has 797 event rows, with 361 in crc-public and 104 real additions over the failed freeze's 693 events. The other 16 inventories remain unchanged: guide 1, route-audit 15, codedigest 7, receipt-rules 31, helper-answers 16, helper-optimization 17, public-helper 5, bitwise-public 5, bitwise-optimization 133, bitwise-shift 10, bitwise-syntax 4, bitwise-session 6, crc-physical 7, phase371-executionpeer 53, phase371-cgen 94, phase371-session 32. The 17 root declarations, 106 distinct case rows, 119 reached bindings, 10 structured declarations and 39 inherited M006 case rows are preserved byte-for-byte.

## Narrative Findings (AI reviewer)

No open findings. The BLOCKER CR-01 diagnosis, exact line references and original reviewer-executed 10-name/44-event NUL witness are preserved in committed review `51ca0bdd`. The fix is in test commit `2548a6d0` and manifest correction `bb42d9f8`; the full dispatch leaves and 104 real nested additions remain.

## Validation and limits

**Current review:** inspected the exact two-file delta, current source bindings and the parent/executor captures below. No additional test execution was needed for this narrow re-review. The previous reviewer NUL execution remains attributed to dc3cb1b8; it is not relabeled as a new execution. No full, race, whole-package, full producer, native optimization, mutation-parent, capture-pressure or `TestPhase33CaptureReadBounded` run was performed by this reviewer.

**Parent/executor executions, inspected rather than rerun:** `/tmp/schway-phase38-nul-manifest-red.jsonl` fails against the old 809-row manifest with all 12 phantom-parent diagnostics and an independent source-event mismatch. `/tmp/schway-phase38-nul-manifest-green.jsonl` passes the corrected test with 1 name and 8 events in 9.220s. At current committed source bb42d9f8, `/tmp/schway-phase38-final-manifest-protocol.jsonl` passes 10 names and 44 events in 19.015s with no fail/skip events or stderr. Its bounded selector is `^(TestPhase38ManifestConsumerBindings|TestPhase38ProducerInventoryControls)$/^(go-unavailable|go-available|inventory-protocol-controls)$`; it does not execute the full producer parent.

The parent/executor's `/tmp/schway-phase372-final-refreeze/refreeze-summary.json` binds 24 fixed trusted-spec captures to bb42d9f8 and this codedigest: 198 names, 958 events, 42,747 ms summed child elapsed. Their raw bytes are embedded in the ledger. `/tmp/schway-phase372-final-node.tap` reports 46 passed, 0 failed/skipped in 40,778.983959 ms. The dc3cb1b8 interpreter-test capture (8 names/36 events) and paired empty/crc32 capture (5 names/24 events) remain source-equivalent for their unchanged target and dependency files; neither is claimed as a fresh bb42d9f8 execution. The earlier one-engine parity failure remains historical and superseded by the paired capture. The closure acceptance hash rebind, current gate execution, final audit and replacement freeze remain pending.

## Hosted history and execution-path clarification

Hosted run `39177462726/1` at cdd959fd is preserved in `38-FAILED-FREEZE-cdd959fd`: both checks jobs failed on unused `os/exec`, and both aggregate jobs rejected missing `/empty/crc32`. These were deterministic failures; no new-SHA hosted run or retry was performed or authorized by this review. The independently discovered NUL correction defect was subsequently closed as recorded above. EVD-17 and final hosted authority remain pending.

The dated 38-02 execution-path clarification preserves the existing repository-contained path contract: private downloads remain private, three bounded relevant inputs are copied to a unique temporary planning directory, byte hashes are compared against the originals, and run-mode uses those actual relative staging paths. Plan03 still owns durable ingest, actual ingest-base identity and final mode. This resolves the non-executable absolute-path example without weakening the checker or granting final receipt authority.

## Historical review bindings

The prior ca5f78a4 review/cdd959fd equivalence binding and blocked dc3cb1b8 review remain in Git history with their actual source identities. The current marker binds inspected source bb42d9f8 provisionally; it does not claim an actual future freeze or a current closure-gate pass.

---

_Reviewed: 2026-10-19T00:07:01Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_

## Actual corrective freeze source-equivalence binding — 2026-10-19

Preparation marker binds actual committed freeze 93f80a43e57ce505209f5805d822ce40bdaad018 to inspected/executed code source bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24, identical canonical codedigest 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b. Actual all-parent history between these commits changes only .planning paths and excludes protected config. The freeze contains validated preparation and seven current passed verification reports. Frontmatter, acceptance blocks and executed receipts retain their real source/execution identity; this binding does not rerun/relabel evidence or authorize a remote action. New exact-SHA approval, successful complete hosted evidence and final retained-byte acceptance remain pending; both failed freezes and consumed approvals remain historical.
