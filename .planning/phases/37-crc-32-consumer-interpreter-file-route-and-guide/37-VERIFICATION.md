---
phase: 37-crc-32-consumer-interpreter-file-route-and-guide
verified: 2026-10-19T03:53:15Z
status: passed
score: 14/14 must-haves verified
covered_files:
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-01-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-01-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-02-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-02-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-03-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-03-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-04-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-04-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-05-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-05-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-06-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-06-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-07-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-07-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-08-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-08-SUMMARY.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-09-PLAN.md"
  - ".planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-09-SUMMARY.md"
  - "cmd/schway/main.go"
  - "cmd/schway/main_phase37_crc32_controls_test.go"
  - "cmd/schway/main_phase37_file_run_test.go"
  - "cmd/schway/main_phase37_guide_test.go"
  - "cmd/schway/main_phase37_matrix_test.go"
  - "examples/crc32/README.md"
  - "examples/crc32/adapter.c"
  - "examples/crc32/adapter.h"
  - "examples/crc32/crc32.expected.json"
  - "examples/crc32/crc32.schway"
  - "examples/crc32/crc_low.schway"
  - "examples/crc32/file_bytes.bindings.json"
  - "examples/crc32/lib/crc32.schway"
  - "internal/compiler/interp/filebytes_reader.go"
  - "internal/compiler/interp/filebytes_reader_test.go"
  - "internal/compiler/interp/interp_phase37_test.go"
  - "internal/compiler/native/native_phase37_filebytes_test.go"
  - "internal/compiler/session/session_file_application.go"
  - "internal/compiler/session/session_phase37_crc32_test.go"
  - "internal/compiler/session/session_phase37_file_application_test.go"
  - "internal/compiler/testsupport/crc32_oracle.go"
  - "internal/compiler/testsupport/testsupport.go"
covered_digest: "v3:sha256:cf0982956356ab15b7a70890c67dcf5afce76b6697bbb41c13d197bbb1fbf6c1"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: passed
  previous_score: "14/14"
  gaps_closed: []
  gaps_remaining: []
  regressions: []
decision_coverage:
  honored: 24
  total: 24
  not_honored: []
---

# Phase 37: CRC-32 Consumer, Interpreter File Route, and Guide Verification Report

**Phase Goal:** A developer can run `crc32` on one file and get exact CRC-32/ISO-HDLC from an ordinary-source module using bitwise operations and helper calls; a second app imports that module unchanged; both public CLI engines run file-bytes programs with identical results; and a clean checkout reproduces the workflow from the guide.

**Verified:** 2026-10-17T08:08:06Z
**Status:** passed
**Verification mode:** Goal-backward refresh from the prior passed report. It had no gaps section, so this is initial-mode evidence renewal, not gap closure. The nine plans and prior completed UAT remain untouched.

**Evidence boundary:** The direct Phase 37 test receipts below were executed on 2026-10-16 at source snapshot 20a519468839a0698e2c4e93fc51300509c6abbf; the full public matrix and clean-checkout guide receipts are historical at 9258a7360222ff17a3267e1ccb873a0dfae79346. The current inspected source is `ca5f78a40eb7640b016a8f0a040044f3c1377171` with code digest `9cb9896984d35ec6f8d44029de8e8b8b30fb7147795970f3be731fe4b96b1ff3`; HEAD `a3bd0626f359505f9658819fb512acef9fa80887` is a planning descendant. No Phase 37 covered implementation or test file changed from `bcfc6c69` to `ca5f78a`; the sole code change in that interval is the Phase 38 producer-wrapper correction, outside this phase's covered set. The recorded bounded runs remain historical, not new executions. Any inherited “current” labels below refer to their stated historical snapshots; only the separately identified source comparison and SDK fingerprint are current for this refresh.

## Goal Achievement

### 2026-10-17 refresh source inspection

