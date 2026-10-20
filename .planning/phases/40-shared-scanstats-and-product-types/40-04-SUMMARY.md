---
phase: 40-shared-scanstats-and-product-types
plan: "04"
subsystem: compiler
tags: [schway, products, scalar-loops, byte-scanning, verification]
requires:
  - phase: 39-scalar-longest-line
    provides: bounded file owner route and pinned longest_line behavior
  - phase: 40-shared-scanstats-and-product-types
    provides: local products, imported product identity, and owner-route product lowering from Plans 01–03
provides:
  - A single ordinary-source `lib.scan` producing all four `ScanStats` metrics in one scalar loop
  - A running `longest_line` entry that imports and projects `ScanStats` directly before owner release
  - Independent literal, mutation, public, physical-cleanup, native-lowering, source-successor, and installed-surface evidence
affects: [phase-41-wc, phase-42-final-evidence, shared-scan-consumers]
actuals:
  tokens: 46007
  tasks: 3
  commits: 10
  plan_head_before: f2a5aede023377a57cb3fed99c4674dfbe8bb696
  plan_head_after: ea5bd8ea231f2f5d13e1b3c2d8f1105b26921b37
tech-stack:
  added: []
  patterns:
    - Complete flat product construction after a scalar loop from bound scalar counters
    - Exact source-successor rows admitted independently by frozen-corpus consumers
key-files:
  created:
    - examples/longest_line/lib/scan.schway
    - cmd/schway/main_phase40_longest_line_test.go
    - internal/compiler/session/session_phase40_fixture_ledger_test.go
    - testdata/phase40/new-fixture-ledger.json
    - .planning/phases/40-shared-scanstats-and-product-types/40-TRANSITION.md
  modified:
    - examples/longest_line/lib/longest_line.schway
    - examples/longest_line/longest_line.schway
    - internal/compiler/syntax/parser.go
    - internal/compiler/check/scalar.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/cgen/cgen_program.go
    - internal/compiler/session/session_phase40_product_test.go
    - internal/compiler/surfacemanifest/manifest.go
    - .planning/PRODUCT-ROADMAP.md
    - .planning/LANGUAGE-MATURITY.md
key-decisions:
  - "Keep the scan state scalar and construct the complete product only after the loop; do not add product carries, parameters, resources, or general expression scheduling."
  - "Keep `lib.longest_line` as a delegating compatibility helper while the executable entry imports `lib.scan` and projects the product itself."
  - "Admit only three exact current-source successors and retain the previous Phase39 ledger and M007 evidence bytes unchanged."
  - "Retain z1g, trz, and z1s as dormant until a named consumer demonstrates their recorded trigger."
patterns-established:
  - "A completed scalar control-flow body may construct a flat product tail from already-bound scalar values, with each independent consumer validating the same narrow boundary."
  - "Source inventory evolution uses exact predecessor/successor tuples; historical acceptance corpora remain immutable."
requirements-completed: [REC-01, REC-02, MOD-08, APP-17, MOD-09, DX-25]
coverage:
  - id: D1
    description: "The actual longest_line source imports the shared four-metric scanner, projects its result, and preserves the public interpreter/native answer."
    requirement: MOD-09
    verification:
      - kind: integration
        ref: "TestPhase40SharedScanPublicTracer"
        status: pass
    human_judgment: false
  - id: D2
    description: "All four scanner fields have independent literal answers and reached metric-specific defects on both engines."
    requirement: REC-01
    verification:
      - kind: unit
        ref: "TestPhase40ProductLiteralFields; TestPhase40ScanMetricMutationControls"
        status: pass
    human_judgment: false
  - id: D3
    description: "Flat product validation, imported type identity, and the specialized owner route remain bounded and reject adjacent unsupported forms."
    requirement: REC-02
    verification:
      - kind: unit
        ref: "Plan40-01/02/03 exact selectors; TestPhase40InstalledProductSurface"
        status: pass
    human_judgment: false
  - id: D4
    description: "The direct type/function import and projection preserve nominal identity through the bounded file-owner route."
    requirement: APP-17
    verification:
      - kind: integration
        ref: "TestPhase40SharedScanPublicTracer; TestPhase40SharedScanSourceIdentity"
        status: pass
    human_judgment: false
  - id: D5
    description: "Two independent historical-source consumers admit exactly two replacements and the new scanner while rejecting every named ledger defect."
    requirement: MOD-08
    verification:
      - kind: unit
        ref: "TestPhase40FixtureLedgerAdmissions; TestPhase40FixtureLedgerControls"
        status: pass
    human_judgment: false
  - id: D6
    description: "Installed `surface --json` describes the admitted product boundary and its refusals with drift and overclaim controls."
    requirement: DX-25
    verification:
      - kind: integration
        ref: "TestPhase40InstalledProductSurface"
        status: pass
    human_judgment: false
