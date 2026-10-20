---
phase: "40"
slug: "shared-scanstats-and-product-types"
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-10-19"
---

# Phase 40 — Validation Contract

Planning baseline (retained for provenance): All new roots/subjects below are to CREATE during their owning task, beginning with a failing check. Source inspection at planning HEAD found zero TestPhase40 roots. No Go/native/sanitizer project tests were run in planning. Existing Phase39 commands are historical proven runner patterns, not new Phase40 passes.

## Infrastructure, scheduling and failure policy

Go 1.24 standard library, existing bounded CLI/native runners, private temporary build dirs, installed Clang. Run at checkout root with GOCACHE=/tmp/ai-lang-verification-gocache, count=1, exact packages/selectors and explicit per-binary timeouts. No local go test ./..., whole-package sweep, full race/host matrix, capture-pressure corpus, dependency install or remote run. Required native/lane unavailability is a classified unavailable result with raw log and pending coverage, never a pass or skip.

Four sequential waves; shared core/check/peer files prohibit parallel mutation. Plan01 three tasks, Plan02 two, Plan03 three, Plan04 three: eleven tasks total. Phase-specific source→core→six-peer tracer fidelity overrides the generic five-file heuristic, as resolved by the parent: every impacted file/peer is explicitly owned. Estimates 78000/57000/82000/72000 tokens, factor 1, 0 calibration samples, low confidence; targeted source reads fit the 200k context envelope without dropping controls. No execution cost was measured.

Each command stores a raw verbose log, checks nonzero exit, every expected root PASS and any required SKIP/no-tests condition. Each root must itself assert its exact child names/counts below, including zero-count failure, then emit/retain the reached names in verbose logs. Required subjects disappearing, being skipped, timing out, truncating output or silently changing names makes evidence unavailable/failing. Source mutants must make exactly one intended edit, compile/check/run and disagree with the independently specified answer. Guard mutants must flip the owning peer's named assertion with upstream gates bypassed only by direct raw entry, never production bypass.

## Final per-task map

| Task | Wave | Witness / safety obligation | Requirements | Threat Ref | Status |
|---|---:|---|---|---|---|
| 40-01-01 | 1 | Local source-to-interpreter/C17 tracer | REC-01 | T-40-01/04 | pass |
| 40-01-02 | 1 | Closed values, raw facts and limits | REC-02 | T-40-01/02/04 | pass |
| 40-01-03 | 1 | Diagnostics/surface/schema/registry | DX-25 | T-40-03/04 | pass |
| 40-02-01 | 2 | Imported-product tracer | MOD-08 | T-40-05/06 | pass |
| 40-02-02 | 2 | Imported identities/limits/digests | MOD-08, REC-02, DX-25 | T-40-05/06/07/08 | pass |
| 40-03-01 | 3 | File-owner product tracer | APP-17 | T-40-09/10 | pass |
| 40-03-02 | 3 | Six independent route peers | APP-17, REC-02, DX-25 | T-40-09/12 | pass |
| 40-03-03 | 3 | By-value/native/physical/sanitizer | REC-01, APP-17 | T-40-10/11/12 | pass |
| 40-04-01 | 4 | Actual shared-scan public tracer | MOD-09, APP-17 | T-40-13/15 | pass |
| 40-04-02 | 4 | Literal metrics/mutations/public cleanup | MOD-09, APP-17, REC-01 | T-40-13/16 | pass |
| 40-04-03 | 4 | Exact successors and installed boundary | DX-25, MOD-08 | T-40-14/15 | pass |

## Exact task commands

A selected package may contain no matching root if another selected package owns it; the log must contain every listed root from its owning package. No root may be silently omitted. Expected root baseline at planning: new roots absent, existing registry/Phase35 roots present by source inspection. Gate literals match real Go verbose output; no comment-count grep proves a deliverable.

### 40-01-01

Packages: ./internal/compiler/session ./internal/compiler/native. Required roots: TestPhase40LocalProductTracer, TestPhase40LocalProductNativeTracer. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-01-01.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session ./internal/compiler/native -run '^(TestPhase40LocalProductTracer|TestPhase40LocalProductNativeTracer)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40LocalProductTracer TestPhase40LocalProductNativeTracer; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-01-02

Packages: ./internal/compiler/syntax ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen. Required roots: TestPhase40ProductSyntaxAndBounds, TestPhase40ProductConstructionProjectionAndDiagnostics, TestPhase40ProductRawCoreFactsAndPreflight, TestPhase40ProductOriginFactsAndBounds, TestPhase40ProductPathFactsAndBounds, TestPhase40ProductRuntimeValue, TestPhase40ProductC17FieldMapping. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-01-02.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/syntax ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen -run '^(TestPhase40ProductSyntaxAndBounds|TestPhase40ProductConstructionProjectionAndDiagnostics|TestPhase40ProductRawCoreFactsAndPreflight|TestPhase40ProductOriginFactsAndBounds|TestPhase40ProductPathFactsAndBounds|TestPhase40ProductRuntimeValue|TestPhase40ProductC17FieldMapping)$' -count=1 -v -timeout=60s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductSyntaxAndBounds TestPhase40ProductConstructionProjectionAndDiagnostics TestPhase40ProductRawCoreFactsAndPreflight TestPhase40ProductOriginFactsAndBounds TestPhase40ProductPathFactsAndBounds TestPhase40ProductRuntimeValue TestPhase40ProductC17FieldMapping; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-01-03