Direct comparison of the Phase 37 implementation paths from 20a5194 to bcfc6c6 found no changes to CLI routing, the CRC module and consumers, FileBytes application admission, or the bounded interpreter reader. The changes in Phase 37 test files are harness/process-result migrations and sanitizer skip-label cleanup; the CRC oracle changes only environment-skip token spelling. The separate corevalidate work-limit coefficient adjustment belongs to Phase 36 call-validation accounting. The Phase 37 guide parser negative-control file has a migrated Git helper, while the clean-checkout test body is unchanged. A final covered-set check from `bcfc6c69` through `ca5f78a` found no changed Phase 37 implementation, fixture, or test files. The canonical fingerprint remains `v3:sha256:8fc8c7dcfe9f02413fe6f1b34a44cbb70ac926d16b9ff7ab311651b555a61885` across the same 40 covered files.

No Phase 37 Go test, matrix, pressure, sanitizer matrix, or clean-checkout test was rerun for this refresh. The pass relies on source-equivalent production paths and the preserved named behavior receipts above. This is local Darwin arm64 evidence only.

The four roadmap success criteria, all nine plans' must-haves, and the four mapped requirements were checked against current source inspection, preserved named test receipts, and current artifact-query results. Repeated plan details are merged into 14 observable truths. Summaries were treated as pointers, not proof.

### Observable Truths

| # | Truth | Status | Evidence |
|---|---|---|---|
| 1 | The shared ordinary-source module implements reflected CRC-32/ISO-HDLC with the required initial/final XOR, one byte loop, and one private crc_byte call per byte; the helper performs eight bitwise rounds. | VERIFIED | The 2026-10-16 TestPhase37CRC32ByteHelperCalls receipt observes one helper activation per input byte; the source and named test body are unchanged in the current source delta. |
| 2 | The pinned answers are exact, unsigned, and independently generated, including the empty, single-zero, canonical text, and 65,536-byte cases; 65,537 bytes is refused. | VERIFIED | `crc32.expected.json` records Python 3.14.4/zlib 1.2.12 provenance and recipes; Go IEEE cross-check is separate. Exact values: 0, 3523407757, 3421780262, and 3735780942. The prior public matrix covered the boundary and independent drift controls. |
| 3 | A second application imports the shared module unchanged and uses the same adapter/binding triple without copying the CRC algorithm. | VERIFIED | Both current consumers import lib.crc32; the 2026-10-16 TestPhase37CRC32Consumers receipt checks source census and byte-identical adapter/header/manifest, and runs the native consumer. Production paths are unchanged in the current source delta. |
| 4 | Interpreter and native public CLI routes produce the same pinned file result and exact exit/stdout/stderr tuples for the declared cases. | VERIFIED | The 2026-10-16 TestPhase37PublicFileRunTracer and TestPhase37FileRunOutcomes receipts cover the canonical output, interpreter Clang avoidance, typed failures, and terminal exits. The full expected-first matrix is a preserved 9258a736 receipt, not a current rerun. |
| 5 | Interpreter routing avoids Clang and native routing requires the manifest and uses a private one-shot build. | VERIFIED | The 2026-10-16 CLI tracer covers the Clang-unavailable sentinel and native temporary-build cleanup; current main.go routing inspection agrees. |
| 6 | The interpreter admits the full module closure and only the declared FileBytes owner path before executing file input. | VERIFIED | `session_file_application.go` validates policy, ABI, owner, and module closure before entry execution; named Phase 37 authority and file-application tests are preserved and source is unchanged. |
| 7 | Interpreter input is read from one opened regular descriptor with a 65,537-byte actual-read limit, stable identity, and once-only close/error handling. | VERIFIED | `filebytes_reader.go` enforces the cap-plus-one bound and error ordering. Prior named reader fault, bound, and mutation controls passed; this reader and its tests are unchanged in the refreshed source delta. |
| 8 | Capture-disabled execution retains real output while preventing evidence growth and preserving output order. | VERIFIED | Previous named capture-retention and capture-disabled outcome tests exercised the recorders, events, invocations, segments, and ordinal controls. The source paths are unchanged by the current delta. |
| 9 | Native cleanup is physically observed on CRC consumers with focused sanitizer evidence and host limits stated. | VERIFIED | Historical named CRC physical-cleanup, bound, and sanitizer receipts observe the actual adapter resources. The current source delta did not touch the production adapter path; evidence is local Darwin-specific and does not claim Darwin leak detection. |
| 10 | Algorithm mutations and library-only edits are causal on both consumers; module identity invalidation is checked separately. | VERIFIED | Previous named algorithm-mutant, single-copy/identity, and library dual-flip tests passed. Expected values remain independent literals rather than values derived from the implementation. |
| 11 | CLI grammar, opaque paths, route inventory, exit classes, and surface facts agree with the public contract. | VERIFIED | Historical named CLI and emitter/peer receipts cover route behavior and exit classes; current source inspection confirms the Phase 37 dispatch path is unchanged. |
| 12 | The guide runs real commands from a clean tracked-file copy and checks the documented results and errors. | VERIFIED | `TestPhase37GuideCleanCheckout` previously passed, copying `git ls-files` content and comparing 78 tuples across two consumers and three routes. The guide, source, and test are unchanged. |
| 13 | Test-tier prohibitions have canonical bad, clean, and default evidence, with numeric and causal claims kept distinct. | VERIFIED | The Phase 37 canonical producer and current Phase 37.1 supplemental controls retain green bad/clean/default subjects, with no flagged prohibition; the refreshed security gate reports 13/13 supplemental controls closed and zero open threats. |
| 14 | Verification evidence distinguishes new source inspection from historical receipts and preserves transition dispositions. | VERIFIED | This refresh labels current source inspection separately from 2026-10-16 test receipts and the 9258a736 matrix/guide anchor. The existing transition disposition is retained; no deferred CR-03/04/06 or WR-02 obligation is credited to Phase 37. |