duration: 55min
completed: 2026-10-20
status: complete
---

# Phase 40 Plan 04: Shared ScanStats and product types Summary

**One ordinary-source scan now computes all four `ScanStats` fields in a scalar loop and powers the real `longest_line` owner route through direct product projection.**

## Performance

- **Duration:** 55 min
- **Started:** 2026-10-20T04:11:11Z
- **Completed:** 2026-10-20T05:05:44Z
- **Tasks:** 3
- **Files modified:** 37

## Accomplishments

- Added `lib.scan` with one byte-reading scalar loop for LF lines, ASCII-whitespace words, raw bytes, and maximum LF-excluded line length. It constructs the complete four-field product after the loop from bound counters.
- Routed the actual `longest_line` entry through explicit `ScanStats` and `scan` imports and direct `longest_line_bytes` projection before owner release; the retained scalar helper delegates to the shared scan.
- Established 120 literal field results, 14 reached metric-specific engine mutants, 24 public matrix subjects, eight public mutation subjects, ten physical-cleanup subjects, and four-field O0/O3/O3-LTO native projections.
- Added exact three-row source successor admission in two independent consumers, preserving Phase39 historical ledger and acceptance bytes and M007 archive, raw-phase, golden, and receipt paths.
- Updated the installed product surface, live maturity census (172 programs, 5,695 lines, maximum 193), roadmap, and transition evidence with named local checks and explicit remaining limits.

## Task Commits

Each task retained separate RED evidence and implementation commits:

1. **Task 1: Run longest_line through the real shared four-metric source scan** — `7a78ac7a` (RED), `2e6a9a7e` (composition RED), `ee9a3f96` (GREEN); authorized amendment `bdb2ed49` scopes the required composition repair.
2. **Task 2: Pin all metric answers and reached defects on the actual scanner** — `dfa619f1` (RED), `faf86c11` (GREEN).
3. **Task 3: Admit exact source successors and publish the checked boundary** — `27974927` (ledger RED), `10cc7b6a` (surface RED), `d61ae273` (restore native tracer), `ea5bd8ea` (GREEN).

**Plan metadata:** captured by the final documentation commit recorded in the execution receipt and repository history.

Five RED evidence records were independently classified `RED_EVIDENCE_OK`, including the scalar-loop/product-tail composition and installed-surface cases.

## Files Created/Modified

- `examples/longest_line/lib/scan.schway` — the shared source implementation and four-field product construction.
- `examples/longest_line/lib/longest_line.schway`, `examples/longest_line/longest_line.schway` — compatibility delegation and direct public product consumption.
- `internal/compiler/syntax/parser.go`, `internal/compiler/check/scalar.go`, and core/origin/path/C17 consumers — narrow support for a complete product tail after scalar control flow.
- Phase40 and current Phase39 tests, `testdata/phase40/new-fixture-ledger.json`, and independent Phase34/36 successor controls — numeric, mutation, public, physical, identity, and inventory evidence.
- `.planning/PRODUCT-ROADMAP.md`, `.planning/LANGUAGE-MATURITY.md`, and `40-TRANSITION.md` — current capability boundary, census, seed dispositions, and next-capability recommendations.

## Decisions Made

The source loop remains scalar, with no product loop carry or product parameter. All four fields are constructed after the loop. The executable entry imports and projects the shared product directly; the old helper remains only as a compatibility delegate. Inventory consumers admit exact source tuples without rewriting historical corpora. The transition retains z1g, trz, and z1s as dormant because no measured trigger was found.

## Deviations from Plan

### Authorized scope amendment and correctness fixes

**1. Narrow scalar-loop/product-tail composition support**
- **Found during:** Task 1, after the classified source tracer RED.
- **Issue:** The parser selected the scalar loop body form and rejected the required complete `ScanStats` tail with `syntax.expected_linear_result`.
- **Fix:** Added focused RED coverage, then the narrowly scoped parser/checker/core/origin/path/interpreter/C17 support needed to construct a flat product after the loop. Product carries, parameters, resources, and general scheduling remain refused.
- **Files modified:** `internal/compiler/syntax/parser.go`, `internal/compiler/check/scalar.go`, `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/originvalidate.go`, `internal/compiler/pathoracle/pathoracle.go`, `internal/compiler/cgen/cgen_program.go`, with focused tests.
- **Verification:** Composition peers and affected local/import/owner regressions passed; the actual tracked-source public tracer passed on interpreter and native routes.
- **Committed in:** `bdb2ed49`, `2e6a9a7e`, `ee9a3f96`, and follow-up compiler/test changes in `faf86c11`.