Packages: ./internal/compiler/session ./internal/compiler/surfacemanifest ./internal/compiler/core. Required roots: TestPhase40ProductSchemaCompatibility, TestPhase40LocalProductSurface, TestAllOperationKindsRegistered, TestAllOperationKindsHandledAtEverySite, TestPhase35CoreShape. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-01-03.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session ./internal/compiler/surfacemanifest ./internal/compiler/core -run '^(TestPhase40ProductSchemaCompatibility|TestPhase40LocalProductSurface|TestAllOperationKindsRegistered|TestAllOperationKindsHandledAtEverySite|TestPhase35CoreShape)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductSchemaCompatibility TestPhase40LocalProductSurface TestAllOperationKindsRegistered TestAllOperationKindsHandledAtEverySite TestPhase35CoreShape; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-02-01

Packages: ./internal/compiler/session. Required roots: TestPhase40ImportedProductTracer. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-02-01.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^(TestPhase40ImportedProductTracer)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ImportedProductTracer; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-02-02

Packages: ./internal/compiler/modload ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/session ./internal/compiler/surfacemanifest. Required roots: TestPhase40ProductTypeImportIdentityAndMergedLimits, TestPhase40ProductImportedRawIdentity, TestPhase40ProductImportedOriginIdentity, TestPhase40ProductImportDigestControls, TestPhase40TypeImportSurface. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-02-02.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/modload ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/session ./internal/compiler/surfacemanifest -run '^(TestPhase40ProductTypeImportIdentityAndMergedLimits|TestPhase40ProductImportedRawIdentity|TestPhase40ProductImportedOriginIdentity|TestPhase40ProductImportDigestControls|TestPhase40TypeImportSurface)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductTypeImportIdentityAndMergedLimits TestPhase40ProductImportedRawIdentity TestPhase40ProductImportedOriginIdentity TestPhase40ProductImportDigestControls TestPhase40TypeImportSurface; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-03-01

Packages: ./internal/compiler/session. Required roots: TestPhase40ProductOwnerTracer. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-03-01.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^(TestPhase40ProductOwnerTracer)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductOwnerTracer; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-03-02

Packages: ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen ./internal/compiler/surfacemanifest. Required roots: TestPhase40ProductFileOwnerRoute, TestPhase40ProductCoreOwnerLifecycle, TestPhase40ProductOriginAndOwnerControls, TestPhase40ProductFileOwnerPaths, TestPhase40ProductInterpreterOwnerControls, TestPhase40ProductEmitterOwnerControls, TestPhase40OwnerRouteSurface. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-03-02.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen ./internal/compiler/surfacemanifest -run '^(TestPhase40ProductFileOwnerRoute|TestPhase40ProductCoreOwnerLifecycle|TestPhase40ProductOriginAndOwnerControls|TestPhase40ProductFileOwnerPaths|TestPhase40ProductInterpreterOwnerControls|TestPhase40ProductEmitterOwnerControls|TestPhase40OwnerRouteSurface)$' -count=1 -v -timeout=60s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductFileOwnerRoute TestPhase40ProductCoreOwnerLifecycle TestPhase40ProductOriginAndOwnerControls TestPhase40ProductFileOwnerPaths TestPhase40ProductInterpreterOwnerControls TestPhase40ProductEmitterOwnerControls TestPhase40OwnerRouteSurface; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-03-03

Packages: ./internal/compiler/cgen ./internal/compiler/native. Required roots: TestPhase40ProductC17ByValueLowering, TestPhase40ProductNativeLowering, TestPhase40ProductNativeOwnerCleanup, TestPhase40ProductOwnerSanitizer. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-03-03.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/cgen ./internal/compiler/native -run '^(TestPhase40ProductC17ByValueLowering|TestPhase40ProductNativeLowering|TestPhase40ProductNativeOwnerCleanup|TestPhase40ProductOwnerSanitizer)$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductC17ByValueLowering TestPhase40ProductNativeLowering TestPhase40ProductNativeOwnerCleanup TestPhase40ProductOwnerSanitizer; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-04-01

Packages: ./cmd/schway. Required roots: TestPhase40SharedScanPublicTracer. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-04-01.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^(TestPhase40SharedScanPublicTracer)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40SharedScanPublicTracer; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-04-02

Packages: ./internal/compiler/session ./cmd/schway ./internal/compiler/native. Required roots: TestPhase40ProductLiteralFields, TestPhase40ScanMetricMutationControls, TestPhase40LongestLineSharedScanPublicMatrix, TestPhase40LongestLineMutationControls, TestPhase40SharedScanPhysicalCleanup, TestPhase40ProductNativeLowering. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-04-02.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session ./cmd/schway ./internal/compiler/native -run '^(TestPhase40ProductLiteralFields|TestPhase40ScanMetricMutationControls|TestPhase40LongestLineSharedScanPublicMatrix|TestPhase40LongestLineMutationControls|TestPhase40SharedScanPhysicalCleanup|TestPhase40ProductNativeLowering)$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40ProductLiteralFields TestPhase40ScanMetricMutationControls TestPhase40LongestLineSharedScanPublicMatrix TestPhase40LongestLineMutationControls TestPhase40SharedScanPhysicalCleanup TestPhase40ProductNativeLowering; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

