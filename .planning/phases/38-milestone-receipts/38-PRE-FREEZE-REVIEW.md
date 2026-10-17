---
phase: 38-milestone-receipts
reviewed: 2026-10-17T07:53:09Z
depth: standard
files_reviewed: 5
files_reviewed_list:
  - .github/workflows/ci.yml
  - scripts/verify-phase32.sh
  - scripts/check-milestone-binding.sh
  - testdata/receipts/M007.manifest
  - internal/compiler/session/session_phase38_receipts_test.go
source_sha: bcfc6c69db4f1bd9f47d37c80b4c2a5a80f7d094
codedigest: 1d58d24bc7ca388d1be73c0661f59fdfdbc273834ab1499d95308aa92eb36e41
source_hashes:
  .github/workflows/ci.yml: a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b
  scripts/verify-phase32.sh: bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece
  scripts/check-milestone-binding.sh: 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba
  testdata/receipts/M007.manifest: fde128e171caf583cffd1ae5471c2d55104be811953ba444ff3388c48484ea53
  internal/compiler/session/session_phase38_receipts_test.go: b4cb4e5a09b7ea542399132bd4e23d602d52c2ae4a722141c665568ff66f3181
findings:
  critical: 1
  warning: 0
  info: 0
  total: 1
status: issues_found
---
<!-- phase38-preparation/1 kind=review source_sha=bcfc6c69db4f1bd9f47d37c80b4c2a5a80f7d094 codedigest=1d58d24bc7ca388d1be73c0661f59fdfdbc273834ab1499d95308aa92eb36e41 disposition=blocked -->

# Phase 38: Pre-freeze Code Review

**Reviewed:** 2026-10-17T07:53:09Z
**Depth:** standard
**Files Reviewed:** 5
**Status:** issues_found

## Summary

The scoped source at `bcfc6c69db4f1bd9f47d37c80b4c2a5a80f7d094` has codedigest `1d58d24bc7ca388d1be73c0661f59fdfdbc273834ab1499d95308aa92eb36e41`. The checkout's five scoped files match that source; current `HEAD` is the planning descendant `50f761658deb3569f101c70cc0883b764e3fe245`. The manifest inspection found 17 roots, 693 event rows, 106 process cases, and all 39 inherited M006 rows. The prior source-bound report remains in Git history.

One blocker remains in the changed session test file. Previously recorded full Linux workflow run `38991888297/1` at source `24cfc63461f9438a275e405c264688d7cb032dd8` failed `TestPhase38ProducerInventoryControls` because its `/usr/bin:/bin` PATH still resolved Go and the probe passed. The current test retains that exact path-dependent assertion at lines 389–391. The newly added isolated `go-unavailable` subtest at lines 313–341 does not remove the old assertion.

**Inspection:** all five scoped files were read; only the manifest and session test differ from review base `06e72dda0addd2744106e22ef35fec539337999b`. Their current SHA-256 values are recorded above.
**Historical evidence:** the Phase 37.2 summary reports 24 bounded Go JSON captures and a 46-passing Node closure suite followed by a passing real ledger gate; these were inspected as prior receipts and were not rerun. The Phase 38 failed-run index records Linux job `117275868053` failing the same missing-Go assertion with exit 0 and `phase38 probe result status=pass`. No hosted-green run or remote approval is established at this source.
**New execution:** no Go, shell, producer, native, race, or hosted checks were run for this review.

## Narrative Findings (AI reviewer)

### CR-01: [BLOCKER] Linux test suite retains a host-dependent missing-Go assertion

**File:** `internal/compiler/session/session_phase38_receipts_test.go:389-391`
**Issue:** The test sets `PATH=/usr/bin:/bin` and assumes that Go is unavailable. The preserved Linux workflow failure proves that this path resolves Go on the hosted runner: the probe exited 0 and printed `phase38 probe result status=pass`, so the assertion expecting `unavailable_tool_go` fails. The current source still executes the same assertion in the full Go test suite. The separate `go-unavailable` subtest constructs a private PATH containing only `sh` and already tests the intended refusal without relying on runner layout.

**Fix:** Remove the duplicate `missingGo` invocation and assertion, or replace its environment with the isolated `sh`-only PATH setup from the `go-unavailable` subtest. Keep one deterministic unavailable-Go control.

---

_Reviewed: 2026-10-17T07:53:09Z_
_Reviewer: the agent (gsd-code-reviewer)_
_Depth: standard_