**Score:** 14/14 truths verified; 0 behavior-unverified.

### 2026-10-16 source delta and gate evidence (historical receipts)

The refreshed comparison began at `9258a736` and ends at `20a5194`. Paths shared with the prior report include the C emitter, execution peer, and Phase 34/36 prechange comparators. The changed emitter and peer paths have current named regression owners; no scalar payload, numeric outcome-value, or CFG-branch wire-authentication theorem is inferred from them.

The final bounded predecessor registry reports 250 package/test selectors, 251 root execution events, 240 distinct names, and 16 package groups. It reused 220 unchanged passing root receipts, reran five prior failures green, and ran 26 previously unrun roots green; the final gate has zero failed, missing, or skipped roots. Four current D18 proofs cover 37 inputs each; their 19-root union passed 254 subtests with no skips. The prior combined documentation/lifecycle receipt is preserved but is not used as per-root proof for the Phase 37 report commands; the four relevant roots and groundedness owner check are recorded separately below. The pressure selector `TestPhase33CaptureReadBounded` was excluded. This is a bounded registry, not the full historical 98-root acceptance inventory.

The initial exit-literal run failed only because its test expected `[0 65 69]` while current source correctly emitted `[0 65 69 74]`. The test expectation was updated and the named test passed on rerun. Both raw runs remain in the receipt; the initial red was not hidden or treated as a product defect.

The following bounded Phase 37 behavior checks were run in the 2026-10-16 refresh; they were not rerun in this 2026-10-17 refresh:

- `GOCACHE=/tmp/ai-lang-verification-gocache-count1-v120 go test ./cmd/schway -run '^(TestPhase37PublicFileRunTracer|TestPhase37FileRunOutcomes)$' -count=1 -json -timeout=10s` — PASS, 2 roots; 1.267s. Both engines return the canonical result, interpreter avoids Clang, and typed file failures preserve their exit and stream contract.
- `GOCACHE=/tmp/ai-lang-verification-gocache-count1-v120 go test ./internal/compiler/session -run '^(TestPhase37CRC32Consumers|TestPhase37CRC32ByteHelperCalls)$' -count=1 -json -timeout=10s` — PASS, 2 roots; 0.565s. The second native consumer uses the shared source/bindings, and the helper is called once per byte.
- The 2026-10-16 cgen and executionpeer regression log groups

The prior full file matrix passed at the previous source revision and the Phase 37 application, reader, oracle, and matrix-test inputs remain unchanged. The full matrix and clean-checkout guide root were not rerun in this refresh: their recorded named-root durations were 35.6 and 15.0 seconds, respectively. Their existing receipts are preserved and not presented as newly executed checks.

## Required Artifacts

Current artifact queries for all nine Phase 37 plans passed: 27/27 declarations.

