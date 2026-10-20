---
phase: "39"
slug: scalar-longest-line
status: verified
threats_open: 0
asvs_level: 1
register_authored_at_plan_time: true
created: "2026-10-19"
---

# Phase 39 — Security verification

L1 source inspection and freshly executed bounded controls close all seven distinct
planned threats. T-39-SC is shared by both plan registers, counted once. High/critical
open findings block acceptance. No accepted risk or new authority is introduced.

| Threat | Severity | Disposition | Evidence | Status |
|---|---|---|---|---|
| T-39-01 | high | mitigate | Ordinary-source ByteView scan; acquire/view/call/return entry; BindingIdentity checks exact CRC adapter/header/manifest bytes and one imported implementation | closed |
| T-39-02 | high | mitigate | Fixed literal matrix on both engines and reached wrong-delimiter/final-suffix source mutants in PublicMutationControls; neither engine supplies the oracle | closed |
| T-39-03 | medium | mitigate | Phase28/30 live outcome and inertness roots plus current maturity census pass; frozen goldens unchanged | closed |
| T-39-04 | high | mitigate | FileRunOutcomes pins 65536 success,65537 refusal, missing and actually unreadable regular files, directory and opaque path; exact exit65/empty stdout/path-free stderr | closed |
| T-39-05 | high | mitigate | PhysicalCleanup observes actual allocation/free/close/read counters for success,cap,oversize,EIO,malloc-null and reaches missing-free/short-read mutants | closed |
| T-39-06 | high | mitigate | Phase34 and Phase36 independently validate exact two-path hash-pinned ledger and fourteen rejection controls each; old snapshot paths unchanged | closed |
| T-39-SC | high | mitigate | No package install, dependency or compiler semantic change; go.mod/go.sum unchanged against phase start | closed |

## Trust boundaries

CLI paths cross only the existing bounded FileBytes acquisition boundary. Checked
source receives a read-only borrowed view; the implicit owner release remains in the
existing checked route. Independent numeric literals, physical observer receipts and
closed source inventories answer separate questions. Tests use private adapter copies
for faults/mutations and snapshot the tracked sources/bindings.

## Evidence and limits

Fresh `/tmp/schway39-final-acceptance.jsonl`:139 RUN/PASS test names in three
packages; `/tmp/schway39-regression.jsonl`:2 RUN/PASS baseline roots. No fail,
skip or stderr. Source inspection confirms all three binding files match CRC32;
no M007 phase, archive, audit or historical testdata path changed. This is bounded
macOS development evidence, not a full/race or hosted/Linux receipt. Stable fixture
bytes and normal returns/failures do not establish concurrent file snapshots or
cleanup under cancellation/abrupt process death.

## Accepted risks

None. Out-of-scope guarantees are not accepted vulnerabilities.

## Audit trail

2026-10-19: plan-authored register, ASVS1 source/grep depth plus executed controls;
7 distinct threats closed,0 open. The workflow permits this L1 short circuit without
a deeper auditor when the authored mitigations are all present.
