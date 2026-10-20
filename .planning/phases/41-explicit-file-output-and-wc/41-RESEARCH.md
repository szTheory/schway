<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

41-CONTEXT.md D-01 through D-12 are authoritative and remain unchanged. The planner must preserve the byte profile; one shared ordinary-source scan; a finite PathToken-to-Unit route; generated owner release before writes; independently validated pre-release helper effects; exact stdout/stderr/status/cleanup table including cap, write, flush and SIGPIPE outcomes; separate process and capture facts; literal answers and reached negative controls; installed surface, diagnostics and clean-checkout guide; four provisional Phase41 obligations with no control reduction or dependency addition.

### the agent's Discretion

Choose file/module layout, test seams, deterministic fixture inventories, mechanical matcher structure and short diagnostic wording during research and planning. Resolve routine implementation details without another interview. If an existing independent peer cannot express this contract, surface the specific conflict before semantic widening; do not silently broaden authority, alter legacy receipts or substitute an enabling-only phase.

### Deferred Ideas (OUT OF SCOPE)

Direct literal constructor polish; general expression-valued constructors; arity-N; product parameters/carries; nested/resource products; output while an owner is live; entry control flow/general effect system/unwinder; streaming; strings/writable buffers/raw byte output; broader file authority; Unicode or locale wc compatibility; package registry/standard namespace; separate compilation/B1/DX-06/D-13-02b; generic observability/query/source databases; JSON/schema parsing without a named consumer. Phase42 owns final hosted evidence; a concrete remote checkpoint remains separately authorized.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| APP-18 | A developer can run a bounded file-backed main(PathToken) -> Unit that obtains the shared scan result, discharges the file owner and emits output through explicit writes. Both public engines produce only those writes, with no implicit Unit text or return-value newline, under the existing application-output bound. This is a distinct admission capability from Phase 40's U64 entry. | Separate finite route and peers; interpreter Unit serialization split; native write/flush handling. |
| APP-19 | wc PATH imports the same scan implementation used by longest_line and prints the exact three-field contract above on both engines. Independently expected LF, word and raw-byte counts cover all six ASCII whitespace bytes, adjacent delimiters, final words, CRLF, NUL, non-ASCII, empty and maximum-size input; reached wrong-whitespace/last-word/field-order controls must fail. | Sibling module layout, literal matrix, shared-source identity join and public tracer. |
| APP-20 | Before admitting the widened Unit route, its owner resolves the current source contracts into an exact success/file-error/write-error/output-limit table covering stdout, stderr, exit class and cleanup. Acquisition failures preserve the existing FileError outcomes and empty stdout; writes cause no duplicate execution, and acquired owners are discharged exactly once on all admitted success and failure paths. Stream-failure cases pin the resolved partial-output policy and interpreter/native outcome mapping without assuming transactional stdout. | Locked D-06 table; Go, C stdio, signal, sink and physical cleanup boundaries. |
| DX-26 | Unit file-entry admission and refused adjacent entry/owner/output shapes are accurately described by locatable diagnostics and the installed surface manifest, with independent drift controls. Existing U64 file programs keep their declared route and stdout behavior. | Extend current installed surface and locatable diagnostic controls. |
| DX-27 | A clean-checkout guide runs both utilities with pinned output and error examples on both public engines, explains the exact byte semantics, 65,536-byte binding cap, shared scan API, explicit-output boundary and supported/refused product forms, and is executed by a deterministic test. Generated artifacts stay in ignored output paths. | Extend Phase37 guide pattern and independent expectations. |
</phase_requirements>

# Phase 41: Explicit File Output and wc — Research

**Researched:** 2026-10-20  
**Domain:** Bounded file-backed source programs, ownership, explicit output and byte counting  
**Confidence:** HIGH for repository architecture and locked contract; MEDIUM for OS stream behavior, checked against primary Go/POSIX docs.

## Summary

The smallest safe layout is a sibling entry at examples/longest_line/wc.schway. The loader roots imports at the entry file directory, so this lets wc resolve the existing lib.scan source without duplicating it or widening module resolution. The current scanner already computes all four metrics in one ordinary-source loop and constructs ScanStats after the loop. Extend the source identity and current fixture/census joins to prove both entries consume that one file. [VERIFIED: internal/compiler/modload/load.go:161-167; internal/compiler/modload/resolve.go:78-105; examples/longest_line/lib/scan.schway:8-77]