| Artifact | Expected | Status | Evidence |
|---|---|---|---|
| `examples/crc32/lib/crc32.schway` | Ordinary-source CRC implementation | VERIFIED | One shared byte loop and private bitwise helper. |
| `examples/crc32/crc32.schway`, `crc_low.schway` | Two consumers | VERIFIED | Both import `lib.crc32`; current consumer census forbids a copied loop. |
| `examples/crc32/adapter.c`, `adapter.h`, `file_bytes.bindings.json` | FileBytes adapter contract | VERIFIED | Current consumer test compares these files byte-for-byte. |
| `examples/crc32/crc32.expected.json` | Independent pinned answers | VERIFIED | Python/zlib generation provenance, recipes, digests, and literals. |
| `internal/compiler/session/session_file_application.go` | Interpreter admission boundary | VERIFIED | Admission and owner checks precede execution. |
| `internal/compiler/interp/filebytes_reader.go` | Bounded descriptor reader | VERIFIED | One regular descriptor; cap-plus-one read and cleanup paths. |
| `cmd/schway/main.go` | Public CLI routing | VERIFIED | Interpreter and native file forms reach intended engines. |
| `internal/compiler/testsupport/crc32_oracle.go`, `main_phase37_matrix_test.go` | Independent expected-first matrix | VERIFIED | Each engine is checked against expected tuples before parity. |
| `internal/compiler/native/native_phase37_filebytes_test.go` | Physical cleanup and sanitizer witnesses | VERIFIED | Actual adapter resource operations are observed. |
| `examples/crc32/README.md`, `main_phase37_guide_test.go` | Executable clean-checkout guide | VERIFIED | README fences run in a tracked-file temporary checkout. |
| Current cgen/executionpeer changes | Adjacent terminal-outcome repairs | VERIFIED | Current named emitter and peer tests pass; scope is limited to the tested defect/terminal paths. |

## Key Link Verification

The lexical query verified 4/23 plan links. I manually traced the remainder through imports, Go calls, fixtures, readers, and test owners; filename matching alone does not encode these relationships.

| Plan | Lexical query | Manual trace |
|---|---:|---|
| 37-01 | 0/4 | Both imports resolve to `lib.crc32`; current inventory owners read the source ledger; prohibition harness invokes its canonical producer. |
| 37-02 | 0/3 | Module admission precedes entry resolution; interpreter application reaches the fixed reader; capture is disabled before recorder growth. |
| 37-03 | 0/2 | CLI dispatch reaches interpreter mode; native mode builds and runs the manifest application once. |
| 37-04 | 0/2 | Fault tests reach the descriptor seam; physical observers reach C adapter open/read/free/close. |
| 37-05 | 0/2 | The matrix reads fixture IDs/literals; the oracle cross-checks them against Go IEEE. |
| 37-06 | 1/2 | Mutants target the shared library; reuse tests apply library-only edits to closure and receipt identities. |
| 37-07 | 1/3 | Route census resolves dispatch; exit-contract tests check docs; surface tests inspect manifest and consumers. |
| 37-08 | 1/3 | Guide tests execute marked README fences from tracked files; parser and expected-result controls check drift. |
| 37-09 | 1/2 | Helper-call test observes one call per byte; capture controls assert exact growth discriminators. |

## Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|---|---|---|---|---|
| Interpreter application | ByteView | Bytes read from opened input descriptor | Yes | FLOWING |
| Native FileBytes consumer | Bytes and length | Local C adapter reads supplied path into owned storage | Yes | FLOWING |
| CRC result | Accumulator/output | Ordinary-source algorithm consumes actual ByteView bytes | Yes | FLOWING |
| Expected rows | Fixed tuples | Python/zlib fixture cross-checked with Go IEEE | Yes, independent oracle | FLOWING |
| Clean-checkout guide | Source and test files | `git ls-files` copied into temporary checkout | Yes | FLOWING |

## Behavioral Spot-Checks

