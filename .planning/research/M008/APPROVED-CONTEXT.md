# Schway M008 Approved Kickoff Context

**Milestone name:** Composable Byte Scans and File Utilities

**Status:** Approved by the user’s “yes” response in the current conversation; promoted to canonical M008 requirements and roadmap on 2026-10-19.

**Decision date:** 2026-10-19

## Recommended scope

Deliver byte-defined `longest_line PATH`, then a reusable one-pass `scan(ByteView) -> ScanStats`, then full `wc PATH` using the same scan. Keep counting in ordinary Schway source and the trusted host adapter limited to bounded acquisition/release. Preserve the binding-specific 65,536-byte cap, exact existing acquisition errors, empty acquisition-failure stdout and exactly-once cleanup.

`longest_line` counts maximum bytes between LF delimiters, including an unterminated suffix; CR counts as a byte. `wc` prints LF count, runs outside ASCII whitespace bytes 9–13 and 32, and raw byte count as `LINES WORDS BYTES\n`, with no filename. Products are flat immutable U64-only complete values, constructed after scalar loops; explicit exported/imported type identity is required. Calls remain unary. Exact product syntax stays with Phase 40. Phase 40 must widen the existing file-owner route for a `ScanStats` helper result and U64 field projection, so the running utility can actually consume it. Phase 41 separately owns `PathToken -> Unit` and explicit writes with no implicit Unit output; precise write-failure/partial-output mapping must be resolved from source before route widening.

## Reviewable proposal

| Phase | Runnable result / obligation | Proposed allocation | Requirement count |
|-------|------------------------------|---------------------|-------------------|
| 39 | Scalar `longest_line` on the existing unary file/U64 route | 2 plans | 2 |
| 40 | Flat products/type imports and shared scan, with running `longest_line` refactor | 4 plans | 6 |
| 41 | File-backed Unit output and complete `wc` from the same scan | 4 plans | 5 |
| 42 | Final evidence after source/metadata/audit stabilization | 2 plans | 1 |

The full [requirements proposal](REQUIREMENTS-PROPOSAL.md) defines 14 IDs with single phase ownership. The [roadmap proposal](ROADMAP-PROPOSAL.md) gives dependencies, 2–5 observable criteria per phase, owners, launch gates and the retention/routing procedure. [Research synthesis](SUMMARY.md), [language findings](LANGUAGE.md) and [quality findings](QUALITY.md) explain the scope and independent controls.

Twelve plans is a review ceiling, not a validated estimate or permission to weaken safety. Every feature phase ends runnable. If complete planning exceeds it, review scope before widening: the honest smaller cut is scalar `longest_line` plus its guide/evidence; a completed product slice can be retained under revised scope while Unit/wc is deferred. Neither cut may claim this full two-consumer milestone. No silent requirement reduction, enabling-only split or automatic plan-count growth.

## Transition and retention exception

Keep M007 raw phase directories, preparation audit, final receipts, all four failed histories and older quick-task provenance at their exact paths. Narrowly skip new-milestone `phases.clear`; continue numbering at 39. Do not move phases, reset numbering, replay Phase 33 or restore retired root requirements. The SDK's stale Phase 33/7-of-8 projection is the known archived root-REQUIREMENTS lookup/completed-version parsing discrepancy; [archival presence evidence](../../milestones/vM007-CLOSEOUT/ARCHIVAL-PRESENCE.json) records its limits. At canonical artifact promotion, the orchestrator owns explicit M008 routing, `state.milestone-switch` and current phase-set reconciliation. The activation uses the SDK milestone-switch; M007 paths remain retained.

Preserve M007 archived wording and source-bound summaries. The current unary scan design supersedes the old arity-N forecast for these consumers only; its dated rationale is in LANGUAGE.md. B1/DX-06/D-13-02b remain at separate compilation. Unrelated metadata/test-seam repair is outside M008.

## Rolling direction and seed disposition

Immediate: run scalar `longest_line`. Near: compound that gain through one shared scan and `wc`. Mid: one bounded key=value checker only after a named tool/schema exists. Long: named-schema bounded JSON with explicit limits and errors. Full program/blocker/slice/guarantee/evidence/owner/priority rows are in the roadmap proposal; no new backend or ecosystem is required.

Retain z1g dormant at `QueryCommandFile`/search for helper navigation; no measured gap. Retain trz dormant at bounded capture/replay/observers; source and inventories explain M007 failures and Phase 33 supersedes the old allocation concern. Retain z1s dormant at formatter/checked-source review; choosing product syntax alone is not a disputed-form experiment. Revisit only a named consumer trigger through ordinary requirement ownership. Living roadmap/maturity and the Dashbit source appraisal informed this transition.

## Authority and evidence status

The user approved the complete concrete proposal with “yes”. Canonical milestone activation and Phase 39 planning are authorized. Implementation follows the planned execution workflow. Concrete remote authority remains its later checkpoint. Research source inspection and proposal consistency checks are separate from runtime evidence: no M008 test, hosted receipt, readability result or cold/warm latency improvement is claimed. M007's historical successful receipt remains scoped to its own source and programs.

## Approval and activation record

The user’s actual response was “yes” to approval of M008 as scoped, activation,
and Phase 39 planning. The canonical [requirements](../../REQUIREMENTS.md) and
[roadmap](../../ROADMAP.md) own the accepted 14 IDs and four phase goals.
Original proposal/research files remain dated planning history. No remote
push or hosted dispatch is included in this approval.