**2. Restored a required bounded native tracer selector**
- **Found during:** Task 1 verification.
- **Issue:** The exact preceding Plan40-01 verification selected `TestPhase40LocalProductNativeTracer`, which had been removed by Plan40-03, leaving an empty selector instead of native evidence.
- **Fix:** Restored the bounded C17 O0 local-product tracer and required an explicit PASS record.
- **Files modified:** `internal/compiler/native/native_phase40_product_test.go`.
- **Verification:** The exact Plan40-01 selector ran the restored root successfully; no `[no tests to run]` marker remained.
- **Committed in:** `d61ae273`.

**Total deviations:** 2 scoped implementation/validation adjustments. The source-composition change was authorized by the dated execution amendment; neither adjustment widens the language boundary beyond the plan's required witness.

## Verification

The three exact Plan40-04 task selectors passed with all required roots present and no skipped subjects. The exact bounded Plan40-01/02/03 selectors passed, as did the five current-source Phase39 roots, Phase28 entry-class and Phase30 frozen-golden roots, and the live maturity census. The public scan tracer returned the independently expected `4\n` in both engines. The installed surface was exercised through `go run ./cmd/schway surface --json`. No broad package sweep or remote job was run.

The actual native scanner projections passed at O0, O3, and O3-LTO for all four fields. Physical read/free/close observers and sanitizer controls passed. Each independent Phase34/36 consumer rejected all twelve named defects and retained its faithful baseline. No selected root skipped.

## Issues Encountered

The missing product-tail composition and a native product-tail emission issue were exposed by RED evidence and fixed within the authorized narrow boundary. Updating live Phase28/30/34/36 consumers was needed to recognize the exact current source successors; frozen golden and historical receipt bytes were not regenerated. All affected focused regressions passed.

The SDK advanced the plan, recorded its metric/session/decisions, and updated roadmap and requirement traceability. Its progress updater found no `Progress:` body line, and requirement checkbox parsing did not match the bold requirement titles, so those two surfaces were left unchanged rather than reconstructed or manually inferred.

## User Setup Required

None — no external service or dependency configuration is required.

## Next Phase Readiness

Phase41 can import the same `lib.scan` implementation for `wc`. Its Unit file-entry and explicit-output route remain unadmitted; Phase41 must first pin the success, file-error, write-error, partial-output, output-limit, and cleanup contract. Phase42 owns final same-source macOS/Ubuntu receipts. MOD-08's unclassified deterministic probe remains unresolved, and no cold/warm latency distribution or human-readability result is claimed.

The fresh progress resolver reports Phase39 as the earliest verification blocker because this plan changed files covered by its report. The next route is `$gsd-execute-phase 39`, which resumes at verification rather than replaying its completed plans. Phase40 has four summaries and no verification report; after refreshing Phase39, `$gsd-execute-phase 40` is its safe verification-gate resume route.

## Deferred Issues

- MOD-08's deterministic `unclassified` probe remains visibly unresolved pending a concrete predicate; no result is inferred.
- Final dual-host acceptance receipts remain owned by EVD-18 in Phase42.
- Cold/warm latency and independent human-readability claims remain unmeasured.

---
*Phase: 40-shared-scanstats-and-product-types*
*Completed: 2026-10-20*

## Self-Check: PASSED

The summary and required source, ledger, and transition artifacts exist. All ten recorded plan commits are ancestors of the current plan head.

## Parent acceptance amendment — 2026-10-20

Independent final-source acceptance ran 48 exact required roots (719 names), four composition roots (seven names), and six historical/doc roots (31 names), with no failures or skips in the final logs. Raw logs and source revisions are retained in `evidence/40-LOCAL-ACCEPTANCE.json`. The extra historical negative-control run initially found a stale literal row count in `TestPhase30PreChangeGoldenIsNotInert`; commit `d108bc6d` derives its exact missing/expected counts from the pinned tables and the six-root rerun passed. This repairs the test expectation without changing its validator or frozen golden. Security, code review and canonical phase verification remain separate subsequent gates.