| Behavior | Single-root command | Result | Raw log binding | Status |
|---|---|---|---|---|
| Public interpreter/native file run | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase37PublicFileRunTracer$' -count=1 -v -timeout=120s` | Explicit root `RUN` and `PASS`; both engines return `3421780262\n` with empty stderr | `/tmp/ai-lang-p37-TestPhase37PublicFileRunTracer-20261016.log`; SHA-256 `e70fa5522d5dbd402478283a13acf6ee750e2eba1643f00ff81174f0a18b739c` | PASS |
| Exact typed outcomes and checked-defect exits | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase37FileRunOutcomes$' -count=1 -v -timeout=120s` | Explicit root `RUN` and `PASS`; source refusal, missing source/Clang/manifest, typed file errors, and checked defect all pass | `/tmp/ai-lang-p37-TestPhase37FileRunOutcomes-20261016.log`; SHA-256 `3744377ef20f77065b53086a79cbe24f00483abe831d38334c94fd34391b9ac6` | PASS |
| Shared second consumer and bindings | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase37CRC32Consumers$' -count=1 -v -timeout=120s` | Explicit root `RUN` and `PASS`; both consumer subtests pass | `/tmp/ai-lang-p37-TestPhase37CRC32Consumers-20261016.log`; SHA-256 `978ff1982d31ebe009f713d36e6a90fb6edd8afaca2e5da514052121de5dcb20` | PASS |
| Per-byte private helper activation | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase37CRC32ByteHelperCalls$' -count=1 -v -timeout=120s` | Explicit root `RUN` and `PASS`; one helper activation per input byte | `/tmp/ai-lang-p37-TestPhase37CRC32ByteHelperCalls-20261016.log`; SHA-256 `e44fa466028fd73587ea1369bce2b9110695da74589f07da7d3ce461f0986f0b` | PASS |
| Groundedness owner check after splitting commands | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestVerificationGroundednessThreeClassesAreEmpty$' -count=1 -v -timeout=120s` | Explicit root `RUN` and `PASS`; R1=0, R2=0, R3=0; R2b=45, every member owned | `/tmp/ai-lang-p37-TestVerificationGroundednessThreeClassesAreEmpty-20261016.log`; SHA-256 `fe17948d28a5a6d1b2d1234b23f2d92f270e64ab79c19c144751d3b0da5cc26a` | PASS |
| Changed emitter/peer outcomes | 37.1 regression logs 04 and 09 | Exit-literal and scalar-defect roots pass; 12 peer attribution controls pass | Existing current gate receipts | PASS |
| Full pinned public file matrix | Prior Phase 37 acceptance receipt at `9258a736`; current matrix inputs unchanged | Passed previously; not rerun in this refresh (35.6s recorded duration) | Preserved Phase 37 receipt | PASS (historical receipt) |
| Clean-checkout guide | Prior `TestPhase37GuideCleanCheckout` receipt; current guide inputs unchanged | Passed previously across 78 exact tuples; not rerun in this refresh (15.0s recorded duration) | Preserved Phase 37 receipt | PASS (historical receipt) |

## Probe Execution

No Phase 37 plan or summary declares a probe, and no conventional `scripts/*/tests/probe-*.sh` exists. The canonical prohibition producer has prior Phase 37 evidence; this refresh did not substitute another command for a declared probe.

## Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|---|---|---|---|---|
| APP-13 | 37-01, 37-05, 37-06, 37-09 | Ordinary-source CRC-32/ISO-HDLC consumer with pinned values and bounded file behavior | SATISFIED | Truths 1, 2, 4, and 10; independent oracle, helper activation, mutation controls, and public matrix evidence. |
| MOD-07 | 37-01, 37-06 | A second consumer imports the shared module and produces the pinned answer on both engines | SATISFIED | Truths 3 and 10; current shared-consumer test and preserved library-flip controls. |
| APP-14 | 37-02 through 37-08 | Public interpreter file route and native route produce identical pinned streams/status | SATISFIED | Truths 4–9 and 11–12; current CLI smoke and prior matrix, reader, outcome, cleanup, and guide evidence. |
| DX-24 | 37-08 | Executable clean-checkout CRC guide | SATISFIED | Truth 12; preserved clean-checkout test receipt. |

The canonical phase mapping contains exactly `APP-13`, `MOD-07`, `APP-14`, and `DX-24`; no additional mapped requirement is orphaned.

## Decision Coverage

The canonical decision-coverage query returned 24 honored out of 24 trackable decisions, with no unhonored decisions.

## Test Quality Audit

