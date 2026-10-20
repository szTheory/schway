# Phase 41: Explicit file output and wc — Pattern Map

**Mapped:** 2026-10-20  
**Files analyzed:** 35 tracked repository files  
**Analog paths named:** tracked source only

Phase41-specific test names below are proposed NEW roots from RESEARCH.md; they do not exist in source yet. The listed Phase39/40/37 tests are existing declarations verified in their source files. Existing scanners, bindings and runtime caps are reuse points, not assumed modifications.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|---|---|---|---|---|
| examples/longest_line/wc.schway (NEW) | component | file-I/O, transform | examples/longest_line/longest_line.schway + lib/scan.schway | role-match; current entry returns U64 and projects one field |
| examples/longest_line/README.md (NEW) | utility / guide | batch | examples/crc32/README.md | role-match |
| internal/compiler/check/check.go | route | request-response, transform | checkFileBytesProductEntry | exact role; U64/one projection shape must widen |
| internal/compiler/check/scalar.go | utility | transform | scalarBuilder.lower | exact write-op lowering |
| internal/compiler/corevalidate/corevalidate.go | route | transform | fileBytesOwnerLifecycleValid | exact independent-peer role |
| internal/compiler/originvalidate/originvalidate.go | route | transform | fileBytesProductOwnerOriginProblem | exact independent-peer role |
| internal/compiler/pathoracle/pathoracle.go | route | transform | validateFileBytesProductOwnerFunction | exact independent-peer role |
| internal/compiler/interp/interp.go | utility | file-I/O, streaming | validateFileApplicationEntryIndexed / RunApplication | role-match; file output currently auto-serializes U64 |
| internal/compiler/cgen/cgen_program.go | route | file-I/O, streaming | validateFileBytesOwnerFunction and application main lowering | role-match |
| internal/compiler/cgen/cgen.go | utility | streaming | schway_write_bytes / schway_application_output_failure | role-match; current C path merges cap and fwrite failure |
| internal/compiler/native/native_app.go, cmd/schway/main.go | utility, controller | request-response | RunOutcome / appRunExitCode | exact process-outcome pattern |
| internal/compiler/surfacemanifest/manifest.go | utility | transform | product_owner_route and shared_scan_result entries | exact surface pattern |
| Existing test extension points listed in Pattern Assignments | test | request-response, file-I/O, batch | Phase37–40 route, output, identity and guide controls | role-match; Phase41 selectors are NEW |

## Pattern Assignments

### Entry source, resolver and shared scan

**Analogs:** examples/longest_line/longest_line.schway lines 1-6, 12-49; examples/longest_line/lib/scan.schway lines 8-25; internal/compiler/modload/load.go lines 161-166; modload/resolve.go lines 78-105.

Keep wc beside longest_line.schway: the loader roots imports at the entry directory and module names resolve relative to it. The existing import syntax is:

```text
import lib.scan {
  type ScanStats
  fn scan
}
```

scan(ByteView) already returns flat ScanStats fields lines, words, bytes and longest_line_bytes; its single loop starts at scan.schway:15. Reuse it and project lines, words, and bytes in wc. Do not add a second counter loop or host primitive. The current entry’s acquire/view/call/projection sequence at longest_line.schway:44-49 is the source lifecycle analog; D-03 changes the result to Unit and adds multiple projections plus explicit writes.

### Checker and independent route peers

**Analog:** internal/compiler/check/check.go, checkFileBytesProductEntry, lines 5678-5768, 5789-5798.

The matcher validates source shape and imported product identity, creates type/place facts, then appends the compiler-owned release after projection:

```go
if !isEntryMain(function) || function.Parameter.Type.Constructor != "PathToken" ||
    function.ReturnType.Constructor != "U64" || ... {
  return refuse("check.file_bytes_owner_shape_unsupported", shapeMessage, body.Span)
}
...
phase24ReleaseOp(functionID, 4, places[1].ID, types[1].ID, acquireID, release)
```

Keep a separate finite Unit shape. Derive its allowed writes and required U64 projections from source facts; ensure release is after the last view read and before any write. Reuse scalarBuilder.lower in check/scalar.go:684-720 for literal write_text, U64 write_u64 and operand-free write_newline validation. That lowering alone does not authorize a file-backed Unit entry.

All four peers must derive admission independently, including the reachable pre-release helper effect closure. Their closest matches and useful anchors are:

- corevalidate/corevalidate.go, fileBytesOwnerLifecycleValid, lines 1923-2010; current guard requires PathToken -> U64 and accepts one product projection.
- originvalidate/originvalidate.go, fileBytesProductOwnerOriginProblem, lines 2228-2314; lines 2283-2290 compute the last ByteView read and require it before release.
- pathoracle/pathoracle.go, validateFileBytesProductOwnerFunction, lines 2457-2533; lines 2477-2509 compare complete acquire/borrow/release contracts and imported product identity.
- cgen/cgen_program.go, validateFileBytesOwnerFunction, lines 3582-3659; emitter validates bounded operation order before lowering.

Do not use checker admission as the peer proof. Existing test sources are check/check_phase40_owner_route_internal_test.go:84, corevalidate/corevalidate_phase40_owner_internal_test.go:10, originvalidate/originvalidate_phase40_owner_internal_test.go:10, pathoracle/pathoracle_phase40_product_test.go:191, interp/interp_phase40_owner_controls_internal_test.go:10 and cgen/cgen_phase40_product_test.go:218. They already use named early/double/missing-release, post-release, forged-identity, wrong-owner, authority-escape and route-guard-fault children; add Unit/write/effect-closure controls in that style.

