<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

### Exact raw-byte result
- **D-01:** Longest line excludes LF delimiters, includes a final unterminated
  suffix, counts CR/NUL/non-ASCII as bytes, and prints one decimal U64 plus LF.
  Empty and LF-only input print zero. No Unicode/locale compatibility claim.
- **D-02:** Use an ordinary-source exported unary longest_line(ByteView) -> U64
  and the existing bounded file/U64 entry. Keep the counting algorithm in
  Schway; no new compiler semantic, host counting primitive or dependency.

### File safety and independent answers
- **D-03:** Keep the binding-specific 65,536-byte cap and cap-plus-one refusal,
  exact existing FileError outcomes and path-free stderr, empty acquisition-
  failure stdout, and exactly-once acquired-owner discharge. Reuse existing
  file adapter/observer boundaries instead of a new I/O authority.
- **D-04:** Public interpreter/native results need independently authored
  literal byte answers and reached wrong-delimiter/final-suffix controls.
  Engine agreement or source reuse alone cannot establish numeric answers.

### Delivery boundary
- **D-05:** Target two plans, leading with a running end-to-end tracer before
  boundary expansion. Each plan names a consumer behavior or safety obligation.
  Required semantic widening or extra plans trigger scoped review. Product
  values, type imports, ScanStats, Unit output and full wc remain Phase 40/41.

### the agent's Discretion

Source module/file naming, scalar loop implementation, small fixture layout,
and test factoring can follow existing patterns. Planning uses source/static
checks only, with no project suites or remote dispatch. Future execution must
follow current verification and remote-authorization boundaries; no runtime
or timing receipt is implied by a planned command.

### Deferred Ideas (OUT OF SCOPE)

Flat scalar products/imported type identity/shared ScanStats belong to Phase 40;
Unit file output and wc belong to Phase 41; final hosted receipts to Phase 42.
Retain B1/D-13-02b with separate compilation. z1g/trz/z1s remain dormant at
query/search, bounded capture/replay and formatter/checked-source: no measured
navigation gap, unexplained named failure or contested-form consumer surfaced.
Living roadmap/maturity, seed triggers and the local Dashbit appraisal were
reviewed at this planning transition; no experiment or new requirement arose.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| APP-15 | A developer runs ordinary-source `longest_line(ByteView) -> U64` through the current bounded file-backed U64 entry on both public engines, with independent literal answers and reached delimiter/suffix controls. | Existing CRC32 `ByteView -> U64` helper/import and public file routes are direct analogs; see scalar loop, test APIs, and recommended two-engine vectors below. |
| APP-16 | The utility accepts 65,536 bytes and preserves exact existing outcomes for 65,537 bytes, missing/unreadable files, empty failure stdout, and exactly-once owner discharge. | Existing FileBytes adapter, FileError declaration/table, CLI outcome tests, and native physical observer provide the route and evidence patterns. |
</phase_requirements>

# Phase 39: Scalar longest_line — Research

**Researched:** 2026-10-19
**Domain:** Schway scalar byte scanning and bounded file-backed U64 applications
**Confidence:** HIGH for source fit and the accepted contract; runtime admission is not yet exercised.

## Summary

The current CRC32 example already demonstrates the needed source shape: an exported unary `ByteView -> U64` function loops over `byte_len`/`byte_at`, and a `PathToken -> U64` entry acquires `FileBytes`, borrows a `ByteView`, calls the helper, and returns its U64. Its loop uses mutable scalar state, `<`, `==`, `+`, and `if/else`; no subtraction or new compiler feature is needed for longest-line counting. [VERIFIED: examples/crc32/lib/crc32.schway:7-34; examples/crc32/crc32.schway:43-48]

Keep the scan in Schway source. Track the byte index, current line length, and maximum. At LF, compare and retain the current length, then reset it; otherwise increment it. After the loop, compare the remaining suffix. This counts CR, NUL, and high bytes uniformly, includes unterminated EOF data, and returns zero for empty or LF-only input. The accepted output and file boundary remain the locked D-01/D-03 contract. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:22-37]

