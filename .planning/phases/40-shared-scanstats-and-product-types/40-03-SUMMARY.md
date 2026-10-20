---
phase: 40-shared-scanstats-and-product-types
plan: "03"
subsystem: compiler
tags: [product-types, file-owners, native-c17, sanitizers, tdd]

requires:
  - phase: 40-01
    provides: ByteView and product declaration foundation
  - phase: 40-02
    provides: Imported product construction, returns, and projection
provides:
  - Narrow product-returning imported call through a live file owner and checked U64 projection
  - Independent route and lifecycle controls at six compiler peers, plus a truthful installed surface
  - Executed by-value C17 optimization, physical cleanup, and focused sanitizer evidence
affects: [40-04]

actuals:
  tokens: 33776
  tasks: 3
  commits: 7
commits: 7
plan_head_before: 1c56358dc8b95b8ee04b04f81c56ecb76a602f5a
plan_head_after: 4da31eec83c15f68ccb82948b73c8c2520751580

tech-stack:
  added: []
  patterns:
    - Each compiler peer derives its file-owner/product route independently and has a reached local guard-fault control.
    - Native by-value results are executed at O0, O3, and O3-LTO; cleanup and sanitizer claims use observed process outcomes.
key-files:
  created:
    - internal/compiler/phase40productfixture/fixture.go
    - internal/compiler/check/check_phase40_owner_route_internal_test.go
    - internal/compiler/corevalidate/corevalidate_phase40_owner_internal_test.go
    - internal/compiler/originvalidate/originvalidate_phase40_owner_internal_test.go
    - internal/compiler/pathoracle/pathoracle_phase40_product_test.go
    - internal/compiler/interp/interp_phase40_owner_controls_internal_test.go
    - internal/compiler/native/native_phase40_product_test.go
    - .planning/phases/40-shared-scanstats-and-product-types/40-03-03-RED.json
  modified:
    - internal/compiler/check/check.go
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/originvalidate/originvalidate.go
    - internal/compiler/pathoracle/pathoracle.go
    - internal/compiler/interp/interp.go
    - internal/compiler/cgen/cgen_program.go
    - internal/compiler/native/bindings.go
    - internal/compiler/surfacemanifest/manifest.go
key-decisions:
  - "Keep the admitted route narrow: FileOwner/ByteView, imported product-returning call, checked U64 field projection, release after the last view read, then the U64 tail call."
  - "Keep route derivation and negative controls local to each peer; a producer or prior validator cannot establish a consumer's authority."
  - "Permit only Clang's exact compiler-reported ASan ignorelist resource in the native binding dependency classifier so the required sanitizer lane remains manifest-confined."
patterns-established:
  - "Independent owner/product lifecycle matchers pair valid routes with direct forged-core negatives and an armed local guard mutant."
  - "By-value C17 projection claims require actual execution at all three specified optimization lanes."
requirements-completed: []
coverage:
  - id: D1
    description: "Product-returning imported call projects a checked U64 while the ByteView owner remains live, then releases before the U64 tail call."
    verification:
      - kind: integration
        ref: "go test ./internal/compiler/session -run ^TestPhase40ProductOwnerTracer$"
        status: pass
    human_judgment: false
  - id: D2
    description: "Six compiler peers independently admit the route and reject forged identity/mapping, owner mismatch, lifecycle faults, authority escape, and unsupported contexts; the installed route surface matches those limits."
    verification:
      - kind: unit
        ref: "GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/check ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/interp ./internal/compiler/cgen ./internal/compiler/surfacemanifest -run '^(TestPhase40ProductFileOwnerRoute|TestPhase40ProductCoreOwnerLifecycle|TestPhase40ProductOriginAndOwnerControls|TestPhase40ProductFileOwnerPaths|TestPhase40ProductInterpreterOwnerControls|TestPhase40ProductEmitterOwnerControls|TestPhase40OwnerRouteSurface)$' -count=1 -v -timeout=60s"
        status: pass
    human_judgment: false
  - id: D3
    description: "Pure and owner-returned product values preserve four U64 projections through real C17 O0/O3/O3-LTO execution; physical cleanup and focused ASan/UBSan controls distinguish the valid route from injected faults."
    verification:
      - kind: integration
        ref: "GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/cgen ./internal/compiler/native -run '^(TestPhase40ProductC17ByValueLowering|TestPhase40ProductNativeLowering|TestPhase40ProductNativeOwnerCleanup|TestPhase40ProductOwnerSanitizer)$' -count=1 -v -timeout=600s"
        status: pass
    human_judgment: false