### 40-04-03

Packages: ./internal/compiler/session ./internal/compiler/surfacemanifest. Required roots: TestPhase40FixtureLedgerAdmissions, TestPhase40FixtureLedgerControls, TestPhase40SharedScanSourceIdentity, TestPhase40InstalledProductSurface. Status: pass (2026-10-20 final local acceptance).

```sh
log=$(mktemp /tmp/schway40-40-04-03.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session ./internal/compiler/surfacemanifest -run '^(TestPhase40FixtureLedgerAdmissions|TestPhase40FixtureLedgerControls|TestPhase40SharedScanSourceIdentity|TestPhase40InstalledProductSurface)$' -count=1 -v -timeout=180s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase40FixtureLedgerAdmissions TestPhase40FixtureLedgerControls TestPhase40SharedScanSourceIdentity TestPhase40InstalledProductSurface; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:|\[no tests to run\]' "$log"
```

## Exact root / child inventories

Case names below are required literal subtest names. Roots with nested vectors assert the Cartesian product explicitly and fail on missing/extra/duplicate cases. More controls may be added only with named ownership; required cases cannot be silently removed.

### 40-01-01

- TestPhase40LocalProductTracer: interpreter, core-peer, origin-peer, path-peer.
- TestPhase40LocalProductNativeTracer: c17-O0.
- Both use actual parsed source Count/value and literal 7. No checker/native bypass. Aggregate five subjects.

### 40-01-02

- TestPhase40ProductSyntaxAndBounds: record-declaration, whitespace-fields-no-commas, written-order-and-comment-attachment, formatting-idempotence, recovery-gate-prevents-checking, empty-record-refused, one-field-record, per-record-field-limit-N, per-record-field-limit-N-plus-one, source-cell-limit-N, source-cell-limit-N-plus-one, type-node-limit-N, type-node-limit-N-plus-one, diagnostic-truncation-20, diagnostic-truncation-21.
- TestPhase40ProductConstructionProjectionAndDiagnostics: all-fields-declaration-order, all-fields-any-order, let-var-snapshot, repeated-projection-copyable, bound-local-return, unary-product-call-return, missing-fields-declaration-order-and-name-anchor, duplicate-field, duplicate-declared-field, unknown-field, wrong-field-type, unknown-projection-local, unknown-projection-field, non-u64-Bool, nested-product, resource-field, owner-field, ByteView-field, borrow-field, pointer-field, expression-valued-field, positional-field, shorthand-field, default-field, spread-field, product-parameter, copy-expression, chained-expression, equality, mutation, partial-initialization, product-loop-carry, U64-zero, U64-max, U64-max-plus-one, independent-causes-source-order, CRLF-and-unicode-spans, semantic-id-location-invariant, no-semantic-repairs.
- TestPhase40ProductRawCoreFactsAndPreflight and TestPhase40ProductOriginFactsAndBounds each independently: valid-complete-product, missing-field, duplicate-field, unknown-field, wrong-field-type, forged-type-id, duplicate-type-id, forged-field-map, forged-ability-grant, Bool-field, nested-field, resource-field, owner-field, view-field, borrow-field, pointer-field, raw-field-limit-N, raw-field-limit-N-plus-one, raw-cell-limit-N-before-clone, raw-cell-limit-N-plus-one-before-clone, metadata-bytes-N, metadata-bytes-N-plus-one, unreachable-facts-counted, product-work-N, product-work-N-plus-one, delayed-preflight-mutant, off-by-one-mutant. Origin root uses its own direct input preflight; pre-clone wording denotes before any own materialization.
- TestPhase40ProductPathFactsAndBounds, TestPhase40ProductRuntimeValue and TestPhase40ProductC17FieldMapping each: valid-complete-product, arbitrary-source-order, let-var-snapshot, repeated-projection-copyable, forged-type-id, forged-field-map, authority-field, raw-cell-limit-N, raw-cell-limit-N-plus-one, metadata-bytes-N, metadata-bytes-N-plus-one, product-work-N, product-work-N-plus-one, guard-mutant-reached.
- All raw peer tests use direct deep-copied in-memory subjects, not only checker output. Source/check independently enforce the same closed type/authority set. Quotas: fields 64/65, per-file cells 16384/16385, type nodes 4096/4097, merged/raw cells 65536/65537, product metadata bytes 4194304/4194305, charged visit counter 262160/262161. Source rows isolate type-node and cell caps rather than failing another cap first. Four-pass bound: <=4*C+16 charged visits per peer.

### 40-01-03