**Primary recommendation:** Make two plans: first deliver the ordinary-source helper and a public interpreter/native tracer with independent answers and reached delimiter/suffix mutants; then add the bounded boundary matrix and actual native cleanup observation. Do not change the existing adapter, widen compiler semantics, or count bytes in Go/C. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:39-50, .planning/ROADMAP.md:47-59]

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Maximum line-byte scan | API / Backend | — | The exported Schway function owns counting; interpreter and C emitter execute the same source. The host does no count. [VERIFIED: examples/crc32/lib/crc32.schway:7-18; .planning/ROADMAP.md:55-59] |
| File acquisition, bounded view, and release | API / Backend | — | The existing FileBytes C binding owns OS open/read/allocation and reports typed acquisition failures; the Schway entry borrows its view and returns U64. [VERIFIED: examples/crc32/crc32.schway:11-48; examples/crc32/adapter.c:36-110] |
| CLI result and acquisition error presentation | API / Backend | — | The public source-file `run` routes supply PATH to the interpreter or native FileBytes adapter. The U64 application route prints the return; typed failures retain the existing CLI mapping. [CITED: README.md:99-105; cmd/schway/main_phase37_file_run_test.go:197-210] |

## Project Constraints (from AGENTS.md)

- Preserve Schway source as the counting authority. Keep safe behavior defined, and derive FFI/resource guarantees from checked facts. [CITED: AGENTS.md]
- Keep the Stage 0 host on Go 1.24 standard library and the native development path as readable C17 emitted to installed Clang. Prefer no new dependencies; a dependency must earn more than a copy-local implementation. [CITED: AGENTS.md; VERIFIED: go.mod:1-3]
- Preserve explicit ownership/resource discharge, formatter-owned Git-friendly source, and the distinction between deterministic fixtures, negative controls, properties, mutation, differential execution, and sanitizers. [CITED: AGENTS.md]
- Keep macOS/Linux as initial host priorities and avoid encoding Apple arm64 facts into the byte contract. Keep unsafe operations, FFI, secrets, and build authority explicit. [CITED: AGENTS.md]
- Planning artifacts are edited inside a GSD workflow. At planning transitions, compare the living roadmap/maturity documents with current source and named evidence; record relevant seed dispositions, preserve archived decisions, and state the three most useful next capabilities with blockers, slices, triggered guarantees, evidence/debt, owner, and reprioritization observation. [CITED: AGENTS.md]
- Prefer a runnable feature result. A second consecutive enabling phase without one triggers scope review; growing plan counts need a named user witness or safety obligation. Keep independent validation and negative controls attached to the capability; do not invent percentages, a new backend, or a general framework without a concrete consumer. [CITED: AGENTS.md]
- Project skill discovery found no `.codex/skills/` or `.agents/skills/` files. [VERIFIED: project skill inventory; AGENTS.md]

## Standard Stack

| Component | Version | Purpose | Why Standard |
|-----------|---------|---------|--------------|
| Schway source | Current repository language | Scanner and U64 file entry | The locked contract requires ordinary source and the repository already admits the byte loop and owner route. [VERIFIED: examples/crc32/lib/crc32.schway:7-18; examples/crc32/crc32.schway:43-48] |
| Go toolchain | `go 1.24` module baseline | Stage 0/compiler and Go test harness | The module declares Go 1.24; this phase adds no Go runtime feature or dependency. [VERIFIED: go.mod:1-3] |
| C17 / Clang | Installed native compiler | Compile the existing native application route and binding | This is the established native path. [CITED: AGENTS.md; .planning/PRODUCT-ROADMAP.md:407-411] |

No package installation or new external library is needed; the package legitimacy audit is not applicable. The native app may use the current FileBytes binding unchanged. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:26-34]

## Architecture Patterns

### System Architecture Diagram

```mermaid
flowchart LR
  P[CLI PATH] --> A[FileBytes acquire]
  A -->|success: bounded owner| V[Borrow ByteView]
  V --> S[Schway longest_line scan]
  S --> U[U64 return]
  U --> O[Decimal output plus LF]
  A -->|FileError| E[Path-free stderr, no stdout]
  V --> R[Owner discharge on return]
  U --> R
```

The current source spells the adapter declarations and entry route in `examples/crc32/crc32.schway`; the binding cap and cap-plus-one read are in `examples/crc32/adapter.c`. [VERIFIED: examples/crc32/crc32.schway:11-48; examples/crc32/adapter.c:36-110]

### Recommended Project Structure

Recommended names (the context leaves naming to the agent): [ASSUMED]