Add a distinct closed Unit owner route: acquire, view, one imported ByteView-to-flat-product call, required U64 projections, generated release, explicit literal/U64/LF writes, then Unit. Current checker admission is U64-only with one projection. The interpreter file route appends return value plus LF; generated C currently conflates output-cap overflow with fwrite failure and ignores final stdout flush failure. These source-inspected gaps must be handled under the locked D-06 table before admission. [VERIFIED: internal/compiler/check/check.go:5681-5798; internal/compiler/interp/interp.go:778-785; internal/compiler/cgen/cgen.go:950-955; internal/compiler/cgen/cgen_program.go:1188-1215]

**Primary recommendation:** Use the sibling source layout, a separate Unit matcher mirrored independently in checker/core/origin/path/interpreter/native emitter, and the existing output and cleanup test patterns. Keep the effect audit bounded to the reachable pre-release helper closure. No dependency or general effect system is needed.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|---|---|---|---|
| Counting and product construction | Ordinary Schway source | Both utility entries | The existing lib.scan owns the one-pass algorithm. [VERIFIED: examples/longest_line/lib/scan.schway:8-77] |
| File authority and owner lifetime | Existing C adapter | Compiler/runtime peers | Adapter owns bounded acquisition; checker-generated release owns discharge. [VERIFIED: examples/longest_line/adapter.c:36-40,78-104] |
| Admission and effect closure | Compiler checker | Core, origin, path, interpreter, C emitter | Each consumer must derive and check route facts independently. [VERIFIED: internal/compiler/check/check.go:5678-5798; 41-CONTEXT.md D-04-D-05] |
| Output and process outcome | Interpreter/native runtime | CLI mapper | Interpreter buffering and C stdio have different failure boundaries; preserve signal, exit and capture facts separately. [VERIFIED: internal/compiler/interp/interp.go:765-799; internal/compiler/native/native_app.go:49-67; cmd/schway/main.go:486-505] |
| Shared-source and user discovery | Session inventory, surface, diagnostics and guide | CLI | Prove source identity and describe only actual admission. [VERIFIED: internal/compiler/session/session_phase40_product_test.go:951-1048] |

## Standard Stack

