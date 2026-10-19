# M007 Independent Final Integration Audit

**Result:** 15/15 scoped integration seams are WIRED; 0 are BROKEN. Ten scoped end-to-end flows trace to their terminal result, including refusal/error paths. The 19 milestone requirements map to their owners and current consumers. Two WARNING findings concern planning metadata only; there is no cross-phase BLOCKER.

This is a source-wiring audit, not a fresh product test run. “WIRED” means the current source connects the producer, consumer, and output/terminal behavior, with named tests or retained evidence for the contract. Tests not listed as executed below remain historical evidence.

## Scores and evidence boundary

| Measure | Result |
|---|---:|
| Expected integration seams | 15/15 WIRED; 0 BROKEN |
| Scoped E2E flows | 10/10 source-traced complete; 0 broken |
| M007 requirements | 19/19 mapped to an implementation/evidence path |
| Current bounded consistency gates run in this audit | 2/2 passed |
| Canonical verification statuses | 8/8 reported passed in the supplied audit inputs |
| Current-turn full/race/package/native matrix tests | 0 run |

The code checkout is at HEAD `242e8cd98c8cc431ffa9c34a5911de1c690a9fec`. The final binding gate passed against the frozen digest `096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a`, confirming that the current candidate is an allowed planning-only descendant with retained bytes and protected config intact. The freeze itself is `1058d299827867b21f7ef0edeeda9f47fa7e5e76`.

I freshly ran only:
- `node .planning/phases/37.2-close-gap-hosted-m007-regression-contracts/372-check-closure.cjs --ledger .planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-CLOSURE-LEDGER.json` → `{"valid":true,"problems":[]}`.
- `GOCACHE=/tmp/ai-lang-verification-gocache sh scripts/check-milestone-binding.sh final .planning/phases/38-milestone-receipts/38-FREEZE.json .planning/phases/38-milestone-receipts/38-HOST-RUN.json .planning/phases/38-milestone-receipts/38-HOST-UBUNTU.log .planning/phases/38-milestone-receipts/38-HOST-MACOS.log` → pass for Linux/macOS, 12 named programs, 106 cases, and the frozen digest above.

