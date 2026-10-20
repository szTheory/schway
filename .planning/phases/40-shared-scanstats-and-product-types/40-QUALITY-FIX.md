# Phase 40 security closure — 2026-10-20

The independent audit found four blocking declared-defense gaps (T-40-01/02/07/15); see 40-SECURITY.md. Fix within this active execute-phase workflow before review/goal verification. These are implementation obligations already owned by Phase40, not new language scope or accepted risks.

1. Add consumer-local product admission for interpreter and C generation: independently derive nominal module/declaration identity, complete U64 fields, structural abilities, construction/projection facts and explicit import/export visibility. Wire each public boundary to its own guard. Direct tests bypass upstream validation, arm each local guard fault, and prove the corresponding negative changes outcome. Keep upstream validation as defense in depth, not evidence of independence.
2. Before cloning/indexing, every raw peer must count all product-bearing fields and metadata even on malformed/unreachable/unrelated operation kinds. Refuse forbidden payload kinds early; exact N/+1 and malformed-metadata pre-clone sentinels must reach every owning boundary. Overflow-safe arithmetic may be shared; fact derivation and verdicts remain independent.
3. Meter actual product indexing/semantic validation work through each consumer's own execution path. Replace repeated unmetered import/declaration scans with bounded indexing. Preserve the agreed 4*C+16 <=262160 work contract: charge real visits/comparisons, not a standalone test closure around the arithmetic helper. Demonstrate observed N/+1 and reached reservation failure through real consumer code; count malformed facts, avoid unchecked traversals and do not weaken caps/manifest claims to conceal missing implementation.
4. Keep installed capability text faithful to the implemented metering. Explicitly register and verify the narrow compiler-owned ASan ignorelist allowance under Plan03's dated T-40-SC amendment, with exact positive and negative build-input boundary tests.

Ownership: interpreter/C admission and their tests, core raw facts/preflights and each core/origin/path/interpreter/C consumer traversal/indexing code/tests, exact installed manifest/tests, narrow native binding resource classification/tests if needed. No unrelated source algorithms, inventory/golden/receipt rewrites, new dependencies, backends, source forms, ABI, broad test sweeps or remote actions.

Use separate failing test evidence then fixes; preserve raw logs and exact package/root/subject inventories. Repeat the actual shared scanner/public/owner/schema/identity regressions affected by these fixes. Preserve config/cache and historical bytes. Add a dated closure section with actual commands, observations and commit IDs, then return for independent security re-audit; do not self-close SECURITY threats or phase.complete.

## Closure implementation evidence — 2026-10-20

All four declared-defense gaps received implementation or focused evidence closure in this existing Plan40-04 workflow. No new plan or summary count was created. The source controls are committed separately from their classified RED tests:

| Gap | RED evidence commits | Implementation/evidence commit |
| --- | --- | --- |
| T40-01: independent consumer admission | `5d836453`, `24d2c631` | `35b335d5` |
| T40-02: malformed payload preflight | `23edfc5b`, `54fd3ec1` | `4c91e2f6` |
| T40-07: measured per-consumer work | `006ae233`, `a1b0fc71`, `b9b5ae5f`, `bbef7631` | `84bdf4b9` |
| Manifest and compiler dependency boundary | `362cb6bc`, `28f1de46` | `5dba12a9` (manifest); exact compiler resource binding was already implemented and is now guarded by the focused test |

T40-01 now gives `interp.Run` and the three C emitter entries independent nominal identity, field, ability, operation-fact, and import-visibility admission. The direct raw-boundary controls bypass upstream validation through test seams, then show that arming the owning guard changes the result; owner-route controls remain active.

T40-02 makes the five raw consumers (`cgen`, `corevalidate`, `interp`, `originvalidate`, and `pathoracle`) count product IDs, fields, field metadata, and payload entries regardless of operation kind, and refuse illegal payload kinds before clone or semantic traversal. Exact N/N+1 limits remain intact; malformed oversized payload and metadata sentinels are exercised at every boundary, including the core clone-reached witness.

T40-07 charges actual declaration/import/reference indexing, product validation, owner-route queries, interpreter runtime indexing, and C serialization/emission to each owning consumer's `ProductWorkMeter`. The independent controls record observed work and verify exact and one-visit-short reservations through production paths. `ProductWorkLimit` remains `4*C+16`, saturating at `262160`; no cap or installed claim was relaxed. Product-tail initialization now uses one move/release pass plus field lookups under the same reservation. The existing scalar-loop topology and checked product initialization/projection/release order are retained.

The installed manifest now states the exact bounded work contract and tests that text. The focused native binding test derives the allowed ignorelist from the active compiler's `-print-resource-dir`, accepts only the exact resolved `share/asan_ignorelist.txt` file, and rejects project-local, sibling-suffix, and other-compiler-release paths. The binding implementation already enforced this narrow allowance, so this required no wider dependency exception.