| Component | Version | Purpose |
|---|---|---|
| Go standard library | go.mod declares 1.24; local go version was go1.24.0 darwin/arm64 | Stage 0, interpreter and CLI orchestration. [VERIFIED: go.mod:1-3; local version probe] |
| C17 / installed Clang | C17 flags; local Apple clang 21.0.0 | Generated native app and existing C adapter. [VERIFIED: internal/compiler/native/native_app.go:117-123; local version probe] |
| Go io.Writer, os/exec, os/signal | Go 1.24 standard library | Go-side short-write and process/signal outcomes; not a proxy for emitted C stdio. [CITED: https://pkg.go.dev/io@go1.24.0#Writer; https://pkg.go.dev/os/signal#hdr-SIGPIPE] |
| C fwrite / fflush | POSIX stdio | Distinguish short/failed write and final flush. [CITED: https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/fwrite.html; https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/fflush.html] |

No external packages are required; package legitimacy audit is not applicable.

## Architecture Patterns

### Recommended source structure

    examples/longest_line/
    ├── longest_line.schway
    ├── wc.schway                 # recommended sibling entry
    ├── file_bytes.bindings.json
    ├── adapter.c
    ├── adapter.h
    └── lib/scan.schway           # one shared implementation

The loader creates its resolver from filepath.Dir(entryPath); resolver names are relative to that root. A separate examples/wc root would need an explicit safe resolver design; do not copy scan.schway. [VERIFIED: internal/compiler/modload/load.go:161-167; internal/compiler/modload/resolve.go:78-105]

The existing source declaration is:

    record ScanStats {
      lines: U64
      words: U64
      bytes: U64
      longest_line_bytes: U64
    }
    fn scan(bytes: ByteView) -> ScanStats {

These declaration/signature lines are verbatim; the scan body has one scalar loop and constructs the full product afterward. [VERIFIED: examples/longest_line/lib/scan.schway:8-15,23-77]

Reuse the current write_text literal, write_u64 U64 operand and write_newline no-operand operations. The parser checks these separately; Unit file output must be a distinct route and must not gain automatic return serialization. [VERIFIED: internal/compiler/check/scalar.go:684-720; internal/compiler/interp/interp.go:778-785]

### Don’t hand-roll

- Do not implement wc in host code, copy the scan loop or rescan once per field.
- Do not add source release, retry, rollback, stream-error language types, a general effect system or new file authority.
- Do not use one checker admission boolean as proof in peer consumers.
- Do not use a Go failing writer as proof of C fwrite/fflush behavior.

## Common Pitfalls

1. **Resolver-root mismatch:** sibling placement is the simple shared-source solution; track and test the exact source join.
2. **Peer drift:** existing route matchers are closed around PathToken-to-U64 and one projection. Extend each independently; retain controls for forged facts, early/double/missing release, post-release view, hidden helper effects and work bounds. [VERIFIED: internal/compiler/check/check.go:5681-5798; internal/compiler/corevalidate/corevalidate.go:1923-2011; internal/compiler/originvalidate/originvalidate.go:2228-2315; internal/compiler/pathoracle/pathoracle.go:2233-2534]
3. **Unobserved C flush failure:** current helper merges cap and fwrite failure; current generated app does not check final stdout flush. Distinguish D-06 outcomes and test generated C directly. [VERIFIED: internal/compiler/cgen/cgen.go:950-955; internal/compiler/cgen/cgen_program.go:1188-1215]
4. **SIGPIPE conflation:** default disposition can signal the child; ignored/handled disposition can produce EPIPE. Preserve raw child signal versus wrapper/capture outcome and do not assert one universal 141 result or portable real-pipe prefix. [CITED: https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/write.html; https://pkg.go.dev/os/signal#hdr-SIGPIPE; LOCKED: 41-CONTEXT.md D-06-D-07]
5. **Engine agreement as oracle:** add independent literal expectations and reached whitespace/final-word/field-order mutants on both engines. A 65,536-byte file yields at most 18 output bytes, so cap behavior needs the locked reduced-cap or bounded-witness strategy. [LOCKED: 41-CONTEXT.md D-08]

## Validation Architecture

Nyquist and security enforcement are enabled; the config contains the exact declarations "nyquist_validation": true and "security_enforcement": true. [VERIFIED: .planning/config.json:26,49]

Focused commands below are future planning targets and were not run:

| Requirement | Proposed subject and selector | Independent controls |
|---|---|---|
| APP-18 | go test ./internal/compiler/check -run '^(TestPhase41UnitFileOwnerRoute|TestPhase40ProductFileOwnerRoute)$' -count=1 | Unit/type/projection/release forgery; route neighbors refused; release before writes; no implicit Unit/LF |
| APP-18 / APP-20 | go test ./internal/compiler/corevalidate -run '^TestPhase41UnitFileOwnerLifecycle$' -count=1; go test ./internal/compiler/originvalidate -run '^TestPhase41UnitFileOwnerOriginControls$' -count=1; go test ./internal/compiler/pathoracle -run '^TestPhase41UnitFileOwnerPaths$' -count=1 | Independent raw-core/origin/path derivation, hidden transitive effects and budget exhaustion |
| APP-18 / APP-19 / APP-20 | go test ./internal/compiler/interp -run '^(TestPhase41UnitFileApplicationTracer|TestPhase41UnitFileApplicationOutputCap)$' -count=1 | Literal outputs; reduced cap crossing; actual cleanup and pre-release defect limit |
| APP-18 / APP-20 | go test ./internal/compiler/cgen -run '^(TestPhase41UnitFileOutputLowering|TestPhase41GeneratedCWriteAndFlushFailures)$' -count=1; go test ./internal/compiler/native -run '^(TestPhase41UnitFilePhysicalCleanup|TestPhase41UnitFileBrokenPipeOutcomes)$' -count=1 | Generated-C fwrite and fflush faults; cleanup; real subprocess pipe cases with separate default and ignored SIGPIPE subjects |
| APP-19 | go test ./internal/compiler/session -run '^(TestPhase41WCPublicTracer|TestPhase41WCIndependentByteAnswers|TestPhase41WCSharedScanIdentity)$' -count=1 | Independent answers for whitespace bytes 9–13 and 32, adjacency, final word, CRLF, NUL, non-ASCII, empty, cap; reached wrong-whitespace/final-word/swapped-field mutants |
| DX-26 | go test ./internal/compiler/surfacemanifest -run '^TestPhase41UnitOwnerRouteSurface$' -count=1; go test ./cmd/schway -run '^TestPhase41UnitFileDiagnosticGuidance$' -count=1 | Manifest drift, locatable offending form and actionable refusal |
| DX-27 | go test ./cmd/schway -run '^TestPhase41WCCleanCheckoutGuide$' -count=1 | Tracked guide, both utilities/engines, exact output/error examples, ignored outputs |
| APP-20 regression | go test ./internal/compiler/cgen -run '^TestPhase31FileErrorStderrTable$' -count=1; go test ./cmd/schway -run '^(TestPhase39LongestLinePublicFileMatrix|TestPhase39FileRunOutcomes)$' -count=1 | Preserve path-free FileError table, existing U64 decimal-plus-LF route and outcomes |

Extend TestPhase40SharedScanSourceIdentity and the Phase40 fixture-ledger pattern with an exact Phase41 inventory and independent expected hashes. Update current source/census joins; leave Phase39/40 historical ledgers unchanged. TestPhase37CRC32SingleCopyAndIdentity is the existing shared-library mutation pattern. Required native subjects must fail if not reached. No broad local suite or capture-pressure run; full/race and final dual-host receipts remain Phase42. [VERIFIED: internal/compiler/session/session_phase40_product_test.go:951-1048; internal/compiler/session/session_phase37_reuse_test.go; LOCKED: 41-CONTEXT.md D-09-D-12]

### Environment Availability

| Dependency | Available | Version | Fallback |
|---|---|---|---|
| Go | Yes | go1.24.0 darwin/arm64 | None |
| Clang | Yes | Apple clang 21.0.0 | Hosted Linux coverage belongs to Phase42 |
| External package | Not required | — | None |

Only version/config/source inspection was performed. No Go tests, native builds, app executions, remote actions or Phase41 runtime receipts were performed.

## Security Domain

ASVS categories are used only as a checklist, not as a compliance claim. [CITED: https://owasp.org/www-project-application-security-verification-standard/]

| Category | Applies | Control |
|---|---|---|
| V2 Authentication | No | No authentication surface in this local utility. |
| V3 Session Management | No | No session surface. |
| V4 Access Control | Narrowly | Keep existing bounded file adapter as the sole file authority. |
| V5 Input Validation | Yes | Preserve PathToken, byte profile, cap and path-free FileError output. |
| V6 Cryptography | No | No cryptographic operation is added. |

Threat controls: prevent broader path authority and path disclosure; derive owner/view/release facts independently; audit helper effects; distinguish transport failure from cap failure; verify physical cleanup on admitted output failures. [LOCKED: 41-CONTEXT.md D-04-D-09]

## Transition Priorities and Seed Dispositions

The three useful next capabilities are: (1) wc PATH sharing the scan, blocked by Unit admission and writer/flush divergence; Phase41 owns the runnable tracer and controls; reprioritize if a peer cannot enforce the route or D-06 is contradicted. (2) Both utilities with final same-source macOS/Linux receipts, blocked on Phase41 completion and evidence freeze; Phase42 owns them; reprioritize on host disagreement, drift or missing subjects. (3) A named bounded key=value checker, blocked by absence of a named consumer/schema; defer until a real tool defines a smaller useful slice.

Keep seeds z1g, trz and z1s dormant: ordinary search suffices absent a measured navigation gap; current observers explain the writer mismatch absent an unexplained named failure; and no actual reviewer/consumer contests the source form. These are scoped dispositions, not active requirements. [VERIFIED: 41-CONTEXT.md transition notes; .planning/seeds/SEED-261008-z1g-bounded-symbol-and-caller-query.md; .planning/seeds/SEED-261008-trz-consumer-triggered-failure-observability.md; .planning/seeds/SEED-261008-z1s-compare-contract-and-source-forms.md; .planning/sources/DASHBIT-AI-ERA.md]

## Sources

- Repository source witnesses listed above, read during this research.
- Go io.Writer and SIGPIPE docs: https://pkg.go.dev/io@go1.24.0#Writer and https://pkg.go.dev/os/signal#hdr-SIGPIPE
- Open Group POSIX write, fwrite and fflush: https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/write.html, https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/fwrite.html, https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/fflush.html
- OWASP ASVS: https://owasp.org/www-project-application-security-verification-standard/

**Evidence distinction:** repository facts above are source inspection; local Go/Clang checks were version probes; Phase39/40 test receipts remain historical. No tests or runtime behavior were executed for this research.