```text
examples/longest_line/
├── longest_line.schway                 # PathToken -> U64 app; import helper
├── file_bytes.bindings.json            # Existing binding contract, unchanged
├── adapter.c                           # Byte-identical existing adapter
├── adapter.h                           # Byte-identical existing header
└── lib/longest_line.schway              # Exported longest_line(ByteView) -> U64
cmd/schway/main_phase39_longest_line_test.go
internal/compiler/session/session_phase39_longest_line_test.go
internal/compiler/native/native_phase39_longest_line_test.go
```

Use `examples/crc32/{crc32.schway,lib/crc32.schway,file_bytes.bindings.json,adapter.c,adapter.h}` as the direct analog. If a self-contained example copies the binding files, keep the adapter/header/manifest byte-identical to the established sample and assert that identity; do not create a new I/O wrapper or edit the adapter. Put independent literal byte vectors in the Go test table rather than creating a fixture-generation framework. [VERIFIED: examples/crc32/crc32.schway:1-48; internal/compiler/session/session_phase37_crc32_test.go:113-145]

### Pattern: Scalar LF-delimited maximum

**What:** One pass with `index`, `current`, and `maximum` U64 state. Use `byte_len` as the bound and `byte_at` for each byte. On LF, retain `current` when `maximum < current`, then reset `current`; on other bytes, increment `current`. After the loop, compare `current` again so the final suffix is included. Use `maximum < current` rather than relying on `>`; no subtraction or start/end span calculation is needed. [VERIFIED: examples/crc32/lib/crc32.schway:7-18; examples/fizzbuzz.schway:7-34; contract: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:22-28]

**When to use:** This exact single-scan contract for `longest_line`; do not add product state or make host code count. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:26-28]

**Existing loop example:**

```schway
var i = 0
var n = byte_len(bytes)
while i < n {
  crc = crc_byte(crc ^ byte_at(bytes, i))
  i = i + 1
}
```

This excerpt is verbatim from the existing CRC32 library; its source also demonstrates mutable state and nested `if/else`. [VERIFIED: examples/crc32/lib/crc32.schway:10-16, 21-34]

### Pattern: Existing file/U64 entry

The established entry acquires the owner, obtains a borrowed view, invokes one unary helper, and returns U64. The foreign contract names `FileError` and a consuming release binding; let the existing compiler/runtime route discharge that owner exactly once. [VERIFIED: examples/crc32/crc32.schway:11-48]

The in-repo error type is exactly:

```schway
data FileError =
  | FileTooLarge
  | FileUnavailable
  | AllocFailed
```

[VERIFIED: examples/crc32/crc32.schway:38-41]

The expected acquisition tuples already pin these exact outcomes: `FileTooLarge` and `FileUnavailable` are exit 65, empty stdout, and `FileError.FileTooLarge\n` / `FileError.FileUnavailable\n`; injected allocation failure is exit 65, empty stdout, `FileError.AllocFailed\n`. Preserve these rows, plus path-free stderr, for the new consumer. [VERIFIED: examples/checksum/checksum.expected.json:62-145; cmd/schway/main_phase37_file_run_test.go:197-210]

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Bounded file reading and failure mapping | A new C/Go file reader, new error mapping, or a second cap | Existing FileBytes adapter and FileError ABI | It already reads through cap plus one, maps oversize/unavailable/allocation failure, and silently leaves presentation to the generated app. [VERIFIED: examples/crc32/adapter.c:53-110; examples/crc32/crc32.schway:38-48] |
| Owner cleanup proof | Model events as proof of actual free/close | Existing native observer/allocator/syscall wrapper boundary | Phase 37 observes physical allocations, frees, closes, byte reads, and reached mutants on the actual adapter. [VERIFIED: internal/compiler/native/native_phase37_filebytes_test.go:238-315] |
| Longest-line counting | A host primitive or standard-library line scanner | The Schway `ByteView` loop | D-02 keeps counting in ordinary source; host code only acquires/releases bytes. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:26-34] |

## Common Pitfalls

