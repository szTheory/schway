# Phase 36 Plan 07 blocker

## Deferred Items

Current disposition at M007 closeout, 2026-10-19. The original investigation
text below is retained verbatim. These dispositions use the existing dated
resolution amendments and current passed Phase 36 verification; they do not
claim a new execution of the historical commands or accept an unfixed defect.

### Frozen no-call corpus compatibility

- **Status:** resolved

The three admission regressions were repaired by the authorized
phase36-legacy-call-routes debug correction. The 2026-10-14 resolution below
records unchanged baseline/controls and seven reached semantic mutants.
The final M007 audit retains this compatibility boundary.

### Eight legacy complete-program borrow witnesses

- **Status:** resolved

The 2026-10-15 resolution below records correction 1c32b347, the exact
15-root manager/executor passes and the composed-witness control correction
5a0df76d. All eight original witness IDs remain in the unchanged table.
No checker-only replacement or broad refusal exception is accepted.

### Four retained Phase 34/35 fixture hashes

- **Status:** resolved

The four original SHA-256 rows below are historical provenance, rather than
four separate outstanding defects. The dated resolution records their
preservation. Their original text and bytes are retained below.

## Historical investigation record

Plan 36-07 is not complete. The required Task 2 focused verification reaches the existing complete-program consumer controls and exposes a production PathOracle refusal in the frozen Phase 24 ownership-transfer witness. Do not mark the plan complete until the compatibility defect is repaired and the exact verification command passes.

The exact failing command is:

```sh
GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session ./internal/compiler/surfacemanifest -run '^(TestPhase36SurfaceManifestCallCensus|TestPhase36SurfaceManifestCallControls|TestPhase36SurfaceLimitConsumers|TestPhase36SurfaceDocument|TestPhase34SurfaceManifestWitnesses|TestPhase34SurfaceManifestCensus|TestPhase34SurfaceManifestControls|TestPhase34SurfaceLimitConsumers|TestPhase35SurfaceManifestWitnesses|TestPhase35SurfaceManifestCensus|TestPhase35SurfaceManifestControls|TestPhase35SurfaceLimitConsumers|TestPhase34SurfaceDocument|TestPhase34SurfaceLimits|TestPhase35SurfaceDocument)$' -count=1 -v -timeout=600s
```

`TestPhase36SurfaceManifestCallControls` fails before any mutation control because eight retained complete-program witnesses no longer pass. Each reports `invalid/core.pathoracle_refused`, with hint `pathoracle.scalar_call_context: caller "s1:phase24.transfer:fn:main" operation "s1:phase24.transfer:fn:main:op:2" has an invalid scalar call contract or carries non-value authority`:

| Legacy witness | Facet |
| --- | --- |
| `file-byte-owner-adapter` | `type:file_byte_owner` |
| `path-token-checked-parameter` | `type:path_token` |
| `path-token-adapter-input` | `type:path_token` |
| `unit-foreign-release` | `type:unit` |
| `borrow-linear` | `statement:borrow` |
| `borrow-mut-linear` | `statement:borrow_mut` |
| `foreign-block-policy` | `statement:foreign_block` |
| `try-foreign-adapter` | `statement:try` |

Exact repro: `examples/phase24/transfer.schway` is loaded by those full-session witness IDs. `main` obtains a resource-backed value, then calls `shared_copy(value)` and `exclusive_copy(shared)`; `shared_copy` uses `borrow value`, while `exclusive_copy` uses `borrow mut value`. PathOracle refuses the scalar-call context at `main` operation 2. The witness contract expects a complete checked pass. Preserve these owner/path proofs and their expected outcomes; do not replace them with checker-only evidence or supersede them as obsolete scalar-call claims. Route the production PathOracle compatibility correction through GSD debug, then rerun the exact command above.

The focused command did pass the Phase 36 call census, Phase 36 limit consumers and document, Phase 34/35 census and limit consumers, Phase 34 document/limits, and Phase 35 document. Phase 34/35 full witness/control tests and the Phase 36 control baseline are blocked by the same eight outcomes. The earlier frozen fixture bytes remain unchanged:

| Fixture | SHA-256 |
| --- | --- |
| `testdata/phase34/surface-witnesses.json` | `823ac61fac34274ba6ee4cb8719ab0618443600fc976ca5587e1ffee76869742` |
| `testdata/phase34/surface-census.json` | `3934469136ed0f741dbbbca79428a98bc8134c7bfc0e5862ca440e85a94c256a` |
| `testdata/phase35/surface-witnesses.json` | `0fcfe36a942a5670a9819bdc789b4aebcf2182e336bbef9b9ef9d8a11fd2f64a` |
| `testdata/phase35/surface-census.json` | `9af1ecafc10e01bfcdca8882b44c85019f637c51790207f01808013e2461c98f` |