duration: 45min
completed: 2026-10-20
status: complete
---

# Phase 40 Plan 03: Product Owner Route and Native Cleanup Summary

**Imported product returns now run through bounded file ownership, checked field projection, and post-read release, with independent peer controls and executed C17 cleanup and sanitizer evidence.**

## Performance

- **Duration:** 45 minutes
- **Started:** 2026-10-20T03:18:00Z
- **Completed:** 2026-10-20T04:03:24Z
- **Tasks:** 3
- **Files modified:** 25 implementation/test/evidence files (22 source/test files plus three RED receipts)

## Accomplishments

- The tracer's seven named subjects passed: checker, raw-core, origin, path, interpreter-public, native-public, and last-read-before-release. Both engines execute the imported `ByteView` to product-returning call against the file and return `6`; the owner remains live through its final view read, the checked U64 projection, and then releases before the tail call.
- Checker, raw-core, origin, path, interpreter, and C-emitter each passed the 13 named valid/negative subjects: `valid-route`, `early-release`, `double-release`, `missing-release`, `projection-after-release`, `forged-product-identity`, `forged-field-mapping`, `wrong-view-owner`, `authority-escape`, `unsupported-interleaving`, `pure-product-not-file-authority`, `Unit-entry-refused`, and `product-parameter-refused`. Each peer's own guard fault changed the direct result. The surface root passed its ten subjects, including stale and overstated manifest controls. Concurrent interpreter runs used separate owners and released each once.
- Real emitted C17 programs passed at O0, O3, and O3-LTO for both pure and owner-returned products. Each lane returned pure projections `1, 2, 3, 4` and owner projections `bytes=6`, `lines=2`, `marker=3`, and `tail=4`; constructor order and local snapshots were also exercised. These are execution results, not C-text inspection or a public ABI/layout claim.
- All ten required physical subjects ran: `success-one-release`, `cap-65536`, `cap-plus-one-65537`, `missing-file`, `unreadable-file`, `read-eio`, `malloc-null`, `early-release-core-refusal`, `physical-missing-free-mutant-reached`, and `short-read-mutant-reached`. The observer pinned the exact public error/stdout/stderr behavior and per-case release counts. A close-failure subcase freed acquired storage and returned path-private `FileUnavailable`. The missing-free and short-read mutants reached the physical observer and changed its outcome.
- The faithful product-owner ASan/UBSan subject completed cleanly; the injected product-slot out-of-bounds control produced an actual `AddressSanitizer: stack-buffer-overflow`. macOS leak detection used the existing phase29 leak option, so this is not a separate leak-sanitizer claim.

## Task Commits

1. **Task 40-03-01: Product owner tracer** — `d96e6ee3` (test), `ffd16fe1` (feat)
2. **Task 40-03-02: Independent route controls** — `9405b54e` (test), `39c3bec5` (fix)
3. **Task 40-03-03: By-value lowering and cleanup** — `7ae87199` (test), `3b3aef95` (fix), `4da31eec` (test)

The plan commit ledger measured 7 task commits from `1c56358dc8b95b8ee04b04f81c56ecb76a602f5a` through `4da31eec83c15f68ccb82948b73c8c2520751580`; the separate metadata commit follows this summary.

## Files Created/Modified