## Security closure evidence — 2026-10-20 (additive)

This appendix closes the four declared-defense gaps discovered during the Plan40-04 quality review. It does not create a fifth plan or alter the four-plan phase count. The implementation is committed for independent security re-audit; `40-SECURITY.md`, compliance status, and validation promotion remain parent-owned.

| Gap | Classified RED commit(s) | Fix or evidence commit |
| --- | --- | --- |
| T40-01 independent interpreter/C admission | `5d836453`, `24d2c631` | `35b335d5` |
| T40-02 all-kind raw preflight | `23edfc5b`, `54fd3ec1` | `4c91e2f6` |
| T40-07 real charged-work reservations | `006ae233`, `a1b0fc71`, `b9b5ae5f`, `bbef7631` | `84bdf4b9` |
| Exact manifest work claim | `362cb6bc` | `5dba12a9` |
| T40-SC active compiler ignorelist boundary | `28f1de46` | exact binding already existed; focused evidence now verifies it |

`cgen.Emit`, `EmitNative`, and `EmitApplication`, plus `interp.Run`, now derive their own product declaration, complete U64 field, ability, operand, and pure import-visibility facts. Direct raw-boundary tests bypass upstream validation through test seams and arm the owning guard, proving the local result changes when its guard is removed. The preflight tests cover all five raw consumers (`cgen`, `corevalidate`, `interp`, `originvalidate`, `pathoracle`) with unrelated-operation payloads, oversized metadata/fields, illegal kinds, and reached-before-clone controls. Existing raw-cell and field caps remain unchanged.

Product validation, declaration/import indexing, owner route lookups, interpreter runtime indexes, and C serialization/emission now consume work from their owning code paths. Exact and one-visit-short controls exercise the actual meters; the manifest and implementation retain `4*C+16` with the `262160` charged-work ceiling. The shared scanner's scalar loop, product-after-loop construction, and projection-before-owner-release path remain unchanged. The sanitizer dependency test uses a compiler test double that returns a specific `-print-resource-dir`: the exact resolved active compiler `share/asan_ignorelist.txt` is accepted, while project-local, sibling-suffix, and other compiler-version paths are rejected.

### Bounded verification receipts

With `GOCACHE=/tmp/ai-lang-verification-gocache`, exact JSON selector runs passed across 10 package roots and 62 top-level tests, with the root and child-name sets asserted independently and no skipped tests: `cgen` 10, `corevalidate` 9, `interp` 8, `originvalidate` 7, `pathoracle` 7; `check` 3, `modload` 1, `session` 6; `native` 6; `surfacemanifest` 5. Logs are retained in `/tmp/schway40-closure-consumers.jsonl`, `/tmp/schway40-closure-public.jsonl`, `/tmp/schway40-closure-native.jsonl`, and `/tmp/schway40-closure-manifest.jsonl`.

```sh
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/cgen ./internal/compiler/corevalidate ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40' > /tmp/schway40-closure-consumers.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/check ./internal/compiler/modload ./internal/compiler/session -run '^(TestPhase40ProductConstructionProjectionAndDiagnostics|TestPhase40ProductFileOwnerRoute|TestPhase40ScalarProductTailComposition|TestPhase40ProductTypeImportIdentityAndMergedLimits|TestPhase40ImportedProductTracer|TestPhase40LocalProductTracer|TestPhase40ProductImportDigestControls|TestPhase40ProductOwnerTracer|TestPhase40ProductSchemaCompatibility|TestPhase40SharedScanSourceIdentity)$' > /tmp/schway40-closure-public.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/native -run '^TestPhase40' > /tmp/schway40-closure-native.jsonl
GOCACHE=/tmp/ai-lang-verification-gocache go test -json ./internal/compiler/surfacemanifest -run '^TestPhase40' > /tmp/schway40-closure-manifest.jsonl
git diff --check
```

The protected project config and all five research-cache files still match the pre-dirty hashes recorded in `/tmp/schway40-protected.json`. Pre-existing state, milestone lock, and cache entries were left untouched and unstaged. This bounded run did not invoke or claim a full package sweep, full race, Linux run, or final host matrix. These receipts support re-audit; they do not replace the parent-owned security review or canonical phase verification.

### Closure self-check — PASSED

Both closure documents and all four raw JSON logs exist. All 14 listed RED/fix evidence commits are ancestors of `84bdf4b9`.

## Re-audit correction evidence — 2026-10-20 (additive; parent review pending)