### Interpreter, generated output and process outcomes

**Interpreter analog:** internal/compiler/interp/interp.go lines 765-799, 802-930, 1541-1563. The file runner buffers chunks under the output limit; the current file route appends the returned U64 and LF at 778-785. Preserve that legacy path, while Unit writes contribute only their explicit chunks and still charge the existing 65,536-byte cap. The admitted route must discharge its owner before output; keep the inherited abort-like pre-release defect exception explicit.

**C output analog:** internal/compiler/cgen/cgen.go lines 950-957 and cgen_program.go lines 1188-1215. Current generated writer returns the same false result for cap overflow and short fwrite; schway_application_output_failure always says “application output limit exceeded” and exits 65. Split these cases for D-06 and check final stdout fflush. Preserve accepted complete writes on cap crossing and never retry or rollback output. Existing cap patterns are interp/interp_phase27_output_test.go:16-50 and cgen/cgen_phase27_output_test.go:18-58. cgen/cgen_phase31_filebytes_test.go:175-220 derives the exact ordered FileError stderr table.

**Process mapping:** native/native_app.go lines 49-67 defines distinct RunExited and RunSignaled facts; lines 431-455 preserves the child outcome. cmd/schway/main.go lines 486-505 passes child exit codes through and maps signals separately. Extend public controls in cmd/schway/main_phase39_longest_line_test.go (TestPhase39LongestLinePublicFileMatrix and TestPhase39FileRunOutcomes) and main_exitcode_test.go (TestAppRunExitCode). Keep wrapper/capture errors separate from child outcome per D-07.

**No exact analog:** No existing test proves emitted C fwrite or fflush failure behavior, and a failing Go io.Writer cannot prove it. Add the proposed NEW TestPhase41GeneratedCWriteAndFlushFailures by faulting generated C/native execution directly. The native file-owner cleanup pattern in native/native_phase40_product_test.go:315-399 verifies allocation/free/open/close counts; extend for successful output and admitted output failures. The proposed TestPhase41UnitFileBrokenPipeOutcomes is also NEW and must retain signal, ignored-SIGPIPE EPIPE and capture outcomes separately.

### Shared-source identity, surface, diagnostics and guide

- session/session_phase40_product_test.go:951-1048 declares TestPhase40SharedScanSourceIdentity. It enumerates tracked .schway files, checks exact closure contents, and anchors direct import/call snippets. Update the independent expected inventory for wc. session/session_phase37_reuse_test.go:40-100 (TestPhase37CRC32SingleCopyAndIdentity) is the mutation pattern: edit one shared library in a clone and prove both importers’ identities change. Extend with exact source and fixture joins; do not alter old ledgers.
- surfacemanifest/manifest.go:195-202 states the current U64 route, refused Unit neighbor and shared scan contract. manifest_phase40_product_test.go:249-323 mutates stale and overstated route copies and requires the surface checker to catch them. Extend both the route description and refused-neighbor checks; keep U64 decimal-plus-LF explicit.
- cmd/schway/main_phase40_diagnostics_test.go:40-120 (TestPhase40ProductDiagnosticGuidance) uses short source examples, runs the public check command, and checks locatable errors plus a passing correction. Add a NEW Unit/output guidance root with the offending form and minimal correction named.
- examples/crc32/README.md:1-38, 54-78 and cmd/schway/main_phase37_guide_test.go:529-620 (TestPhase37GuideCleanCheckout) are the guide analog. The test copies only git-ls-files entries, rejects ignored outputs in the copied source set, and executes marked commands. Use independently calculated literal answers, both engines, exact error tuples and ignored output locations.

### Proposed Phase41 roots (all NEW)

Use RESEARCH.md’s selectors: TestPhase41UnitFileOwnerRoute; TestPhase41UnitFileOwnerLifecycle; TestPhase41UnitFileOwnerOriginControls; TestPhase41UnitFileOwnerPaths; TestPhase41UnitFileApplicationTracer; TestPhase41UnitFileApplicationOutputCap; TestPhase41UnitFileOutputLowering; TestPhase41GeneratedCWriteAndFlushFailures; TestPhase41UnitFilePhysicalCleanup; TestPhase41UnitFileBrokenPipeOutcomes; TestPhase41WCPublicTracer; TestPhase41WCIndependentByteAnswers; TestPhase41WCSharedScanIdentity; TestPhase41UnitOwnerRouteSurface; TestPhase41UnitFileDiagnosticGuidance; TestPhase41WCCleanCheckoutGuide.

## Shared Patterns

- Owner contract: fixed PathToken/FileBytes/ByteView ABI, compiler-generated release tied to acquisition, every peer checks provenance and order independently.
- Output: keep logical write chunks atomic with respect to the application cap; separate cap overflow from transport failure; Unit has no implicit value or newline.
- Errors/outcomes: retain the path-free FileError table; keep raw child signal, exit status, capture status and wrapper/tool failure as distinct observations.
- Shared source: sibling import root plus exact tracked-source census and independently authored output answers.

## No Analog Found

| File/obligation | Role | Data Flow | Reason |
|---|---|---|---|
| NEW generated-C write/flush fault test | test | streaming | No existing test reaches emitted C short-write and final-flush failures; add direct C/native fault subjects. |

## Metadata

**Analog search scope:** longest_line source, file-owner checker/peers, interpreter, C emitter, native runner/CLI, session identity, surface, diagnostics and guide tests.  
**Files scanned:** 35 tracked source/test files; 32 analog paths named above are git-tracked.  
**Pattern extraction date:** 2026-10-20