- Treat only LF as a delimiter. CR remains in the preceding line length; NUL and high bytes are ordinary bytes. A Unicode/locale interpretation is explicitly out of scope. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:22-25]
- Compare the final accumulator after the loop. A test where the final unterminated suffix is longer than earlier lines must fail if that comparison is removed. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:23-25, 35-37]
- The cap belongs to this binding, not all FileBytes programs. At 65,536 bytes the program succeeds; the adapter probes byte 65,537 and refuses if present. [VERIFIED: examples/crc32/adapter.c:36, 87-100; .planning/REQUIREMENTS.md:19, 28]
- A successful native result does not prove a correct count when interpreter and native share the same source. Compare each engine to literal expected answers first, then compare engines. Mutants must execute through the public routes and demonstrably differ from those answers. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:35-37]
- A model cleanup event does not prove a native free or descriptor close. Use the established physical observer seam for at least the app success and cap-plus-one paths. [VERIFIED: internal/compiler/native/native_phase37_filebytes_test.go:238-296]
- Do not echo a failed path or produce a partial U64 stdout result on acquisition failure. The existing adapter is silent and existing public tests check exit, stdout, and stderr tuples. [VERIFIED: examples/crc32/adapter.c:53-65; cmd/schway/main_phase37_file_run_test.go:197-210]

## State of the Art

Phase 39 is a composition milestone, not a checker or backend frontier change: current maturity records ByteView length/index loops, ordinary-source checksum libraries, local function imports, and the specialized bounded `PathToken -> U64` route as already demonstrated. Product construction/imports and file-backed Unit output remain later requirements. [CITED: .planning/LANGUAGE-MATURITY.md:1-32; .planning/REQUIREMENTS.md:27-42]

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | The suggested `examples/longest_line/` and test filenames fit existing naming conventions. | Recommended Project Structure | Low; rename paths during planning without changing semantics. |
| A2 | Candidate literal fixtures below are hand-counted directly from D-01; they have not been executed. | Validation Architecture | If an expected value is mistyped, it can reject correct implementation; keep the oracle independent and verify its literals during plan execution. |

## Open Questions

**Status: RESOLVED FOR PLANNING — no unresolved research questions.** Source inspection establishes that the existing file-owner route selects its unary helper by `ParameterType == "ByteView"` and `ReturnType == "U64"`, rather than a CRC-specific function name, and the current CRC library demonstrates the scalar byte loop, comparisons and updates required by longest_line. No unresolved design selection or semantic prerequisite remains. [VERIFIED: internal/compiler/check/check.go:4902; examples/crc32/lib/crc32.schway:7-34; examples/crc32/crc32.schway:43-48]

Checking and running the newly authored program remain future tracer acceptance gates, not an unanswered planning research question. This resolution claims source fit only: no Phase39 application or test was executed. An unexpected refusal during authorized execution still returns its concrete diagnostic to scoped review before semantic widening, per D-05. [CITED: .planning/ROADMAP.md:57-59; .planning/phases/39-scalar-longest-line/39-01-PLAN.md]

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|-------------|-----------|---------|----------|
| Go | Source/check/test harness | ✓ | `go1.24.0` on darwin/arm64 | — |
| Clang | Native app route | ✓ | Apple clang 21.0.1 | Interpreter route remains available without invoking Clang. |

Local version probes only were run. No Go tests, project suites, benchmarks, remote commands, or native applications were run for this research. [VERIFIED: local `go version`, `clang --version`, and `go env GOCACHE` probes, 2026-10-19]

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go `testing` in the Go 1.24 module |
| Config file | None; standard `go test` package discovery |
| Quick run command | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./cmd/schway ./internal/compiler/session -run '^TestPhase39LongestLine' -count=1 -v -timeout=120s` |
| Physical cleanup command | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/native -run '^TestPhase39LongestLinePhysicalCleanup$' -count=1 -v -timeout=600s` |
| Full suite command | `GOCACHE=/tmp/ai-lang-verification-gocache go test ./...` |

The cache override and focused timeout conventions match current Phase 37 verification. `TestPhase37PublicFileMatrix` gives each CLI child 30 seconds and uses a 600-second package-test timeout; use the same bounds if the new matrix runs both engines across all vectors. [VERIFIED: .planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-04-PLAN.md:59-70; .planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-VERIFICATION.md:167-170; .planning/STATE.md:123]

### Current Test API Seams

