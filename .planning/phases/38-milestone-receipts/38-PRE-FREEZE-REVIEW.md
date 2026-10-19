---
phase: 38-milestone-receipts
reviewed: 2026-10-19T00:01:57Z
depth: standard
files_reviewed: 6
files_reviewed_list:
  - .github/workflows/ci.yml
  - scripts/verify-phase32.sh
  - scripts/check-milestone-binding.sh
  - testdata/receipts/M007.manifest
  - internal/compiler/session/session_phase38_receipts_test.go
  - internal/compiler/interp/interp_phase37_test.go
source_sha: dc3cb1b86e8ac8de2e657b99f96695d2485cf26f
codedigest: e21e5f9527481a47c2636a8e169c3fea017502f1791c84ab5af0570305c52da3
source_hashes:
  .github/workflows/ci.yml: a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b
  scripts/verify-phase32.sh: bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece
  scripts/check-milestone-binding.sh: 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba
  testdata/receipts/M007.manifest: 65a81986e0af7fafc9088455be0a1fed77706aab76351e71516c292c54be36be
  internal/compiler/session/session_phase38_receipts_test.go: f1a9a69bc94ab6cbb5deea23aeb45441b94c2e7e9c5b737a09f97e46d1716ee4
  internal/compiler/interp/interp_phase37_test.go: 697c2d00a928ea1cb025ba437ca1ba14cb52133034dcacbc15454b52949a3f0c
findings:
  critical: 1
  warning: 0
  info: 0
  total: 1
status: issues_found
---
<!-- phase38-preparation/1 kind=review source_sha=dc3cb1b86e8ac8de2e657b99f96695d2485cf26f codedigest=e21e5f9527481a47c2636a8e169c3fea017502f1791c84ab5af0570305c52da3 disposition=blocked -->

# Phase 38: Pre-freeze Code Review

**Reviewed:** 2026-10-19T00:01:57Z
**Depth:** standard
**Files Reviewed:** 6 (three changed files plus three unchanged receipt contracts)
**Status:** issues_found — BLOCKER CR-01

## Summary

This independent corrective review assesses the three source changes from failed freeze `cdd959fd77ce285c5770172c51e1530ead9968de` to `dc3cb1b86e8ac8de2e657b99f96695d2485cf26f`: the unused interpreter-test import removal, 116 added CRC event rows, and the ancestry regression. CI, the producer, and the binding checker remain byte-identical; their hashes and the three changed file hashes are recorded above. The original broad Phase 37.2 review and prior Phase 38 reviews remain historical, not a fresh broad re-review at this source.

The import correction has test-aware compilation evidence and the normal nested `/empty/crc32` event is restored. However, 12 of the 116 added names do not correspond to any `testing.T`. The new regression mistakes the NUL helper's compound `T.Run` names for nested subtests and therefore passes an impossible producer inventory. This source must not be frozen or dispatched before CR-01 is corrected and independently re-reviewed.

All 17 control inventories were inspected. They contain 809 event rows: guide 1, route-audit 15, codedigest 7, receipt-rules 31, crc-public 373, helper-answers 16, helper-optimization 17, public-helper 5, bitwise-public 5, bitwise-optimization 133, bitwise-shift 10, bitwise-syntax 4, bitwise-session 6, crc-physical 7, phase371-executionpeer 53, phase371-cgen 94, phase371-session 32. The 17 root declarations, 106 distinct case rows, 119 reached bindings and 10 structured declarations are byte-identical to the failed freeze; all 39 inherited M006 case rows remain. The other 16 event inventories are unchanged. Removing the 12 phantom rows would leave 797 total events, with 361 in crc-public and 104 real additions.

## Narrative Findings (AI reviewer)

## Critical Issues

### CR-01: BLOCKER — NUL compound names are registered as nonexistent ancestor events

**File:** `/Users/dev/projects/schway/testdata/receipts/M007.manifest:721-732`

**Related source:** `/Users/dev/projects/schway/internal/compiler/session/session_phase38_receipts_test.go:182-198`; `/Users/dev/projects/schway/cmd/schway/main_phase37_matrix_test.go:239-242`; `/Users/dev/projects/schway/scripts/verify-phase32.sh:396-398`; `/Users/dev/projects/schway/scripts/check-milestone-binding.sh:343-345`.