The expected CRC values are independent literals generated by Python/zlib and cross-checked using Go's IEEE implementation. The preserved public matrix compares each engine to expected tuples before comparing engines. Historical mutation controls exercise wrong polynomial/recurrence/final XOR/bound behavior. The test scan found no disabled requirement-linked tests or circular expected-value path. All named Phase 37 test commands and raw logs below are historical at source 20a5194; no Phase 37 behavior root was rerun in this 2026-10-17 refresh.

## Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|---|---:|---|---|---|
| | | None | | |

The relevant source scan found no unreferenced TBD/FIXME/XXX markers, TODO/HACK/PLACEHOLDER comments, empty user-visible implementations, hardcoded empty user-visible data, or console-log-only implementation. C emitter empty collection values are documented semantic defaults, not stubs.

## Security and UI

The existing authored Phase 37 threat register has zero open threats. The supplemental Phase 37.1 register closes 13/13 scoped controls, with no accepted-risk text changed. The current independent eight-file delta review is clean. UI review is not applicable because this phase has no frontend, screen, or UI specification.

## Human Verification Required

None for the stated CLI/compiler goal. Existing completed UAT and disposition records remain preserved. No human readability approval or subjective readability result is claimed.

## Gaps Summary

No Phase 37 gap remains: the four roadmap criteria, 14 observable truths, 27 declared artifacts, 23 traced links, and four mapped requirements are satisfied. No overrides or deferred Phase 37 gaps were used.

Evidence is local Darwin arm64 only. This report does not claim hosted/Linux behavior, a full-project or whole-package run, a rerun of the full file matrix or guide root at the current revision, cold/warm latency distributions, a universal native-binding limit, arbitrary divergent-interpreter timeout parity, or Darwin leak detection. Phase 37.1's bounded regression inventory is not the full historical 98-root acceptance suite. The report also makes no human readability claim.

Phase 33 CR-03/CR-04/CR-06 and Phase 36 WR-02 remain separate disposition obligations; Phase 37 does not resolve or accept them. Phase 38 remains unstarted; its EVD-17 scope is separate from this verdict.

---

Verified: 2026-10-17T08:08:06Z
Verifier: the agent (gsd-verifier)

## Bounded metadata freshness reconciliation — 2026-10-19T00:14:45Z

This bounded metadata/source reconciliation binds the preserved 14/14 proof to source `bb42d9f8d9bdd88087a5d3f3be84dcfeeaec3d24` (code digest `860e92d4ea59db9c843f6e8f9ac85646ce7faee4e5baae1dad062542e15f428b`), at planning descendant `f0f55260966c546dcc10f63235ff87822061ae93`. The same 40 covered paths are retained. The sole covered source change since ca5f78a is removal of unused os/exec from interp_phase37_test.go, correcting the vet failure at cdd959fd/run39177462726/1. The CRC ordinary source, consumer inventory, interpreter/native production routes, independent expected answers, guide and original goldens are unchanged.

The retained 8-name interpreter and paired 5-name empty/crc32 captures compile the corrected test and exercise bounded nested events at dc3; their target implementation/dependency bytes remain equivalent through bb42. The failed one-engine narrowing stays historical and is superseded by the paired check. These receipts do not replace the historical full public file matrix or guide acceptance. The receipt manifest now has 797 real events (104 additions); 12 phantom NUL prefixes were caught independently, preserved in 51ca0bdd, and removed with actual NUL source-event comparison. Current review/security/integration and the 18/19 audit bind the correction. I ran only the finite closure gate: exit 0, `{"valid":true,"problems":[]}`.

The earlier external CR-03/04/06/WR-02 text is historical; Phase 37.1 closed those obligations. EVD-17 remains Phase 38-owned/Pending, with four partial host parents and expensive full/race/producer/native/mutation/capture-pressure work outstanding. Both failed hosted attempts remain failed and approvals consumed. UAT/truth evidence is preserved; no full matrix, guide, UAT or phase-completion replay and no current hosted claim occurred here.

_Verified metadata: 2026-10-19T00:14:45Z_
_Verifier: gsd-verifier_

## Terminal metadata source-inspection reconciliation — 2026-10-19T01:11:25Z