- TestPhase40ProductSchemaCompatibility: legacy-core-0-json, legacy-core-1-json, product-core-1, product-core-0-refused, unknown-schema-refused, evidence-0-mapping, evidence-1-mapping, product-evidence-1-mapping, reducer-legacy-schema-branch, product-digest-visible, legacy-optional-facts-absent.
- TestPhase40LocalProductSurface: complete-construction, let-projection, bound-local-return, arbitrary-field-order, current-budgets, product-parameters-refused, nested-authority-refused, type-import-not-yet-admitted (at Plan01), owner-product-not-yet-admitted (at Plan01), Unit-entry-absent, stale-manifest-control, overstated-form-control. After subsequent plans, phase-final surface tests assert the final supported contexts instead of freezing an intermediate refusal. Intermediate tests must be explicitly updated with the owning later plan.
- Existing TestAllOperationKindsRegistered, TestAllOperationKindsHandledAtEverySite, TestPhase35CoreShape remain exact compatibility roots. Register two new operations and all six dispatch consumers; retain old serialized OpConst bytes. Current count successor is 29+2 operation kinds and 25+3 optional operation fields; frozen corpus bytes remain unchanged.
- Source span/code/order/no-repair tests above also rerun when diagnostic implementation changes; they are not replaced by manifest agreement.

### 40-02-01

- TestPhase40ImportedProductTracer: complete-import, imported-complete-construction, interpreter, c17-O0, defining-module-facts. Expected literal 9. Uses actual modload/session flow.

### 40-02-02

- TestPhase40ProductTypeImportIdentityAndMergedLimits: explicit-type-and-fn-import, fn-only-missing-type, type-only-construction, type-only-function-refused, type-not-exported, exported-type-missing-declaration, duplicate-import-collision, duplicate-declaration, local-import-collision, same-name-equal-shape-distinct-module, mismatched-definition-identity, re-export-refused, canonical-module-order, independent-import-causes, merged-cell-limit-N, merged-cell-limit-N-plus-one, merged-declaration-limit-N, merged-declaration-limit-N-plus-one, merged-off-by-one-mutant.
- TestPhase40ProductImportedRawIdentity and TestPhase40ProductImportedOriginIdentity each: valid-import, missing-import-fact, hidden-type, forged-exported-status, forged-defining-module, forged-declaration-id, forged-call-result-type, forged-constructor-id, forged-projection-id, duplicate-type-import, same-shape-other-module, raw-cell-N, raw-cell-N-plus-one, work-N, work-N-plus-one, local-guard-mutant.
- TestPhase40ProductImportDigestControls: imported-body-edit, imported-field-name-edit, imported-field-order-edit, imported-field-type-refused, defining-module-edit, source-digest-changes, core-digest-changes, evidence-id-changes, no-stale-facts, loader-read-once.
- TestPhase40TypeImportSurface: type-and-function-items, explicit-inferred-result-type-import, complete-field-visibility, re-export-absent, privacy-absent, no-ABI-claim, stale-manifest-control, overstated-form-control.
- Path/interpreter/emitter root inventories additionally gain imported-wrong-module and imported-forged-visibility direct-entry subjects in this task. Every applicable guard is tested through its own boundary.

### 40-03-01

- TestPhase40ProductOwnerTracer: checker, raw-core, origin, path, interpreter-public, native-public, last-read-before-release. Temporary product carries raw byte count 6 for x LF last, expected U64 output 6 LF.

### 40-03-02

- Each of TestPhase40ProductFileOwnerRoute, TestPhase40ProductCoreOwnerLifecycle, TestPhase40ProductOriginAndOwnerControls, TestPhase40ProductFileOwnerPaths, TestPhase40ProductInterpreterOwnerControls and TestPhase40ProductEmitterOwnerControls requires: valid-route, early-release, double-release, missing-release, projection-after-release, forged-product-identity, forged-field-mapping, wrong-view-owner, authority-escape, unsupported-interleaving, pure-product-not-file-authority, Unit-entry-refused, product-parameter-refused, local-guard-mutant-reached.
- TestPhase40ProductInterpreterOwnerControls additionally: concurrent-invocation-isolation. Two invocations use distinct owners/inputs and observe one discharge each; no new cancellation/signal atomicity guarantee.
- TestPhase40OwnerRouteSurface: exact-product-owner-route, current-U64-output, pure-record-not-owner-authority, Unit-entry-absent, general-interleaving-absent, stale-manifest-control, overstated-route-control. Earlier local manifest tests are updated only for newly admitted exact type/owner contexts.

### 40-03-03

- TestPhase40ProductC17ByValueLowering: O0, O3, O3-LTO, source-order-independent-field-map, internal-layout-only-no-ffi-claim. C generation assertions do not substitute for native execution.
- TestPhase40ProductNativeLowering: O0/pure, O0/owner, O3/pure, O3/owner, O3-LTO/pure, O3-LTO/owner. Each checks the literal four-field tuple and snapshot. Plan04 adds O0/shared-scan, O3/shared-scan, O3-LTO/shared-scan, with all four actual scanner projections per lane; no broad matrix.
- TestPhase40ProductNativeOwnerCleanup: success-one-release, cap-65536, cap-plus-one-65537, missing-file, unreadable-file, read-eio, malloc-null, early-release-core-refusal, physical-missing-free-mutant-reached, short-read-mutant-reached. Preserve exact existing file/error tuples and physical fault precedence.
- TestPhase40ProductOwnerSanitizer: valid-product-owner, injected-product-oob-control. Only initialized product-slot reads/owner-buffer lifetime on the changed route; strict C17 O1 ASan+UBSan, bounded probe, platform-appropriate leak setting. Faithful runs clean; private injected OOB runs nonzero with sanitizer class. No sanitizer/host pass claimed in planning.

### 40-04-01