**Issue:** `phase37RunDirectNULControls` calls `t.Run(consumer.ID + "/" + engine + "/direct-public-dispatch", ...)` once. Go emits the complete compound name only; it does not emit separate consumer or engine subtests. The 12 new rows nevertheless require both nonexistent levels for all four consumers. Both producer and binder demand exactly one run and pass for every declared name, so a genuinely successful complete crc-public run must fail inventory validation. The new regression's compound-prefix exceptions cover three other controls but omit these NUL names, making the current green ancestry test enforce the invalid rows.

**Evidence:** The reviewer executed the exact bounded selector `GOCACHE=/tmp/ai-lang-verification-gocache go test -json -count=1 -timeout=45s -run '^TestPhase37PublicFileMatrix$/^nul-direct-dispatch$' ./cmd/schway` at the reviewed source. It exited 0 with 10 run names, 44 JSON events, package elapsed 0.355s, and no failed/skipped events or stderr. The names are the root, `/nul-direct-dispatch`, and eight complete `/{consumer}/{engine}/direct-public-dispatch` leaves. None of lines 721-732 appears. This is direct source and execution evidence, not an inference from the prior hosted failure.

**Fix:** Remove exactly these 12 phantom event rows while retaining the 104 real nested additions and all eight full dispatch leaves. Add the source-confirmed four consumer prefixes and eight engine prefixes under `crc-public` to the ancestry test's compound-name exceptions, or derive those prefixes from an explicit compound-name declaration. Require that the relevant full leaves exist and that the phantom ancestors are absent. Add a bounded exact NUL source-JSON comparison so this branch cannot pass solely through inventory self-consistency. Keep producer/binder missing, skip, failure, duplicate and package-lifecycle checks intact.

## Validation and limits

**Reviewer execution:** the exact NUL selector above. Its first invocation did not execute tests because the default Go cache was outside the writable sandbox; the successful invocation used the existing explicit writable cache. No full, race, whole-package, full producer, native optimization, mutation-parent, capture-pressure or `TestPhase33CaptureReadBounded` run was performed.

**Parent/executor executions, inspected rather than rerun:** `/tmp/schway-phase38-interp-import-fix.jsonl` contains 8 names and 36 events, including a successful interpreter test-package terminal event; this compiles the corrected test import. `/tmp/schway-phase38-crc-empty-paired.jsonl` contains 5 names and 24 events with both interpreter and native empty/crc32 leaves succeeding. The earlier one-engine selector failed parent parity because it excluded native and remains superseded historical evidence. `/tmp/phase38-manifest-red.json` fails the preliminary ancestry check; `/tmp/phase38-manifest-final.json` passes the final test with 1 name and 8 events in 11.413s, but does not compare NUL source events and does not refute CR-01.

The parent/executor's `/tmp/schway-phase372-second-refreeze/refreeze-summary.json` binds 24 captures to dc3cb1b8 and this codedigest: 198 names, 958 events, 45,814 ms summed child elapsed. The corresponding Node TAP reports 46 passed, 0 failed/skipped in 43,654.454042 ms. These scoped passing receipts do not establish whole-control inventory correctness. The closure ledger's acceptance hash rebind, current gate execution, audit and replacement freeze remain pending.

## Hosted history and execution-path clarification

Hosted run `39177462726/1` at cdd959fd is preserved in `38-FAILED-FREEZE-cdd959fd`: both checks jobs failed on unused `os/exec`, and both aggregate jobs rejected missing `/empty/crc32`. These were deterministic failures; no new-SHA hosted run or retry was performed or authorized by this review. The current blocker is an independently discovered defect in the attempted correction.

The dated 38-02 execution-path clarification preserves the existing repository-contained path contract: private downloads remain private, three bounded relevant inputs are copied to a unique temporary planning directory, byte hashes are compared against the originals, and run-mode uses those actual relative staging paths. Plan03 still owns durable ingest, actual ingest-base identity and final mode. This resolves the non-executable absolute-path example without weakening the checker or granting final receipt authority.

## Historical review bindings

The prior ca5f78a4 review and cdd959fd source-equivalence binding apply to codedigest `9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3` only and remain in Git history. They do not accept the changed dc3cb1b8 source. The preparation marker above is provisional and blocked; no replacement actual freeze is asserted.

---

_Reviewed: 2026-10-19T00:01:57Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_