- `interp.RunByteViewForTest(program, functionName, bytes)` binds a copied byte slice to a named `ByteView` function. It is a unit seam only, not the public route. [VERIFIED: internal/compiler/interp/interp.go:1493-1510]
- `interp.RunWithFileBytes(...)` exercises a checked `PathToken -> U64` entry with a host-supplied reader and typed `FileError`; it does not open files itself. `session.RunInterpreterFileApplication(sourcePath, inputPath)` is an existing whole-file interpreter seam. [VERIFIED: internal/compiler/interp/interp.go:659-678; internal/compiler/session/session_phase37_file_application_test.go:18-49]
- Public engine checks use `schway run --engine=interpreter SOURCE -- PATH` and `schway run --engine=native SOURCE --manifest MANIFEST -- PATH`. [VERIFIED: README.md:99-105]
- Native physical cleanup is observed with the existing `phase31_observer_*` macro hooks in `native_phase37_filebytes_test.go`; keep the production adapter unchanged. [VERIFIED: internal/compiler/native/native_phase37_filebytes_test.go:18-48, 238-296]

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Planned Test / File | Coverage requirement |
|--------|----------|-----------|---------------------|----------------------|
| APP-15 | Independent longest-line answers on interpreter and native public routes | Integration + mutation | `TestPhase39LongestLinePublicFileRunTracer` and `TestPhase39LongestLinePublicFileMatrix` / `cmd/schway/main_phase39_longest_line_test.go` | Each engine is compared with literal answers before engine parity. Reached wrong-delimiter and omitted-final-suffix source mutants must execute and fail the same comparator. |
| APP-15 | `ByteView -> U64` source behavior | Unit | `TestPhase39LongestLineAnswersAndDefects` / `internal/compiler/session/session_phase39_longest_line_test.go` | Use `session.CheckFile` plus `interp.RunByteViewForTest`; count a named helper call if the source factors one. This is a fast debug seam, not public evidence. |
| APP-16 | Exact success/refusal tuples and empty stdout on acquisition failure | Integration | `TestPhase39FileRunOutcomes` / `cmd/schway/main_phase39_longest_line_test.go` | Include cap, cap+1, missing, unreadable/mode-000 or controlled read failure; pin exit/stdout/stderr and path secrecy. Preserve `AllocFailed` in the exact table via a native injected allocation fault. |
| APP-16 | Physical owner and descriptor cleanup | Native integration | `TestPhase39LongestLinePhysicalCleanup` / `internal/compiler/native/native_phase39_longest_line_test.go` | Observe actual one free/close on successful owner use and cap+1 cleanup; include a missing-free or short-read mutant that the physical receipt kills. |

Candidate hand-counted literal vectors for the public table: empty → `0\n`; one LF → `0\n`; CRLF → `1\n`; bytes `a 00 b c` → `4\n`; `x LF last` → `4\n`; two non-ASCII bytes `C3 A9` → `2\n`. CRLF detects CR-as-delimiter/LF-counted mistakes; the `x LF last` row detects a dropped suffix; the NUL and high-byte rows distinguish byte counting from string interpretation. These are proposed fixtures, not executed results. [ASSUMED: hand-counted from D-01]

**Zero-work guards:** The public matrix must assert a non-empty expected case list and run both public engines for every success/error row. Mutation controls must show the mutated application ran and produced a value different from the independent literal. Verification logs must contain explicit RUN and PASS for every named root; no-match, skipped, compile failure, timeout, or an inert mutant is not evidence. The physical assertion must read actual allocator/descriptor counters, not model events. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:30-37; .planning/phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-04-PLAN.md:64-70]

**Sampling rate:** Run the focused `TestPhase39LongestLine*` roots per plan change. Use the native 600-second command only for the physical observer/sanitizer-bound test. Do not replay the complete Phase 37 suites. No Phase 39 tests were run during this research. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:45-50; VERIFIED: this research session]

### Security Domain

Security enforcement is enabled at ASVS Level 1 with high findings blocking. [VERIFIED: .planning/config.json:49-51]

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | No | No authentication surface in this local file utility. |
| V3 Session Management | No | No session state. |
| V4 Access Control | No | No multi-user authorization surface. |
| V5 Input Validation | Yes | Preserve PathToken bounds and binding-specific byte cap; map acquisition outcomes to the declared FileError set. |
| V6 Cryptography | No | No cryptographic processing. |