- `internal/compiler/check/check.go`, `corevalidate/corevalidate.go`, `originvalidate/originvalidate.go`, `pathoracle/pathoracle.go`, and `interp/interp.go` — peer-local route and owner-lifecycle validation/interpretation.
- `internal/compiler/cgen/cgen_program.go` and `surfacemanifest/manifest.go` — product-by-value emission and exact discoverable route limits.
- `internal/compiler/phase40productfixture/fixture.go` and the Phase 40 product tests — tracer, independent controls, native executions, and physical owner observations.
- `internal/compiler/native/bindings.go` — exact compiler-owned sanitizer resource classification.
- `.planning/phases/40-shared-scanstats-and-product-types/40-03-{01,02,03}-RED.json` — classified TDD red evidence.

## Decisions Made

- The widening is limited to the file-owner route and a U64 product projection. Unit entry, product parameters, general owner/scalar interleaving, borrowed result escape, and generic product authority remain unsupported.
- Independent peers retain their own route predicates and direct boundary controls; no shared matcher or upstream-verdict shortcut was introduced.
- Clang 21 reports `share/asan_ignorelist.txt` as an implicit sanitizer dependency. The binding classifier admits only that exact compiler resource; project-provided inputs remain constrained by the manifest.

## TDD Evidence

The three task RED runs exercised their named roots and were kept separate from implementation commits. Task 1's red evidence is in `40-03-01-RED.json`, Task 2's in `40-03-02-RED.json`, and Task 3's raw sanitizer RED identified the exact implicit Clang ignorelist dependency before the fix. The Task 3 classifier JSON was persisted after the GREEN commit even though its test-only RED run preceded implementation; this is a record-persistence ordering deviation, not a missing red run. All required bounded selectors and the focused binding regression roots passed afterward with no skips.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking issue] Admitted Clang's exact ASan ignorelist resource**
- **Found during:** Task 40-03-03
- **Issue:** The binding probe rejected Clang 21's compiler-owned `share/asan_ignorelist.txt` dependency before the required ASan/UBSan subjects could run.
- **Fix:** Allowed only the exact ignorelist file reported by the active compiler in the binding dependency classifier; project inputs remain manifest-confined.
- **Files modified:** `internal/compiler/native/bindings.go`
- **Verification:** Faithful sanitizer subject passed and the injected product OOB control was caught; focused binding manifest/snapshot/include-path regression roots passed.
- **Committed in:** `3b3aef95`

**Total deviations:** 1 auto-fixed (Rule 3)
**Impact on plan:** Required sanitizer coverage became runnable without widening package or project-input authority.

## Issues Encountered

- The optional broken-windows append for this deviation could not update `.planning/WINDOWS.md`: the SDK found its rendered table inconsistent with fenced JSON for row 13. The pre-existing issue is recorded in `deferred-items.md`; no unrelated ledger edit was made.
- No broad package sweep, full race run, or host matrix was run; verification stayed within the plan's exact selectors and focused binding regressions.

## Next Phase Readiness

- Plan 40-04 can exercise the shared scanner against this established owner/product route. APP-17 remains incomplete until the shipped shared scan source is consumed by actual `longest_line` calls; this plan does not claim that source-level completion.
- The SDK readiness check returned `0/4` for APP-17, REC-01, REC-02, and DX-25. Those requirement IDs remain pending. MOD-08's unclassified probe remains unresolved and unchanged.
- The compiler and native evidence is ready for the next planned shared-scan consumer; no missing Clang, LTO, ASan, or UBSan lane was skipped.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| `threat_flag: compiler-resource` | `internal/compiler/native/bindings.go` | Recognizes one compiler-reported ASan ignorelist as a toolchain dependency. The classification is exact-path scoped and does not grant arbitrary project includes; this toolchain resource was outside the plan's listed threat register. |

---
*Phase: 40-shared-scanstats-and-product-types*
*Completed: 2026-10-20*

## Self-Check: PASSED

- Summary and deferred-items files exist.
- All seven task commits are ancestors of the recorded plan head.
- Measured plan commit count is 7; base and after hashes match the persisted ledger.