This narrow amendment identifies inspected source `83dc33cfbe469e770b30f679b946409f32776b81`, canonical code digest `0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3`, at planning descendant `0bf050cb17f09c32d5b099e8e5bfa025c59114c6`. The canonical SDK returned the exact existing 40 covered paths in their original order and the fingerprint above. It supersedes older “current” source labels only for metadata freshness; the 14/14 score, truth classifications, historical receipts and UAT dispositions are preserved.

All 40 covered inputs are unchanged from the preceding reconciliation, so the SDK digest is unchanged. CRC ordinary source, interpreter/native production routes, independent expected answers, guide and original goldens retain their existing evidence. The historical dc3 interpreter and paired empty/crc32 records remain source-equivalent for their unchanged targets; the earlier one-engine failure remains historical.

Current independent review is PASS with zero open findings, preparation/closure security retains 7/7 and 19/19 secured dispositions, and integration retains seven wired seams/five flows with no new blocker. The actual 48-summary audit remains 18/19. Inspected parent captures report 24 fixed commands, 198 run/pass names, 958 events and 27,621 ms summed child elapsed; 46 finite Node controls pass. The committed manifest/protocol capture retains ten names/44 events/11.708 s. The latest fifteen-root guard receipt retains 72 names/1,834 events and a 3,672 ms parent observation, supplementing the earlier 1,833-event receipt. These are inspected executor records, not new test runs or latency distributions.

The only runtime check newly executed in this reconciliation was `node .planning/phases/37.2-close-gap-hosted-m007-regression-contracts/372-check-closure.cjs --ledger .planning/phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-CLOSURE-LEDGER.json`: exit 0, `{"valid":true,"problems":[]}`. No original goal proof, UAT or phase completion was replayed. Four bounded partial parents and the full/race/full-producer/native-optimization/mutation/capture-pressure obligations remain Phase 38 work. EVD-17 remains Pending. Failed `93f80a43/run39181251608/1` retains all four failed jobs, four Linux full-suite roots, one macOS full-suite root and neither race execution; its two prior failed archives and consumed approvals remain historical. A future freeze has not been chosen; successful same-attempt two-host receipts and final retained-byte ingest remain outstanding. No remote action occurred.

_Verified metadata: 2026-10-19T01:11:25Z_
_Verifier: gsd-verifier_

## Closed C-generation tree metadata reconciliation — 2026-10-19T03:53:15Z

This narrow refresh identifies actual source `7a5761040850e085c4a783396eb624db240f5bf9`, canonical code digest `096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a`, and planning descendant `c7d7f41b5843d1137900fdf1cfeab3775c061d9f`. The canonical SDK returned the same 40 covered paths in their original order and the fingerprint above. The 14/14 score, truth classifications, historical receipts and UAT dispositions are preserved. The 40 covered inputs retain their SDK digest; CRC implementation, public routes and historical guide acceptance retain their existing evidence.

Current independent reports record the complete 94-name C-generation oracle (77+4+13), three refusal controls, selected real counted-reason nesting and removal of three phantom direct lane rows. Inventory is 797 events, including 94 C-generation and 361 CRC events; existing NUL/no-call/session joins remain. Review is PASS/0, security retains 7/7 preparation and 19/19 closure dispositions, and integration closes INT-03 while preserving INT-02, seven seams and five flows. The fresh 48-summary audit remains 18/19.

Inspected executor records retain 24 fixed captures/198 names/958 events/32,479 ms, 54 inputs, 46 Node passes/31,086.48525 ms, bounded protocol 10 names/44 events/15,156 ms, and fifteen guard roots/72 names/1,835 events/3,493 ms. These are individual observations, not new executions or latency distributions. This reconciliation ran only SDK metadata queries; no test, gate, UAT or phase completion was replayed.

At the parent's retained 2026-10-19 03:51:19 UTC observation, approved `5e0cd0ee/run39195111181/1` had both aggregate jobs failed after fifteen controls/671 names per host; both full suites passed, Linux checks including race passed, and macOS race remained in progress. No whole-attempt success or final terminal outcome is asserted. Its approval is consumed; the three sealed failed archives remain unchanged. EVD-17 is the sole pending requirement, with partial-parent and hosted/final obligations outstanding. No new-source freeze or remote approval is claimed.

_Verified metadata: 2026-10-19T03:53:15Z_
_Verifier: gsd-verifier_