Bounded verification ran with `GOCACHE=/tmp/ai-lang-verification-gocache`. Raw JSON logs are retained at `/tmp/schway40-closure-consumers.jsonl`, `/tmp/schway40-closure-public.jsonl`, `/tmp/schway40-closure-native.jsonl`, and `/tmp/schway40-closure-manifest.jsonl`. A parser asserted the exact root and top-level test inventories, terminal PASS records, and absence of skips: consumer roots `cgen` (10), `corevalidate` (9), `interp` (8), `originvalidate` (7), and `pathoracle` (7); public roots `check` (3), `modload` (1), and `session` (6); `native` (6); `surfacemanifest` (5). That is 10 package roots and 62 exact top-level test names. Commands were:

```sh
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/cgen ./internal/compiler/corevalidate ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40' > /tmp/schway40-closure-consumers.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/check ./internal/compiler/modload ./internal/compiler/session -run '^(TestPhase40ProductConstructionProjectionAndDiagnostics|TestPhase40ProductFileOwnerRoute|TestPhase40ScalarProductTailComposition|TestPhase40ProductTypeImportIdentityAndMergedLimits|TestPhase40ImportedProductTracer|TestPhase40LocalProductTracer|TestPhase40ProductImportDigestControls|TestPhase40ProductOwnerTracer|TestPhase40ProductSchemaCompatibility|TestPhase40SharedScanSourceIdentity)$' > /tmp/schway40-closure-public.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/native -run '^TestPhase40' > /tmp/schway40-closure-native.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/surfacemanifest -run '^TestPhase40' > /tmp/schway40-closure-manifest.jsonl
git diff --check
```

Protected config and all five pre-existing research-cache hashes matched `/tmp/schway40-protected.json`; those user files and the pre-existing state/lock/cache entries were not staged. No all-package sweep, full race, Linux run, or final host matrix was invoked or claimed. This evidence returns the gaps for independent security re-audit; `40-SECURITY.md`, validation promotion, and phase compliance remain parent-owned.

## Re-audit corrections — 2026-10-20

Source `84bdf4b9` closes independent admission and the explicit compiler-resource obligation, but three linked threats remain open. Restore product call-result raw-cell counting through each function's TypeFact ID → Shape.Constructor, rather than testing the ordinary `functionID:type:N` ID spelling for `:record:`. Add direct owning preflight controls at all five peers, including exact/+1 call-result cells and clone/index sentinels. Retain the all-kind malformed metadata fix.

Eliminate or correctly reserve the preliminary TypeImports → wantedUnits passes in interpreter/C admission and origin/path. Eliminate C's uncharged serialization-sizing header pass by carrying already measured counts/index facts or merging passes. Keep actual 4*C+16<=262160, with many unused one-field declarations and import fan-out controls through real owning code; no standalone arithmetic substitute or weakened manifest claim. Preserve guards, semantics, historical bytes and prior reached controls. Record separate RED/fix commits and repeat only affected bounded selectors; return for re-audit without self-closing threats.

## Re-audit correction implementation evidence — 2026-10-20 (independent review pending)

The three linked remaining controls are implemented and returned for independent re-audit. No security verdict, validation promotion, plan count, or phase state was changed.

| Finding | RED commit | Fix commit | Measurement commit |
| --- | --- | --- | --- |
| T40-02: product-valued OpCall result cell missing from five raw preflights | `5eafc84e` | `efc9e4f0` | `23b3bb73` |
| T40-07: unmetered TypeImports-to-wantedUnits scans in four consumers | `5eafc84e` | `efc9e4f0` | `23b3bb73` |
| T40-15: cgen serialization sizing header pass | `5eafc84e` | `efc9e4f0` | `23b3bb73`, `bb2db481` |

The RED run reported `65535` raw cells for each intended exact-`65536` call-result fixture; four import-meter controls reported `144` instead of `168` visits for 24-entry fanout, and cgen reported `42` sizing visits. Cgen's full-entry fanout delta was `264` instead of `288`. Owning-code assertion excerpts before `efc9e4f0`:

```text
exact product-call result raw boundary = (65535, ""), want (65536, empty)
local admission import fanout observed 144 visits, want 168
cgen import fanout observed 264 whole-entry visits, want 288
cgen performed 42 uncharged serialization sizing visits for unused products
```

Each raw peer now independently resolves an OpCall result's canonical `functionID:type:index` into its function's TypeFacts and checks the fact's product constructor. The call result contributes its raw reference cell and metadata before clone or indexing. Exact controls report `65536` cells at all five peers; core reaches clone at exact and refuses plus one before clone, while cgen/interp/origin/path record `65539` exact-path visits and zero for plus-one refusal.

Each consumer now charges the actual preliminary import-unit pass through its owning meter. With 24 added one-field imported declarations, cgen/interp local admission and origin/path validation each observe a `168`-visit delta. The full cgen entry observes `288`; exact reservations pass and one-short reservations refuse (cgen `323/322`, interp `244/243`, origin `183/182`, path `188/187`).

Cgen carries serialization visit totals during its already metered product-index loop, then reserves that total for the later output pass. The duplicate sizing traversal is gone. The 42-product control reports `raw_cells=85`, `observed_work=340`, `4*C+16=356`, and `sizing_header_visits=0`. The `262160` global cap and manifest claim remain unchanged.