- TestPhase40SharedScanPublicTracer: source-one-pass, direct-product-entry, interpreter-with-clang-unavailable, native-private-one-shot. Actual tracked scan returns (1,2,6,4) for x LF last; actual longest_line returns 4 LF. No host count or copied scanner.

### 40-04-02

- TestPhase40ProductLiteralFields: fifteen vector names below × lines/words/bytes/longest_line_bytes × interpreter/native = 120 independent field results. Build each projection once per native lane needed by this task, reuse binaries for inputs and account for every value.
- TestPhase40ScanMetricMutationControls: swapped-field-labels/longest_line_bytes, wrong-LF-delimiter/longest_line_bytes, dropped-final-suffix/longest_line_bytes, wrong-whitespace/words, dropped-word-start/words, wrong-bytes-field/bytes, wrong-line-count/lines; each × interpreter/native = 14 reached mutant subjects plus faithful controls per engine. A words-only mutant must be compared to words.
- TestPhase40LongestLineSharedScanPublicMatrix: first ten vectors below plus whitespace-only and max-file-size × interpreter/native = 24 subjects.
- TestPhase40LongestLineMutationControls: faithful, swapped-field-label-mutant, wrong-lf-delimiter-mutant, dropped-final-suffix-mutant × interpreter/native = 8 subjects.
- TestPhase40SharedScanPhysicalCleanup repeats the ten exact native cleanup subjects above against the actual shared source.
- TestPhase40ProductNativeLowering adds the three actual shared-scan optimization children above; the task command explicitly selects this root.

| Vector | Exact input | Literal (lines, words, bytes, longest_line_bytes) |
|---|---|---|
| empty | empty bytes | (0,0,0,0) |
| lf-only | LF | (1,0,1,0) |
| two-lf | LF LF | (2,0,2,0) |
| one-byte-lf | a LF | (1,1,2,1) |
| crlf | CR LF | (1,0,2,1) |
| nul-byte | a 00 b c | (0,1,4,4) |
| unterminated-suffix | x LF last | (1,2,6,4) |
| high-bytes | C3 A9 | (0,1,2,2) |
| middle-shorter | ab LF c | (1,2,4,2) |
| two-equal-lines | ab LF cd LF | (2,2,6,2) |
| all-six-ascii-whitespace | a TAB b VT c FF d CR SPACE e LF f | (1,6,12,10) |
| max-file-size | 65536 x bytes | (0,1,65536,65536) |
| whitespace-only | bytes 09 0A 0B 0C 0D 20 | (1,0,6,4) |
| adjacent-whitespace | a SPACE TAB SPACE b | (0,2,5,5) |
| whitespace-boundary-neighbors | bytes 08 09 0E 20 1F 21 | (0,3,6,6) |

### 40-04-03

- TestPhase40FixtureLedgerAdmissions: phase34, phase36. Each independently accepts exact predecessor→successor source hashes for the two changed paths plus new scan path, then asserts historical byte equality.
- TestPhase40FixtureLedgerControls: phase34 and phase36 × missing-row, extra-row, duplicate-row, unsorted-row, wrong-predecessor, wrong-successor, malformed-hash, blank-reason, unsafe-path, old-frozen-path, missing-tracked-source, extra-tracked-source = 24 defect subjects. Each asserts a faithful baseline before/after and byte snapshots.
- TestPhase40SharedScanSourceIdentity: exact-three-source-closure, one-scan-loop, scalar-loop-state, product-after-loop, direct-entry-import-and-projection, helper-delegates-no-copy, actual-callee-edit-reaches-entry, adapter-binding-bytes-unchanged, historical-ledgers-and-goldens-unchanged, current-maturity-census.
- TestPhase40InstalledProductSurface: public-surface-json, local-forms, explicit-type-imports, exact-product-owner-route, neighboring-refusals, actual-diagnostic-spans-order-codes, no-semantic-repairs, Unit-still-absent, stale-manifest-control, overstated-product-control.

## Reused proven regression commands

Run after the final shared-source and inventory changes. Preserve original expected outputs/tuples and adapt only exact current source-copy/mutation/successor seams. These are commands to execute later, not planning receipts.

