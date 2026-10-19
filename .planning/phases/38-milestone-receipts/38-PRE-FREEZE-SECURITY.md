---
phase: 38-milestone-receipts
status: verified
scope: plan-01-preparation-and-implemented-final-gates
threats_open: 0
threats_total: 7
threats_closed: 7
asvs_level: 1
block_on: high
source_sha: bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24
codedigest: 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b
created: "2026-10-19"
---
<!-- phase38-preparation/1 kind=security source_sha=93f80a43e57ce505209f5805d822ce40bdaad018 codedigest=860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b disposition=secured -->

# Phase38 corrected preparation security

Independent typed auditor phase38_second_refreeze_security returns SECURED7/7 preparation, ASVS1/high, after inspecting the actual two-file correction of T-38-01. The earlier OPENfinding and independent review/integration blockers atdc3 are retained in commit51ca0bdd. The source is bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24, codedigest 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b. This verifies implemented preparation; successful hosted provenance and EVD-17 remain pending.

| Threat | Severity | Disposition | Status | Verified mitigation |
|---|---|---|---|---|
| T-38-01 | high | mitigate | CLOSED | Exactly12 phantom NUL prefixes removed; consumer-derived compound exclusions and actual NUL source-GoJSON comparison;797events/361crc-public,106cases,119reached,17roots,39inherited |
| T-38-02 | high | mitigate | CLOSED | Exact run/log/attempt/job/artifact checks unchanged; source/head binding and supported host labels retained |
| T-38-03 | high | mitigate | CLOSED | Protected config, all-parent digest/planning history, worktree and actual final candidate controls unchanged |
| T-38-04 | high | mitigate | CLOSED | Strict bounded metadata, duplicate/type/integer checks, contained paths and symlink refusal retained; Plan02 private-to-planning staging preserves these boundaries |
| T-38-05 | high | mitigate | CLOSED | Workflow pipefail/upload and bounded extracted-pipeline controls unchanged |
| T-38-06 | medium | mitigate | CLOSED | Finite selectors, deadlines and separate output bounds unchanged |
| T-38-SC | high | mitigate | CLOSED | No new dependency or package installation |

The auditor independently inspected parent/executor captures: RED rejects both invented ancestors and source event mismatch; GREEN passes the corrected manifest. New committed-source manifest/protocol capture passes10names/44events in19.015s with no fail/skip/stderr. All24fixed closure captures passed at this source:198run/pass names,958events,42,747ms summed child elapsed. The finite Node suite passed46/46,0failed/0skipped,40,778.983959ms. These are attributed executions, not auditor reruns or feedback-latency distributions. Actual auditor operations were read-only diff/source/hash/capture comparisons.

| Scoped file | Actual SHA256 |
|---|---|
| .github/workflows/ci.yml | a8a913b4adfa36970bfd953e44ef541460acb302a9bfb78c75ddb05dc5b12c3b |
| scripts/verify-phase32.sh | bffa9aeff47c7b9ba8393d73944f4203fabd926631e089f052f9165940e1eece |
| scripts/check-milestone-binding.sh | 75798169c4a59b66233632cefeb141e4034f09524a4375723e45b9a166c7dfba |
| testdata/receipts/M007.manifest | 1d502cd73332ccdac52b2daa1883e56cfee868897092793c29b4816a362285da |
| internal/compiler/session/session_phase38_receipts_test.go | 62405c947503d8d29791e925ca0a66eab22c09c3c9ef5e101729e0940dc1e648 |
| internal/compiler/interp/interp_phase37_test.go | 697c2d00a928ea1cb025ba437ca1ba14cb52133034dcacbc15454b52949a3f0c |

The closure auditor retains all19 authored Phase37.2 dispositions, including the explicit T-372-SC accepted-risk rationale, with unchanged gate/test bytes. No unregistered flag or new risk acceptance. Source-bound ledger acceptance hashes/audit/fingerprints and actual freeze remain separate finalization steps; no current joined-gate pass is claimed here. Both failed freezes remain immutable, current authorization is consumed, and no deterministic retry was performed. Four partial parents and expensive native/mutation/full/race/producer lanes remain hosted. Config/lock/cache/private sibling remain untouched.

## Actual corrective freeze source-equivalence binding — 2026-10-19

Preparation marker binds actual committed freeze 93f80a43e57ce505209f5805d822ce40bdaad018 to inspected/executed code source bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24, identical canonical codedigest 860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b. Actual all-parent history between these commits changes only .planning paths and excludes protected config. The freeze contains validated preparation and seven current passed verification reports. Frontmatter, acceptance blocks and executed receipts retain their real source/execution identity; this binding does not rerun/relabel evidence or authorize a remote action. New exact-SHA approval, successful complete hosted evidence and final retained-byte acceptance remain pending; both failed freezes and consumed approvals remain historical.