## Resolution amendment — 2026-10-15: Plan 36-07 borrow compatibility

The failure record above is historical. The authorized `phase36-borrow-call-paths` debug correction is resolved: PathOracle had equated local borrow/LoanID presence with authority crossing a scalar call. Commit `1c32b347` admits only the already checked U64 borrow → copy → owned-return helper shape, with clean operation fields and independent straight-line loan replay. Ordinary scalar-call authority, freshness, owner, provenance, CFG/backedge, and borrowed-result restrictions remain enforced. Both legacy access modes and all eight frozen full-session witness outcomes now pass.

The exact 15-root Task2 command above passed on a fresh independent manager rerun (`/tmp/schway36-borrow-manager-surface.log`). Focused new/legacy loan controls, raw scalar peers, owner discharge/backedge checks, and the unchanged frozen generated-C baseline and Controls also passed in the manager's other three named-selector logs. A no-op/restored positive passed, reverting the correction reproduced both borrow failures, and a single-site authority-check mutation was killed at the specific unsafe-acceptance assertion. The frozen Phase34/35 JSON and generated-C corpus/goldens remain unchanged. The resolved debug record contains full commands, review, mutation recipe, and limits: `.planning/debug/resolved/phase36-borrow-call-paths.md`.

The exact command also exposed a separate composed-witness test-control issue after the production refusal was repaired: removing only the old depth witness left new Phase36 coverage for the same refusal facet. The narrowly authorized `TestPhase35SurfaceManifestControls` adjustment removes all active copied-data coverage of that exact facet, still demands `missing_refusal`, guards against a vacuous removal, and checks the restored positive. This correction is included with the Plan36-07 Task2 changes in commit `5a0df76d`; the manager and this executor freshly passed the exact 15-root Task2 selector. The executor also freshly passed the exact two-root Task1 selector. This amendment closes the recorded compatibility blocker and completes only Plan36-07; Phase36 remains in progress, CALL requirements remain phase-owned, and no human UAT, full suite, broad native matrix, or cross-host evidence is claimed.

## Preserved historical record: Plan 36-05

### Frozen no-call corpus refusal shifts

**Kind:** unmet truth / out-of-scope pre-existing validator change
**Evidence:** `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase36NoCallGeneratedCByteBaseline$' -count=1 -v -timeout=600s`
**Result:** Generated-C byte snapshots match. Three fixtures differ only in the current core-validator refusal occurring before the historical cgen refusal/application route:

- `examples/checksum/adler_low.schway` and `examples/checksum/checksum.schway` now refuse with `core.scalar_call_context_invalid` where the frozen receipt expected the cgen file-bytes owner refusal and emitted application-shell route.
- `examples/phase24/error.schway` now refuses with `core.scalar_backedge_authority` where the frozen receipt expected the Phase24 application-shell refusal and emitted application-shell route.

These changes originate in the core validator, outside this plan's owned files. Plan 36-05 preserves the independent cgen inventory and frozen C expectations and does not weaken the corpus guard or alter core/peer behavior. Reconcile the historical refusal expectations with the phase that owns those validator changes.

### Resolution amendment — 2026-10-14

The authorized `phase36-legacy-call-routes` debug investigation reproduced all three failures and confirmed actual application admission regressions, not refusal-text drift. A one-file pre-feature corevalidate overlay restored the frozen baseline and controls. The correction scopes call-only scalar analysis to scalar callers, retains the complete existing file-owner ByteView lifecycle, and keeps the typed fallible PathToken-to-U64 probe on each peer's independent owner/error path. Held-out origin tests additionally required the same caller scope for the file-owner scalar tail and restoration of owner refusal precedence.

Fresh local verification passes the unchanged `TestPhase36NoCallGeneratedCByteBaseline` and `TestPhase36NoCallGeneratedCByteBaselineControls`, the four new applicability and legacy-call regression roots, Phase24 cleanup/activation controls, Phase29 ownership controls, all three peers' `TestPhase31FileBytesSeededFaults`, and the Phase36 raw call safety/refusal-removal selectors. Seven single-site overlay mutants were killed at semantic assertions. No frozen corpus/golden or example source was changed. Full commands, results and prevention are in `.planning/debug/resolved/phase36-legacy-call-routes.md`; fresh logs are `/tmp/schway36-final-session.log` and `/tmp/schway36-final-validators.log`.

This closes the implementation residual before Plan36-06, subject to the debug workflow's final review/archive; earlier failure receipts above remain historical evidence. No full suite, native matrix or cross-host result is claimed.