The retained receipt records authenticated historical GitHub run [39305431405, attempt 1](https://github.com/szTheory/schway/actions/runs/39305431405/attempts/1), two successful full/race checks, two successful current-evidence aggregate jobs, and retained raw Linux/macOS logs. This is historical hosted evidence for the frozen source, checked for byte/source consistency here; it is not a fresh execution, signature, hermetic-build proof, or universal-correctness claim. Current [Phase 38 UAT](../../../.planning/phases/38-milestone-receipts/38-UAT.md:21) records the user’s “yes” and complete status. Its original flagged snapshot remains historical; the current UAT resolves the human wording judgment without creating a mechanical proof.

No full/race suite, full producer, broad optimized-native matrix, mutation parent, pressure test, or local whole-package test was run. The specifically prohibited `TestPhase33CaptureReadBounded` was not run.

## Expected integration seams

| Seam | Current connection | Status |
|---|---|---|
| S1 — bounded evidence capture | Native app execution → opened capture file → limit+1 reader → named capacity-exhausted/incomplete status; exact/+1/sparse and widened-read controls are present. | WIRED |
| S2 — generic evidence gates | Manifest-driven freeze/receipt gates → Phase 38 final binder → current HEAD, digest, protected config, host identities, retained log bytes, and inventory. | WIRED |
| S3 — source diagnostics | Parser/session snapshots → diagnostic span enrichment → text/JSON presentation → CLI output; byte offsets remain authoritative while line/column and caret are added. | WIRED |
| S4 — admitted-surface/refusal contract | Refusal registry → deterministic surface manifest → `schway surface --json`; Phase 35’s dynamic-shift refusal is present in the shared catalog. | WIRED |
| S5 — bitwise values | Parser/check lowering → core and origin validation → interpreter and unsigned native C operations; executionpeer’s event-free causal check remains distinct from numeric proof. | WIRED |
| S6 — literal shifts/hex and consumer | Literal shift/hex admission → Adler checksum’s `b << 16` and CRC bit loop’s hex polynomial; answer fixtures/dual-engine consumers are named. | WIRED |
| S7 — scalar helper calls | Checker lowers local/imported one-argument U64/Bool calls → independent validators/peer → interpreter frame and native call emission; callee failures retain terminal attribution. | WIRED |
| S8 — shared CRC module | Ordinary `lib.crc32` source exports `crc32` and privately calls `crc_byte`; `crc32` and `crc_low` import the same implementation without copies. | WIRED |
| S9 — public file application route | CLI `run` → source admission → interpreter bounded reader or native manifest/build/C adapter → streams and exit outcome; input/path refusals have explicit routes. | WIRED |
| S10 — executable usage guide | CRC README commands and fixture expectations → clean-checkout guide test that copies tracked inputs and checks interpreter/native tuple equality. | WIRED |
| S11 — child-defect closure | Checked execution events → executionpeer final defect outcome → closure of all active activations. | WIRED |
| S12 — modeled foreign failure | Indexed `foreign.failed` under checked contract → generated/error-edge `OpFail` → peer attribution and caller propagation. | WIRED |
| S13 — no-call explicit defect | Core `OpDefect` → native structured terminal with exact reason bytes, including the no-call shell. | WIRED |
| S14 — regression inventory | Actual source event producers → finite source-bound inventory/oracle → unchanged strict producer/binder. INT-02 compound direct-NUL phantom ancestors and INT-03 three phantom Counted rows are removed; refusal controls remain. | WIRED |
| S15 — final receipt | Frozen code digest and manifest → one two-host run/raw logs → final current-descendant binding → current UAT completion. | WIRED |

Evidence anchors: [native bounded reader](../../../internal/compiler/native/native_app.go:362), [generic freeze gate](../../../scripts/check-freeze.sh:1), [receipt gate](../../../scripts/check-receipts.sh:1), [diagnostic enrichment](../../../internal/compiler/protocol/presentation.go:45), [CLI diagnostics route](../../../cmd/schway/main.go:895), [surface manifest/refusals](../../../internal/compiler/surfacemanifest/manifest.go:109), [scalar call lowering](../../../internal/compiler/check/scalar.go:937), [peer terminal closure](../../../internal/compiler/executionpeer/executionpeer.go:997), [native defect document](../../../internal/compiler/cgen/cgen_program.go:2399), [file-run CLI](../../../cmd/schway/main.go:271), [CRC source join test](../../../internal/compiler/session/session_phase37_crc32_test.go:18), [receipt event oracle](../../../internal/compiler/session/session_phase38_receipts_test.go:108), [INT-02 closure](../../../.planning/audits/M007-phase372-closure/INTEGRATION.md:415), and [INT-03 closure](../../../.planning/audits/M007-phase372-closure/INTEGRATION.md:594).

## End-to-end flows

| Flow | Path and edge coverage | Status |
|---|---|---|
| F1 — bounded evidence | Native application → bounded capture read → complete/incomplete/capacity result; over-limit and allocation-control evidence is named. | Complete, source-traced |
| F2 — diagnostics | Draft/source → parser/session diagnostics → source-coordinate enrichment → Human/JSON CLI output; recovery/corpus controls cover refusal and sibling recovery. | Complete, source-traced |
| F3 — surface discovery | CLI surface command → canonical JSON manifest → current admission/refusal registry, including unsupported dynamic shift amounts. | Complete, source-traced |
| F4 — bitwise/Adler | Source literals/ops → independent checkers → interpreter/native → checksum answers; shift bound 0–63 and unsupported dynamic-shift path are represented. | Complete, source-traced |
| F5 — scalar calls | Local/imported helper → typed call lowering/validation → interpreter/native → result; argument/result/callee-defect mutations and refusal paths are named. | Complete, source-traced |
| F6 — CRC file program | CLI path → imported CRC module/helper → bounded file input → decimal CRC output; source tests and retained host cases include the standard vector. | Complete, source-traced |
| F7 — second CRC consumer | `crc_low` imports the same library → bounded file bytes → pinned low-16 output; no copied CRC loop. | Complete, source-traced |
| F8 — CRC clean-checkout guide | README → copied clean checkout → documented interpreter/native commands → expected stdout/stderr/exit tuple. | Complete, source-traced |
| F9 — terminal outcomes | Child defect, checked foreign typed failure, and no-call explicit defect → distinct checked terminal/whole-execution behavior, with malformed reason bytes refused and valid UTF-8 preserved. | Complete, source-traced |
| F10 — milestone receipt | Source-bound event/case inventory → strict producer → two-host logs → final binder and human UAT; missing/extra/duplicate/failed/skipped rows and revision drift have refusal paths. | Complete; historical host execution + fresh bounded binding |

“Complete” here describes the connection and its named validation contract. This audit did not execute the product tests shown in those contracts.

## Findings

### BLOCKER

None. Every expected seam above resolves to WIRED.

### WARNING

1. **Requirement metadata is incomplete in two phase-summary locations.** Phase 36 summaries omit `requirements_completed` for CALL-01/02, and Phase 37-08 omits DX-24. The current code/tests and the independent requirement joins establish those paths; these metadata gaps do not break runtime wiring. See [Phase 36 summaries](../../../.planning/phases/36-scalar-helper-calls/36-01-SUMMARY.md) and [Phase 37-08 summary](../../../.planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-08-SUMMARY.md). CALL-01/02 and DX-24 are manual joins in the supplied [requirement join record](../../../.planning/audits/M007-phase372-closure/REQUIREMENT-JOINS.json).

2. **Phase 36 WR-02 disposition is stale.** Its review disposition still says “deferred” for the raw-call ownership comment, while the semantic edit corrected the comment to describe sourceTypeID ownership and separate parameter/result checks. The dated Phase 37.1 amendment explicitly preserves the old disposition and leaves its bookkeeping to the parent audit. Source semantics are currently aligned; this is a report/disposition refresh warning affecting CALL-01/02, not a broken call path. See [Phase 36 disposition](../../../.planning/phases/36-scalar-helper-calls/36-REVIEW-DISPOSITION.md:6), [corrected validator comment](../../../internal/compiler/corevalidate/corevalidate.go:4261), and [dated amendment](../../../.planning/phases/37.1-close-gap-legacy-terminal-outcomes/371-REFRESH-DISPOSITION-AMENDMENT-2026-10-16.md:10).

The carried milestone blockers CR-03/CR-04/CR-06 now have current implementation connections in Phase 37.1: whole-execution defect closure, checked `foreign.failed → OpFail` attribution, and structured no-call native terminal. CR-04’s dated correction is material: the original synthetic `OpReturn` criterion remains unsupported; the wired criterion is the real checked foreign-failure/error-edge path. The old M007 audit remains the preparation snapshot bound by freeze, so its 18/19 and EVD-17-pending text is historical; preserve its bytes and keep final disposition in the separate final audit. The 32.1 WR-02 abort-predicate warning is separately closed by the exact live-owner/reason predicate and widening control; it should not be confused with Phase 36 WR-02 above.

INT-02 and INT-03 are closed at current source without weakening the strict producer: INT-02 removes twelve phantom compound-name ancestors and compares against captured real source names; INT-03 removes three phantom Counted lane rows and compares a separate 94-name C-generation oracle to the manifest. The closure ledger gate and final receipt binder both passed in this audit. Their detailed closure evidence is in the [source-bound integration record](../../../.planning/audits/M007-phase372-closure/INTEGRATION.md:415) and the [94-name oracle](../../../internal/compiler/session/session_phase38_receipts_test.go:1548).

## Requirements Integration Map

All statuses below concern actual owner/source/test or receipt connections, not the presence of a requirements checkbox alone. The two metadata warnings are called out in the Issue column.

| Requirement | Integration path | Status | Issue |
|---|---|---|---|
| QLT-13 | Phase 33 native app → opened-file limit+1 read → capacity outcome; exact/+1/sparse evidence test. | WIRED | Self-contained hardening requirement; no downstream phase consumer expected. |
| QLT-14 | Phase 33 exact owner/reason defect predicate → application file routes and tests; widening mutant is covered. | WIRED | Self-contained carried-debt closure; no later phase API dependency. |
| QLT-15 | Phase 33 named Phase 29 witnesses/current lifecycle guards → dispositions and validation/security records. | WIRED | Self-contained documentation/tooling requirement. |
| EVD-16 | Phase 33 generic manifest freeze/receipt scripts → Phase 38 consumes the same gates for final two-host binding. | WIRED | — |
| DX-20 | Phase 34 diagnostic spans → source-coordinate enrichment → CLI human/JSON rendering and public-route tests. | WIRED | Self-contained CLI behavior; no downstream API consumer expected. |
| DX-21 | Phase 34 parser recovery → pinned draft corpus → one-cause diagnostics and sibling recovery. | WIRED | Self-contained parser/CLI behavior. |
| DX-22 | Phase 34 refusal catalog/manifest → Phase 35 dynamic-shift refusal plus other absent-form routes; code and hint remain visible. | WIRED | — |
| DX-23 | Phase 34 `surface --json` → deterministic registry manifest; Phase 35 adds admitted bitwise operations and shift refusal to that shared manifest. | WIRED | — |
| BIT-01 | Phase 35 independent transfers → interpreter/native answers and causal checks; later CRC consumer uses bitwise loop. | WIRED | — |
| BIT-02 | Phase 35 literal shift range admission → interpreter/native emission and registered dynamic-shift refusal; CRC/Adler exercise literal shifts. | WIRED | — |
| BIT-03 | Phase 35 hex scanner/formatter → polynomial literal in ordinary CRC module and retained consumer cases. | WIRED | — |
| BIT-04 | Phase 35 Adler source shift → checksum/adler_low consumers and named dual-engine answers. | WIRED | — |
| CALL-01 | Phase 36 checker/import resolution → local and imported scalar calls → interpreter/native result or callee failure. | WIRED | Manual join; summaries omit completed IDs. |
| CALL-02 | Phase 36 check/core/origin/peer call derivation → interpreter/native execution and argument/result/failure negative controls. | WIRED | Manual join; WR-02 disposition remains stale. |
| APP-13 | Phase 37 CLI/native file route → bounded adapter → shared bit-at-a-time CRC module → bare-decimal CRC. | WIRED | — |
| MOD-07 | Phase 37 second consumer `crc_low` imports `lib.crc32` without a copy → pinned output on both engines. | WIRED | — |
| APP-14 | Phase 37 public `run --engine=interpreter/native` → file bytes, streams and exit parity; empty/oversized/NUL/unavailable routes are represented. | WIRED | — |
| DX-24 | README commands → clean-checkout integration test → expected tuple. | WIRED | Manual join; Phase 37-08 summary omits DX-24. |
| EVD-17 | Phase 38 frozen digest/manifest → successful same-attempt Linux/macOS evidence → retained raw logs → final current-descendant binding; current UAT is complete. | WIRED | Hosted result is historical evidence, verified locally for retained-byte/source consistency. |

### Requirements with no cross-phase wiring

QLT-13, QLT-14, QLT-15, DX-20 and DX-21 are self-contained owner-phase requirements. Each has an intra-phase implementation-to-consumer/test path; none promises a later-phase API or producer dependency. This is an intentional single-owner shape, not missing wiring. The remaining 14 requirements connect to another phase, shared surface, consumer, or final receipt as shown above.

## API and authentication coverage

There are no HTTP/API routes or web authentication surfaces in this milestone. Product entry points are the compiler/session APIs and `schway` CLI, which are traced in the seams and flows above. Thus HTTP API coverage and auth protection are **not applicable**, rather than orphaned or unprotected.

## Source and evidence references

- Requirements and owners: [REQUIREMENTS.md](../../../.planning/REQUIREMENTS.md:17), [roadmap](../../../.planning/ROADMAP.md).
- Full owner joins: [REQUIREMENT-JOINS.json](../../../.planning/audits/M007-phase372-closure/REQUIREMENT-JOINS.json).
- Hosted evidence and claim limits: [38-RECEIPT.md](../../../.planning/phases/38-milestone-receipts/38-RECEIPT.md:11), [38-FREEZE.json](../../../.planning/phases/38-milestone-receipts/38-FREEZE.json:1), [38-UAT.md](../../../.planning/phases/38-milestone-receipts/38-UAT.md:21).
- Original [M007 preparation audit](../../../.planning/M007-MILESTONE-AUDIT.md) remains byte-for-byte freeze-bound historical input. This report is separate and must not replace or rewrite that artifact.