Post-fix JSON logs preserve separate package roots and exact top-level inventories: 51 selected Phase40 peer tests (cgen 13, corevalidate 10, interp 10, originvalidate 9, pathoracle 9) and eight selected session scanner/schema tests, no skips. Logs: `/tmp/schway40-reaudit-measurements.jsonl`, `/tmp/schway40-reaudit-consumers.jsonl`, `/tmp/schway40-reaudit-session.jsonl`.

Commands used with `GOCACHE=/tmp/ai-lang-verification-gocache`:

```sh
go test ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run 'TestPhase40(ProductCallResultReferenceCountsRawCell|CgenImportFanoutChargesEveryOwningPass|CgenManyUnusedProductsDoNotNeedAnUnchargedSizingPass|InterpreterImportFanoutChargesEveryOwningPass|OriginImportFanoutChargesEveryOwningPass|PathImportFanoutChargesEveryOwningPass)' -count=1
go test -json -v ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run 'TestPhase40(ProductCallResultReferenceCountsRawCell|CgenImportFanoutChargesEveryOwningPass|CgenManyUnusedProductsDoNotNeedAnUnchargedSizingPass|InterpreterImportFanoutChargesEveryOwningPass|OriginImportFanoutChargesEveryOwningPass|PathImportFanoutChargesEveryOwningPass)' -count=1 > /tmp/schway40-reaudit-measurements.jsonl
go test -json ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40' -count=1 > /tmp/schway40-reaudit-consumers.jsonl
go test -json ./internal/compiler/session -run '^(TestPhase40LocalProductTracer|TestPhase40ImportedProductTracer|TestPhase40ProductImportDigestControls|TestPhase40ProductOwnerTracer|TestPhase40ProductLiteralFields|TestPhase40ScanMetricMutationControls|TestPhase40SharedScanSourceIdentity|TestPhase40ProductSchemaCompatibility)$' -count=1 > /tmp/schway40-reaudit-session.jsonl
git diff --check
```

Protected config/cache verification matched `/tmp/schway40-protected.json`; pre-existing config/state/lock/cache entries remain unstaged. This records implementation evidence only; T40-02/T40-07/T40-15 remain pending independent security re-audit by the parent.

## Residual malformed-fact correction — 2026-10-20

Re-audit at8d94d594 closes the prior real-work omissions, retaining all existing guards and limits. T02/T15 remain linked to noncanonical/reordered product TypeFact IDs: each preflight helper returns false rather than rejecting that malformed table, so calls to an ID such as `x` are not counted before clone/index. Narrowly reject a product TypeFact whose canonical functionID:type:index ID disagrees with its table position (or boundedly count malformed references), independently in all five preflights. Add direct noncanonical, reordered and duplicate product fact-ID controls with core clone/other-index sentinels; retain canonical exact65536/+1 and actual work controls. Separate RED/fix commits, bounded affected checks and return for independent re-audit; no new scope or cap changes.

## Residual malformed-fact correction evidence — 2026-10-20 (independent re-audit pending)

| Commit | Purpose |
| --- | --- |
| `176de4a9` | Test-only RED controls for noncanonical, reordered, and duplicate product TypeFact IDs at all five raw boundaries. |
| `45154f76` | Each preflight rejects a product TypeFact whose ID does not match its function ID and table position. |

The RED selector failed at all five raw preflights for all three malformed cases. Each consumer accepted the table: the raw cell totals were `3` for noncanonical, `4` for reordered, and `36` for duplicate IDs, with 32 OpCall result references per fixture. After the fix, each case returns a raw preflight refusal with zero accepted cells; `corevalidate` reports clone not reached, and cgen/interp/originvalidate/pathoracle report zero owning index visits at their direct public boundaries.

The identity check is local to each consumer and applies to product-valued TypeFacts before OpCall result references can be used. It checks the function-ID prefix, exact suffix length, and `:type:<table-position>` suffix without constructing an unbounded expected string. Raw-cell, metadata, field, and `4*C+16` work limits are unchanged.

The bounded post-fix selector reran all `TestPhase40` controls in exactly five roots: `corevalidate` (11 top-level tests), `cgen` (14), `interp` (11), `originvalidate` (10), and `pathoracle` (10). An exact package-root and per-root top-level-name comparison passed with zero skipped or failed tests. This run retained the canonical `65536` exact / plus-one refusal controls and actual exact / one-short work reservations. JSON log: `/tmp/schway40-residual-consumers.jsonl`.

```sh
GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40MalformedProductTypeFactIDsStopBefore(Clone|Index)$' -count=1
GOCACHE=/tmp/ai-lang-verification-gocache go test -json -v ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40' -count=1 > /tmp/schway40-residual-consumers.jsonl
git diff --check
```

The RED run used the same five-root selector and failed before the source fix as required. Protected config and five research-cache hashes still match `/tmp/schway40-protected.json`; pre-existing config/state/lock/cache entries remain unstaged. No plan count or planning state changed. These implementation receipts return the residual to the parent for independent re-audit; `40-SECURITY.md` and validation status remain parent-owned.
