# Phase 39: Scalar longest_line - Pattern Map

**Mapped:** 2026-10-19
**Files analyzed:** 8
**Analogs found:** 8 / 8 (all paths below verified with `git ls-files`)

## File Classification

| New file | Role | Data flow | Closest tracked analog | Match |
|---|---|---|---|---|
| `examples/longest_line/longest_line.schway` | route/application | file-I/O, request-response | `examples/crc32/crc32.schway` | exact |
| `examples/longest_line/lib/longest_line.schway` | utility | transform | `examples/crc32/lib/crc32.schway` | role-match |
| `examples/longest_line/adapter.c` | utility/adapter | file-I/O | `examples/crc32/adapter.c` | exact |
| `examples/longest_line/adapter.h` | config/FFI declarations | file-I/O | `examples/crc32/adapter.h` | exact |
| `examples/longest_line/file_bytes.bindings.json` | config | file-I/O | `examples/crc32/file_bytes.bindings.json` | exact |
| `cmd/schway/main_phase39_longest_line_test.go` | test | request-response | `cmd/schway/main_phase37_file_run_test.go` | role-match |
| `internal/compiler/session/session_phase39_longest_line_test.go` | test | transform | `internal/compiler/session/session_phase37_crc32_test.go` | role-match |
| `internal/compiler/native/native_phase39_longest_line_test.go` | test | file-I/O/resource lifecycle | `internal/compiler/native/native_phase37_filebytes_test.go` | role-match |

## Pattern Assignments

### `examples/longest_line/longest_line.schway`

**Analog:** `examples/crc32/crc32.schway` (tracked). Imports the unary helper, declares the existing acquire/borrow/consume FFI contract and `FileError`, then routes `PathToken -> U64` through it (lines 3-5, 11-41, 43-48):

```schway
fn main(path: PathToken) -> U64 {
  let owner = try schway_file_bytes_acquire(path)
  let view = schway_file_bytes_view(owner)
  let checksum = crc32(view)
  checksum
}
```

Keep this owner route and replace only the helper name. `FileError` alternatives are `FileTooLarge`, `FileUnavailable`, `AllocFailed` (lines 38-41); the existing checked consume route owns release.

### `examples/longest_line/lib/longest_line.schway`

**Analog:** `examples/crc32/lib/crc32.schway` (tracked), exported unary `ByteView -> U64` and scalar byte loop (lines 3-19):

```schway
var i = 0
var n = byte_len(bytes)
while i < n {
  crc = crc_byte(crc ^ byte_at(bytes, i))
  i = i + 1
}
```

Reuse `byte_len`, `byte_at`, mutable U64 state, `<`, `==`, `+`, and `if/else` (CRC lines 7-18, 21-34). Longest-line must compare/reset at LF and compare the final suffix after the loop; the CRC arithmetic itself is not applicable.

### Adapter files and manifest

**Analogs:** all three tracked files in `examples/crc32/` are byte-identical FileBytes copies of the checksum sample's binding files, as guarded by `TestPhase37CRC32Consumers` (`session_phase37_crc32_test.go:113-129`). Reuse the unchanged adapter/header/manifest bytes; do not add a reader, counter, or wrapper.

- `adapter.c`: `SCHWAY_FILE_BYTES_LIMIT` is 65536 (line 36); `schway_file_bytes_acquire` reads through limit+1 and refuses oversize before reallocating (lines 68-100), with cleanup helpers at 56-65 and release at 123-125.
- `adapter.h`: `schway_file_bytes_acquire_fn`, `schway_file_bytes_view_fn`, and `schway_file_bytes_release_fn` plus ABI declarations (lines 43-49) are the C contract used by the Schway FFI declarations.
- `file_bytes.bindings.json`: maps `adapter.c`, `adapter.h`, and those three symbols (lines 1-10). Keep paths and symbol names aligned with the copied files.

### `cmd/schway/main_phase39_longest_line_test.go`

**Analog:** `cmd/schway/main_phase37_file_run_test.go` (tracked). Exact first-plan public harness: **`TestPhase39LongestLinePublicFileRunTracer`**, modeled on `TestPhase37PublicFileRunTracer` (lines 34-71): `phase37RunArgs` exercises `schway run --engine=interpreter SOURCE -- PATH` and native with `--manifest`; the interpreter subtest hides Clang and native checks one-shot private build cleanup. Use independent literal expected output for each engine. The same file's `TestPhase37FileRunOutcomes` pins `(exit, stdout, stderr)` tuples and typed errors (lines 157-210); adapt it for cap, cap+1, missing/unreadable and path secrecy.

### `internal/compiler/session/session_phase39_longest_line_test.go`

**Analog:** `internal/compiler/session/session_phase37_crc32_test.go` (tracked), `TestPhase37CRC32ByteHelperCalls` (lines 74-110). It checks the closure with `session.CheckFile`, then calls `interp.RunByteViewForTest(checked.Program, "crc32", input)` and inspects the returned outcome. The seam copies bytes into a named `ByteView` function; its API explicitly says it is not a public input route (`internal/compiler/interp/interp.go:1493-1510`). Use for fast helper answer/defect checks only; it cannot prove file acquisition or CLI behavior.

### `internal/compiler/native/native_phase39_longest_line_test.go`

**Analog:** `internal/compiler/native/native_phase37_filebytes_test.go` (tracked). Exact new harness: **`TestPhase39LongestLinePhysicalCleanup`**, following `TestPhase37CRC32PhysicalCleanup` and `TestPhase37CRC32BoundControls` (lines 19-33, 238-323). Its `phase31_observer_*` macro hooks observe actual allocator/free/read/close calls; cap+1 checks assert 65,537 physical bytes and one free/close, and reached missing-free/short-read mutants demonstrate the receipt can distinguish those failures. Keep observer/adapter changes in test copies.

## Shared Patterns

- **Count authority:** Schway library owns the scan; app only acquires, borrows, calls, and returns U64.
- **Independent answers:** Public interpreter and native cases compare to hand-authored decimal literals before comparing engines. Wrong-delimiter and omitted-final-suffix source mutants must execute and differ from the same literal.
- **Error and resource evidence:** Public tests pin exact exit/stdout/stderr and path-free diagnostics. Native physical receipts establish real free/close behavior; interpreter events alone cannot establish physical cleanup.

## Evidence Limits

Source inspection only; no Phase 39 tests or applications were run. Phase37 CRC algorithm mutants do not establish longest-line semantics: Phase39 must reach its own LF and final-suffix mutants through the public harness. `TestPhase37CRC32PhysicalCleanup` proves the observer seam and adapter controls, not the new app's cleanup; Phase39 needs its own successful-owner and cap+1 receipts. The `ByteView` helper seam remains unit-only.

## Metadata

**Analog search scope:** `examples/crc32`, `cmd/schway`, `internal/compiler/session`, `internal/compiler/native`, `internal/compiler/interp`
**Files scanned:** targeted analog files only
**Pattern extraction date:** 2026-10-19