The linked T40-02/T40-07/T40-15 corrections are committed within Plan40-04. This appendix does not add a plan, change plan counts, self-close `40-SECURITY.md`, or promote validation.

| Commit | Purpose |
| --- | --- |
| `5eafc84e` | Classified RED controls for exact/+1 OpCall result raw cells, import fanout, and the actual cgen sizing loop. |
| `efc9e4f0` | Per-peer product-result fact resolution, charged import-unit visits, and cgen serialization-count carry-forward. |
| `23b3bb73` | Logged actual raw-cell, fanout, reservation, and sizing observations from owning tests. |
| `bb2db481` | Asserted many-unused-product work against the fixture's actual `4*C+16` limit. |

Before the fix, each exact raw-call fixture was undercounted at `65535`. Twenty-four additional one-field imported declarations measured `144` instead of `168` local visits in cgen, interp, originvalidate, and pathoracle; the full C entry delta was `264` instead of `288`. The actual duplicate cgen sizing loop ran 42 times. After the fix, all five raw boundaries measured `65536` exact cells. Core's clone witness is true at exact and false at plus one; cgen/interp/origin/path observed `65539` exact-path visits and zero for plus-one pre-index refusal. Each local import meter now records a `168` delta for 24 imports, and cgen's full entry records `288`. Exact/one-short owning reservations observed cgen `323/322`, interp `244/243`, origin `183/182`, and path `188/187`, with the one-short call refused. Cgen's 42-product case measured 340 visits and zero sizing-header visits; its 85-cell fixture has the unchanged `4*C+16=356` bound. No limit or manifest claim changed.

Fresh JSON runs asserted package-root and per-root name inventories separately: 51 Phase40 tests across cgen (13), corevalidate (10), interp (10), originvalidate (9), and pathoracle (9), plus eight selected session scanner/schema tests. All selected roots passed with no skips. Raw logs are `/tmp/schway40-reaudit-measurements.jsonl`, `/tmp/schway40-reaudit-consumers.jsonl`, and `/tmp/schway40-reaudit-session.jsonl`; exact commands and the RED excerpts are in the additive re-audit section of `40-QUALITY-FIX.md`.

Protected config and five research-cache hashes matched `/tmp/schway40-protected.json`. Pre-existing protected/user-dirty files remained unstaged; no state, roadmap, or requirement updates were made. The implementation evidence is returned for independent parent re-audit, with the final security disposition pending.

### Re-audit correction self-check — PASSED

Both closure documents and all three passing JSON logs exist. Commits `5eafc84e`, `efc9e4f0`, `23b3bb73`, and `bb2db481` are ancestors of the current branch head; protected config and research-cache hashes still match the recorded baseline.

## Residual malformed-fact re-audit receipt — 2026-10-20 (parent review pending)

The final narrow T40-02/T40-15 residual is addressed by two required separate commits: `176de4a9 test(40-04): reject malformed product fact IDs` and `45154f76 fix(40-04): reject malformed product type facts`. Five consumer-local raw preflights now reject product TypeFact IDs that are noncanonical, out of table order, or duplicated at a different table position. The test fixtures carry 32 OpCall result references and prove rejection before core clone or any other owning index begins.

The test-first run failed at all five boundaries for noncanonical, reordered, and duplicate cases, measuring accepted raw-cell totals `3`, `4`, and `36`. The post-fix exact Phase40 selector passed with a separately asserted package-root inventory and per-root top-level test-name inventory: `corevalidate` 11, `cgen` 14, `interp` 11, `originvalidate` 10, and `pathoracle` 10; no failures or skips. The same selector retained canonical `65536` exact / plus-one raw cell controls and actual observed-work exact / one-short reservation controls. Full verbose JSON is retained at `/tmp/schway40-residual-consumers.jsonl`.

```sh
GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40MalformedProductTypeFactIDsStopBefore(Clone|Index)$' -count=1
GOCACHE=/tmp/ai-lang-verification-gocache go test -json -v ./internal/compiler/corevalidate ./internal/compiler/cgen ./internal/compiler/interp ./internal/compiler/originvalidate ./internal/compiler/pathoracle -run '^TestPhase40' -count=1 > /tmp/schway40-residual-consumers.jsonl
git diff --check
```

The config and five research-cache hashes match `/tmp/schway40-protected.json`; pre-existing user-dirty planning files remain unstaged. No plan/state advancement, security self-closure, validation promotion, or new plan/summary was made. This receipt is implementation evidence for the independent parent re-audit; the security disposition remains pending.