- Task 39-01-01: Run one real longest-line file through both public engines
log=$(mktemp /tmp/schway39-tracer.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase39LongestLinePublicFileRunTracer$' -count=1 -v -timeout=120s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && rg -q '^--- PASS: TestPhase39LongestLinePublicFileRunTracer ' "$log" && rg -q '^=== RUN   TestPhase39LongestLinePublicFileRunTracer/interpreter-with-clang-unavailable$' "$log" && rg -q '^=== RUN   TestPhase39LongestLinePublicFileRunTracer/native-private-one-shot$' "$log" && ! rg -q -- '--- SKIP:' "$log"
- Task 39-01-02: Ship the self-contained example with literal answers and reached semantic controls
log=$(mktemp /tmp/schway39-answers.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway ./internal/compiler/session -run '^TestPhase39LongestLine(PublicFileRunTracer|PublicFileMatrix|PublicMutationControls|AnswersAndDefects|BindingIdentity)$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in PublicFileRunTracer PublicFileMatrix PublicMutationControls AnswersAndDefects BindingIdentity; do rg -q "^--- PASS: TestPhase39LongestLine${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:' "$log"
- Task 39-01-03: Keep live source census and historical manifest admission exact
log=$(mktemp /tmp/schway39-live-census.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^(TestPhase28EntryExitClassManifest|TestPhase28EntryExitClassManifestIsNotInert|TestPhase30PreChangeGolden|TestPhase30PreChangeGoldenIsNotInert|TestLanguageMaturityCountsAreCurrent)$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && for root in TestPhase28EntryExitClassManifest TestPhase28EntryExitClassManifestIsNotInert TestPhase30PreChangeGolden TestPhase30PreChangeGoldenIsNotInert TestLanguageMaturityCountsAreCurrent; do rg -q "^--- PASS: ${root} " "$log" || exit 1; done && ! rg -q -- '--- SKIP:' "$log"
- Task 39-02-01: Pin public cap, unreadable and exact acquisition-error behavior
log=$(mktemp /tmp/schway39-outcomes.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway -run '^TestPhase39FileRunOutcomes$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && rg -q '^--- PASS: TestPhase39FileRunOutcomes ' "$log" && rg -q '^=== RUN   TestPhase39FileRunOutcomes/interpreter/' "$log" && rg -q '^=== RUN   TestPhase39FileRunOutcomes/native/' "$log" && ! rg -q -- '--- SKIP:' "$log"
- Task 39-02-02: Observe real frees, closes and fault precedence for this consumer
log=$(mktemp /tmp/schway39-physical.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$' -count=1 -v -timeout=600s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && rg -q '^--- PASS: TestPhase39LongestLinePhysicalCleanup ' "$log" && for subject in success-and-consumer-release cap-and-cap-plus-one read-eio malloc-null missing-free-mutant short-read-mutant; do rg -q "^=== RUN   TestPhase39LongestLinePhysicalCleanup/${subject}$" "$log" || exit 1; done && ! rg -q -- '--- SKIP:' "$log"
- Task 39-02-03: Admit only these two additions through the frozen-corpus gates
log=$(mktemp /tmp/schway39-ledger.XXXXXX); GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^TestPhase39FixtureLedger(Admissions|Controls)$' -count=1 -v -timeout=120s >"$log" 2>&1; result=$?; cat "$log"; test "$result" -eq 0 && rg -q '^--- PASS: TestPhase39FixtureLedgerAdmissions ' "$log" && rg -q '^--- PASS: TestPhase39FixtureLedgerControls ' "$log" && rg -q '^=== RUN   TestPhase39FixtureLedgerControls/phase34/' "$log" && rg -q '^=== RUN   TestPhase39FixtureLedgerControls/phase36/' "$log" && ! rg -q -- '--- SKIP:' "$log"


## Multi-source coverage audit

| Source | ID / obligation | Plans/tasks | Status |
|---|---|---|---|
| GOAL | Import one complete immutable source metrics scan; running longest_line projects under bounded ownership | 40-01 through 40-04; actual witness 40-04-01 | COVERED |
| REQ | REC-01 complete by-value U64 products | 40-01; 40-03-03; 40-04-02 | COVERED |
| REQ | REC-02 closed independent product boundary | 40-01-02; 40-02-02; 40-03-02 | COVERED |
| REQ | MOD-08 explicit imported nominal type/evidence identity | 40-02; 40-04-01/03 | COVERED |
| REQ | APP-17 actual file-owner product/projection entry | 40-03; 40-04-01/02 | COVERED |
| REQ | MOD-09 one ordinary-source four-metric scan | 40-04-01/02 | COVERED |
| REQ | DX-25 locatable diagnostics/exact installed manifest | 40-01-03; 40-02-02; 40-03-02; 40-04-03 | COVERED |
| RESEARCH | AST/parser/formatter and distinct product facts | 40-01-01/02 | COVERED |
| RESEARCH | Bound local snapshots / structural abilities / repeated projection | 40-01-01/02 | COVERED |
| RESEARCH | Source/type/merged/raw-before-clone/work budgets | 40-01-02; 40-02-02 | COVERED; exact limits resolved in Plan01 |
| RESEARCH | Schema reader/evidence/reducer compatibility census | 40-01-03 | COVERED; additive /1 chosen, provisional /2 superseded |
| RESEARCH | Nominal imports/canonical merge and source/type digest changes | 40-02 | COVERED |
| RESEARCH | Six independent owner/result peers, forged input and narrow refusal | 40-03-01/02 | COVERED |
| RESEARCH | O0/O3/O3-LTO, actual memory subject and physical release/fault controls | 40-03-03; actual scan successor 40-04-02 | COVERED |
| RESEARCH | Four literal metrics, LF/ASCII/raw bytes/suffix, metric-specific mutants | 40-04-01/02 | COVERED |
| RESEARCH | Missing-field anchor, source order, unit/privacy, semantic identity/no repairs | 40-01-02/03; 40-02-02 | COVERED |
| RESEARCH | Public current Phase39 regressions, exact source census and two independent successors | 40-04-02/03 | COVERED |
| RESEARCH | Dependency-free/current backend, no general registry or separate compilation | all plans | COVERED |
| CONTEXT | D-01 | 40-01-01; 40-04-01 | COVERED |
| CONTEXT | D-02 | 40-02-01/02; 40-04-01 | COVERED |
| CONTEXT | D-03 | 40-01-01/03; 40-02 | COVERED |
| CONTEXT | D-04 | 40-01-01/02 | COVERED |
| CONTEXT | D-05 | 40-01-01/02; 40-04-01 | COVERED |
| CONTEXT | D-06 | 40-01-01/02; 40-03 | COVERED |
| CONTEXT | D-07 | 40-01-02; 40-03-02; 40-04-01 | COVERED |
| CONTEXT | D-08 | 40-01-02/03; 40-02-02 | COVERED |
| CONTEXT | D-09 | 40-01-02/03; 40-02-02 | COVERED |
| CONTEXT | D-10 | 40-01-03; 40-02-02; 40-03-02; 40-04-03 | COVERED |
| CONTEXT | D-11 | 40-04-01/02 | COVERED |
| CONTEXT | D-12 | 40-03; 40-04-01/02 | COVERED |
| CONTEXT | D-13 | all four plans, independent control owners | COVERED |
| CONTEXT | D-14 | four sequential plans; 11 coherent tasks | COVERED |
| CONTEXT | D-15 | 40-01-02; 40-02-02; inherited per-peer gates | COVERED |
| CONTEXT | D-16 | 40-04-03 plus all preservation boundaries | COVERED |

No source gaps. Deferred Unit/wc/output composition belong to Phase41; final-source dual-host receipts to Phase42. General products/parameters/ABI/arity-N remain deferred exactly as context states.

## Spec-less probes and contributions

Both SPEC sections absent; fallback default ON. Edge report has 11 applicable items: 10 resolved explicit predicates lifted into PLAN must_haves.truths, 0 backstops, 1 MOD-08 unclassified flagged-unresolved assumption lifted into Plan02. No dismissals. Equality: 11 = 10 authored explicit + 1 flagged. This is coverage disposition, not passed execution. The unclassified input has no predicate to auto-resolve; report separately at verification without inventing a human-only gate.

| Requirement/category | Disposition | Owner / predicate |
|---|---|---|
| REC-01 adjacency | resolved explicit | Plan01 distinct nominal declarations and adjacent/duplicate labels |
| REC-01 empty | resolved explicit | Plan01 empty refusal/one-field/null refusal |
| REC-01 ordering | resolved explicit | Plan01 arbitrary written order/comments and label mapping |
| REC-02 boundary | resolved explicit | Plan01 source/raw/work exact N/+1 |
| REC-02 precision | resolved explicit | Plan01 exact U64 min/max/literal overflow |
| MOD-08 unclassified | flagged unresolved | Plan02 must_haves assumption; no manufactured predicate |
| APP-17 concurrency | resolved explicit | Plan03 invocation-local two-owner interpreter controls, existing cancellation scope |
| MOD-09 boundary | resolved explicit | Plan04 byte/whitespace/file boundaries |
| MOD-09 precision | resolved explicit | Plan04 exact byte-defined numeric cases |
| DX-25 boundary | resolved explicit | Plan01 cause cap/truncation/name-token anchor |
| DX-25 precision | resolved explicit | Plan01 exact byte spans and semantic rendering invariance |

Prohibition recall was applied to all six requirements. Candidate families were field correctness, identity/authority, snapshots/overflow, cleanup/privacy, source algorithm ownership and claims beyond measured evidence. Precision dropped ordinary engineering candidates into the named requirement/edge tests; canon security candidates refer to the STRIDE controls and $gsd-secure-phase (no new lint install). Existing explicit constraints already own no ABI, no copied/host algorithm and no unmeasured evidence claims. No distinct bespoke values/safety/ethics invariant survived: 0 kept, 0 descriptor-less items, 0 silently dropped kept items. Therefore no fabricated prohibition descriptor, green verdict or human-only checkpoint is added.

Active contribution results: API detector actually ran over nonempty final plan/Phase40 scope and returned detected:false (exit 1 is its documented negative verdict); no external integration matrix is fabricated. Assumption-delta detector returned detected:true for second/optional/choose; Plan01 records promote nominal defining-module/declaration identity, with scalar/sum identities retaining their own variants. ORM schema push detection found no Payload/Prisma/Drizzle/Supabase/TypeORM scope paths: no database push task. Compiler core schema is separately owned by the explicit compatibility matrix. Security ASVS1, block high; all plans have concrete unique T-40-01..16 and shared reserved T-40-SC. No UI/frontend/AI contract applies; syntax views do not create a frontend interface. Graph/intel/global-learnings disabled; no fabricated result.

## Transition and next consumers

Planning-time source inspection (historical): product forms/type imports were refused and actual longest_line owns the required future direct projection. Planning claims chosen future behavior only. Retain z1g dormant at QueryCommandFile/ordinary search without a measured gap; trz dormant at bounded readApplicationCapture/replay/physical observers without an unexplained named failure; z1s dormant at syntax.Format/checked-source without an actual contested-form reviewer. No experiment is promoted. Plan04 owns refreshing actual facts after execution.

Three useful next capability slices retain current context owners: (1) longest_line shared ScanStats, blocker product/import/owner route, complete slice these four plans, checker/evidence REC/MOD/APP controls, change priority on concrete refusal or genuine budget overrun; (2) wc using the same scan, blocker Unit/output/error laws, complete Phase41 exact three-field output, owner Phase41 output/checker and EVD-18 later, change priority if write/cleanup composition disagrees; (3) named-tool bounded key=value checker, blocker absent real tool/schema, complete finite-schema byte/line utility, future parser/tool owner and separately owned malformed/bounded evidence, change priority on actual JSON demand or smaller-format fit. No new requirement is promoted.

## Sign-off

- [x] All eleven task selectors and exact inventories execute successfully on final source.
- [x] All six peers have independent direct forged/lifetime controls and reached local guard mutants.
- [x] Four-metric literals, actual public utility, O0/O3/O3-LTO, focused sanitizer and physical cleanup are distinct verified claims.
- [x] Both successor consumers and historical preservation checks run with no missing/extra subjects.
- [x] Required unavailable/skipped lanes and MOD-08 unclassified flag remain visible, never green by omission.
- [x] Fresh execution evidence justifies nyquist_compliant promotion; until then false remains.

Status: validated. All eleven task rows have automated final-source evidence. Objective requirements are covered; the MOD-08 unclassified probe remains flagged unresolved and receives no coverage credit. Final hosted authority/receipts remain Phase42.

## Validation Audit — 2026-10-20

The parent independently ran the final plan union: 48 exact roots / 719 passing test and subtest names across 13 packages, then four composition roots / seven names and six historical/doc roots / 31 names. No selected test failed or skipped. `go build ./...` passed. Durable raw logs, exact selector, hashes and source revisions are in `evidence/40-LOCAL-ACCEPTANCE.json`. These are local macOS arm64 results, not host-matrix, full-race or latency-distribution evidence.

All six requirements have runnable automated controls; no objective coverage gap was found in the requirement/task map. The earlier planning matrix is retained above as intent provenance. The anonymous MOD-08 probe has no predicate and stays flagged unresolved; this audit does not turn it into a passed test. A newly run historical negative control exposed a stale removed-row count; commit `d108bc6d` fixes only that test expectation, and the six historical/doc roots then passed. Frozen golden and historical receipts were not regenerated. Code review, security and canonical goal verification follow this validation audit.

## Security audit coverage correction — 2026-10-20

The independent audit found that the passing selectors do not prove interpreter/emitter independent product admission or actual semantic traversal-work accounting. REC-02 and the associated T-40-01/02/07/15 defenses therefore have coverage gaps despite the existing green tests. Nyquist compliance is withdrawn until the scoped `40-QUALITY-FIX.md` work adds reached independent-guard, malformed-before-clone and observed consumer-work controls and independent re-audit closes them. Existing raw logs remain valid records of their selected tests, not proof of these missing guarantees.

## Validation Audit — final closure, 2026-10-20

The security coverage correction above is now resolved by actual independent guards, all-kind/malformed-ID pre-clone controls and observed work reservations, independently re-audited17/17closed. Code review found and fixed schema and type-namespace defects; independent re-review is clean. Parent executed every currently named Phase40 test plus current Phase39 and exact inherited schema/inventory controls:106package/root pairs,908passing names,13packages,0failures/skips. Exact selector, raw JSONL and hashes are in `evidence/40-FINAL-LOCAL-ACCEPTANCE.json`. All six objective requirements have automated evidence; nyquist compliance is restored. The anonymous MOD-08 probe stays flagged unresolved with no credit. No full-suite/race/hosted/readability/latency-distribution claim follows.

## Diagnostic UAT gap validation — 2026-10-20

Actual user feedback G-40-1 justifies Plan40-05's three bounded tasks; the
earlier eleven-task/four-wave baseline above is historical. Named-field,
constructor-local and retained CLI/Glow controls map40-05-01/02/03 to
DX-25/REC-02 and T-40-17/18/SC. The direct literal remains refused, the
bound-local correction checks, offending spans/codes/repair authority remain
unchanged, and short source markers align in retained Glow2.1.2 at width80.
Review additionally drove a red/green Unicode escaped-width control.

The parent final run selected eight diagnostic/compatibility roots and nine
current Phase39 roots:17 exact package/root pairs across6 packages,160
passing test/subtest events,0 failures/skips. `evidence/diagnostic-g40-1-final-checks.json`
pins source hashes, exact commands and raw JSONL hash. The first receipt
harness failed after executing tests because it counted a package PASS as a
nameless root; the corrected harness reran the bounded selection and required
exact nonempty root identities. A child-only CLI selector also intentionally
failed its complete-inventory assertion; the plan now selects the whole
bounded root. Neither harness result is substituted for the final receipt.

No full-package, full-suite, race, host-matrix, broad native, sanitizer or
capture-pressure lane was added. The earlier106-root/908-event receipt remains
historical at its recorded source, not newly repeated. Objective coverage is
validated; Test2 human wording acceptance remains pending, not inferred.

## Human acceptance closeout — 2026-10-20

Test2 now records the actual user's “okay cool so yeah lgtm then” after
conversation clarified the valid U64 literal versus temporary constructor
grammar restriction. SDK UAT-only completion passes; Test1 remains a
resolved historical issue. Both focused CLI diagnostic roots passed again
in this closeout turn. No source changed or broader test lane was repeated.
This is scoped assisted acceptance, not a human-readability study.