| Threat | STRIDE | Control / evidence |
|--------|--------|-------------------|
| Oversized or special input causing excess work | Denial of service | Read at most cap+one, reject over-cap input, and keep a physical cap+1 cleanup control. [VERIFIED: examples/crc32/adapter.c:87-100; internal/compiler/native/native_phase37_filebytes_test.go:275-296] |
| Missing/unreadable path disclosed in diagnostics | Information disclosure | Emit only the existing fixed FileError name; stdout stays empty and stderr contains no supplied path. [VERIFIED: cmd/schway/main_phase37_file_run_test.go:197-210] |
| Owner leak or double release | Denial of service / Tampering | Preserve acquire/borrow/consume route and observe real frees/closes; kill a cleanup mutant. [VERIFIED: examples/crc32/crc32.schway:11-48; internal/compiler/native/native_phase37_filebytes_test.go:238-315] |

## Transition Check

The latest living roadmap ranks scalar `longest_line PATH` as the immediate runnable gain, followed by shared `ScanStats`/`wc`, then a named-tool config checker if a consumer requires it. The current language-maturity review confirms the immediate byte loop and bounded U64 route as source-inspected, while M008 remains unimplemented; historical M007 receipts do not establish Phase 39 execution. [CITED: .planning/PRODUCT-ROADMAP.md:396-411; .planning/LANGUAGE-MATURITY.md:1-32]

| Next capability | Blocker | Smallest complete slice | Guarantee/evidence triggered | Owner / priority change |
|-----------------|---------|-------------------------|-----------------------------|-------------------------|
| `longest_line PATH` | Phase 39 implementation not yet present | This two-plan scalar app and bounded lifecycle proof | Existing byte loop and file/U64 route; new independent byte answers and reached mutants | Phase 39 owner; reprioritize only if an existing byte operation or owner route refuses the source. [CITED: .planning/ROADMAP.md:39-59] |
| Shared scan plus full `wc PATH` | Phase 39 first; then flat products/type imports and file-backed Unit output | One `scan(ByteView) -> ScanStats` with two real consumers in Phases 40/41 | Product construction/projection/import and owner/output composition need separate peer guarantees and independent wrong-field/count controls | Phase 40/41 owners; reprioritize if the named utilities no longer need a shared result or current byte operators fail. [CITED: .planning/REQUIREMENTS.md:32-42; .planning/PRODUCT-ROADMAP.md:402-405] |
| Named-schema config checker | No named schema/consumer yet | Bounded parser/refusal slice for one declared schema | Byte/index/control-flow laws only as required by that consumer | Future schema owner; reprioritize on a concrete consumer or unsupported operation. [CITED: .planning/PRODUCT-ROADMAP.md:402-405; .planning/LANGUAGE-MATURITY.md:24-32] |

Seed disposition remains: retain z1g dormant at query/search, trz dormant at bounded capture/replay, and z1s dormant at formatter/checked-source. The accepted context records no measured navigation gap, unexplained named failure, or contested source form; no new experiment or requirement is warranted. [CITED: .planning/phases/39-scalar-longest-line/39-CONTEXT.md:63-72; .planning/LANGUAGE-MATURITY.md:25-32]

## Sources

### Primary (repository source)

- `examples/crc32/lib/crc32.schway` — byte-length/index loop, helper call, scalar state.
- `examples/crc32/crc32.schway` — local import, FileBytes declarations, FileError, PathToken-to-U64 entry.
- `examples/crc32/adapter.c` and `adapter.h` — binding cap, cap-plus-one acquisition, status and cleanup paths.
- `cmd/schway/main_phase37_file_run_test.go`, `session_phase37_file_application_test.go`, `native_phase37_filebytes_test.go` — current public/interpreter/native seams and physical observer pattern.
- `.planning/phases/39-scalar-longest-line/39-CONTEXT.md`, `.planning/REQUIREMENTS.md`, `.planning/ROADMAP.md` — locked scope, exact semantics, and success criteria.

### Secondary (living project documents)

- `.planning/PRODUCT-ROADMAP.md` and `.planning/LANGUAGE-MATURITY.md` — current capability order and source-inspected frontier.
- `.planning/research/M008/SUMMARY.md`, `LANGUAGE.md`, and `QUALITY.md` — accepted milestone synthesis, current language boundary, and evidence cost lanes.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — existing project stack and no new dependency.
- Architecture: HIGH — current source and test seams read directly; no new route is required.
- Pitfalls: HIGH — byte and file error behavior is locked and cross-referenced to current code/tests.
- Runtime result: not observed — this is source research; no tests, benchmarks, or applications were run.

**Research date:** 2026-10-19
**Valid until:** 2026-11-18 for this stable source boundary, or until the FileBytes route changes.
