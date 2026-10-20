# Phase 40: Shared ScanStats and product types — Pattern Map

**Mapped:** 2026-10-19
**Files analyzed:** 34 proposed changed/created files
**Tracked analogs found:** 34 / 34 by role or data-flow; three new product behaviors have no exact semantic analog (listed below).

The required context, research, and `AGENTS.md` were read. No project skills were present in `.codex/skills/` or `.agents/skills/`. Every existing analog named below was checked with `git ls-files`; none is an ignored runtime mirror. This is a source inspection map; no tests or native runs were performed.

## File Classification

New test filenames below are recommendations; the required roots and controls are the stable part. Keep the work in the four consumer-bearing plans from `40-RESEARCH.md`.

| Proposed new/modified file | Role | Data flow | Closest tracked analog | Match quality |
|---|---|---|---|---|
| `internal/compiler/ast/ast.go` | model | transform | `DataDecl`, `Binding`, `RHS` | role-match |
| `internal/compiler/syntax/token.go` | utility | transform | `TokenData`, `TokenType` | role-match |
| `internal/compiler/syntax/lexer.go` | utility | transform | `keywords` map | role-match |
| `internal/compiler/syntax/parser.go` | utility | transform | `dataDecl`, `importDecl`, `linearBody` | role-match |
| `internal/compiler/syntax/format.go` | utility | transform | token-driven `Format`, comment handling | role-match |
| `internal/compiler/modload/merge.go` | service | transform | sorted imported-function merge | role-match |
| `internal/compiler/check/check.go` | service | request-response | `resolveImports`, `checkFileBytesEntry` | role-match |
| `internal/compiler/core/core.go` | model | transform | `DataType`, `TypeFact`, operation registry | role-match |
| `internal/compiler/surface/refusals.go` | config | transform | `Refusal` catalog | role-match |
| `internal/compiler/surfacemanifest/manifest.go` | service | transform | `Current`, `canonical`, `JSON` | role-match |
| `internal/compiler/syntax/parser_phase40_product_test.go` (new) | test | transform | `parser_phase34_recovery_test.go`, `parser_phase34_refusal_test.go` | role-match |
| `internal/compiler/check/check_phase40_product_test.go` (new) | test | request-response | `check_phase34_refusal_test.go`, `check_phase30_test.go` | role-match |
| `internal/compiler/modload/modload_phase40_product_test.go` (new) | test | transform | `caps_test.go`, `modload_phase30_gate_test.go` | role-match |
| `internal/compiler/core/core_test.go` (extend) | test | transform | `TestAllOperationKindsRegistered`, `TestAllOperationKindsHandledAtEverySite` | exact test harness |
| `internal/compiler/surfacemanifest/manifest_test.go` (extend) | test | request-response | `TestPhase34SurfaceDocument`, `TestPhase35SurfaceDocument` | exact test harness |
| `internal/compiler/corevalidate/corevalidate.go` | utility | transform | `Validate`, `validator.run`, operation replay | role-match |
| `internal/compiler/originvalidate/originvalidate.go` | utility | transform | `fileBytesOwnerOriginProblem`, local origin replay | role-match |
| `internal/compiler/pathoracle/pathoracle.go` | utility | transform | `ValidateFileBytesOwnerPaths` | role-match |
| `internal/compiler/interp/interp.go` | service | file I/O | `RunFileApplication`, linear operation dispatch | role-match |
| `internal/compiler/cgen/cgen_program.go` | service | transform | `checkFileBytesOwnerProgram`, `emitProgramBranchOperation` | role-match |
| `internal/compiler/cgen/cgen.go` | utility | transform | `emitBranchOperations` | role-match |
| `internal/compiler/corevalidate/corevalidate_phase40_product_test.go` (new) | test | transform | direct raw-core mutation tests in `corevalidate_test.go` | role-match |
| `internal/compiler/originvalidate/originvalidate_phase40_product_test.go` (new) | test | transform | `originvalidate_phase18_test.go` | role-match |
| `internal/compiler/pathoracle/pathoracle_phase40_product_test.go` (new) | test | transform | `pathoracle_phase29_release_test.go` | role-match |
| `internal/compiler/interp/interp_phase40_product_test.go` (new) | test | file I/O | `filebytes_reader_test.go`, Phase 39 cleanup tests | role-match |
| `internal/compiler/cgen/cgen_phase40_product_test.go` (new) | test | transform | `cgen_program_test.go`, Phase 29 lanes | role-match |
| `internal/compiler/native/native_phase40_product_test.go` (new) | test | file I/O | `native_phase39_longest_line_test.go` | exact route harness |
| `examples/longest_line/lib/longest_line.schway` | utility | transform | current scalar `longest_line(ByteView) -> U64` | role-match |
| `examples/longest_line/longest_line.schway` | route | file I/O | current owner/view/call/release entry | exact route shape, changed result path |
| `internal/compiler/session/session_phase40_product_test.go` (new) | test | request-response | `session_phase39_longest_line_test.go`, `session_phase31_modules_test.go` | role-match |
| `cmd/schway/main_phase40_longest_line_test.go` (new) | test | file I/O | `main_phase39_longest_line_test.go` | exact public harness |
| `internal/compiler/session/session_phase34_prechange_test.go` (extend) | test | transform | Phase 39 ledger successor controls | exact inventory consumer |
| `internal/compiler/session/session_phase39_fixture_ledger_test.go` (extend) | test | transform | `TestPhase39FixtureLedgerAdmissions/Controls` | exact inventory consumer |
| `testdata/phase40/new-fixture-ledger.json` (new) | config | transform | `testdata/phase39/new-fixture-ledger.json` | exact ledger shape |

## Pattern Assignments

### Frontend records, construction, projection, and diagnostics

**Analogs:** `internal/compiler/ast/ast.go`, `internal/compiler/syntax/{token.go,lexer.go,parser.go,format.go}`, `internal/compiler/check/check.go`.

The AST keeps source spans on declarations and binding facts. The nearest declaration shape is:

```go
// internal/compiler/ast/ast.go:88-92
type DataDecl struct {
    Name         string
    Alternatives []Alternative
    Span         diagnostic.Span
}
```

`Program` carries declarations in ordered slices (`ast.go:5-21`); `LinearBody.Bindings` and `RHS` are the closest anchors for let-bound construction/projection (`ast.go:189-258`). Add record and field nodes as distinct source facts. The existing `DataDecl` represents a sum, and `core.RecordLayout` represents foreign C layout; neither should become the source product type.

Add `record` through the token-kind and keyword path (`syntax/token.go:13-16`, `syntax/lexer.go:10-16`), then parse alongside the existing top-level declarations. Import parsing is a useful whitespace-separated block pattern and keeps item spans:

```go
// internal/compiler/syntax/parser.go:483-508
func (p *parser) importDecl() ast.ImportDecl {
    start := p.expect(TokenImport, "syntax.expected_import")
    module, moduleSpan := p.modulePathSpan()
    p.expect(TokenLBrace, "syntax.expected_lbrace")
    // each `type` / `fn` item is retained with its source span
}
```

`dataDecl` at `parser.go:539-553` is the closest top-level recovery seam. Extend top-level recovery boundaries and `programLimit` accounting as product nodes/field cells are introduced; keep parse diagnostics as the gate before checking. `parser_phase34_recovery_test.go` pins recovery ownership; `parser_phase34_refusal_test.go` and `syntax_phase30_test.go` cover unsupported forms and whitespace-separated import items.

Formatting is token/CST-based, so comments and written field order are preserved without rebuilding an AST rendering:

```go
// internal/compiler/syntax/format.go:17-19,31-33,141-153
// Format projects tokens; TokenComment is retained and forces a newline.
func Format(tree Tree) []byte { /* token walk */ }
```

Add `TokenRecord` and field-label/constructor/projection token spacing in the existing `formatter.token` switch. Do not sort named fields. Add the Phase 40 syntax root for declaration order, arbitrary field order, comment attachment, no-comma formatting, and exact per-record/product-cell N and N+1 refusal.

Checker identity and source diagnostics follow existing local helpers: `check.Program` starts from `core.Schema` (`check.go:95`); `semanticID(module, kind, name)` embeds defining module identity (`check.go:6867`). Use actual field/import/projection spans and `diagnostic.Error(...).InUnit(...)` so imported errors retain unit attribution. `check_phase34_refusal_test.go:185-223` is the close test for stable code, hint prose, no machine repair, and exact span. For missing fields, keep declaration-order names and derive the constructor anchor from the actual AST span/recovery contract.

### Nominal local-module identity and source/type digests

**Analogs:** `internal/compiler/modload/merge.go`, `internal/compiler/check/check.go`, `internal/compiler/core/core.go`, `internal/compiler/session/session_moduledigests.go`.

`modload.merge` copies the entry and sorts imported modules by name before appending their declarations and `ast.Unit` metadata (`merge.go:40-53,92-112`). Its merged function/declaration counters and source-spanned `module.limit` refusal are the limit pattern (`merge.go:55-89`). Extend that canonical order and declaration accounting to product declarations and fields; retain each declaration's defining unit.

`check.resolveImports` provides the visibility/collision structure: it builds `unitByName`, tracks local declaration origins, resolves each typed item, reports errors at `item.Span` and sorts resulting import facts (`check.go:2303-2329,2353-2397`). Today it explicitly refuses `type` imports at `2357-2360` and recognizes function exports at `2381`; replace those refusal branches with explicit exported type declaration resolution. Type identity must be derived from defining module plus declaration (the existing `semanticID` helper is a naming pattern, not permission to compare bare names or shapes).

Core imports are presently function-only:

```go
// internal/compiler/core/core.go:28-35
type ModuleImport struct {
    From   string `json:"from"`
    Module string `json:"module"`
    Name   string `json:"name"`
}
```

Use explicit kind-bearing or separate type import facts. `session.moduleDigests` already hashes loader-read bytes with SHA-256 and sorts by module (`session_moduledigests.go:28-43`); the session import path uses that table (`:16-25`). It is a reusable source invalidation pattern. Extend it only if the new type facts reveal a missing digest dependency; add field-shape/source-change controls through the existing session module tests (`session_phase31_modules_test.go`, `TestPhase31ModuleDigests`) and Phase 40 identity controls.

`modload/caps_test.go:69-140` has exact-N/N+1 module bound controls. Add Phase 40 specific merged product limits rather than treating those existing module caps as product caps. Exact limits must be tested at source, merged modules, raw core before clone, and origin/work preflight. The research suggestions of 64 fields and 65,536 aggregate cells remain provisional; the planner must choose limits and counted units.

### Core product facts and six independent consumers

**Analogs:** `internal/compiler/core/core.go`, `check/check.go`, `corevalidate/corevalidate.go`, `originvalidate/originvalidate.go`, `pathoracle/pathoracle.go`, `interp/interp.go`, `cgen/cgen_program.go`, and `cgen/cgen.go`.

Keep product declaration facts separate from sum `DataType` and foreign ABI `RecordLayout`. Core already has ordered type references and ability facts (`core.go:633-657`), operation-scoped facts (`:899-926`), and a deliberate operation registry:

```go
// internal/compiler/core/core.go:882-890
func AllOperationKinds() []OperationKind {
    return []OperationKind{ /* every operation in declaration order */ }
}
```

Add distinct construct/project operations or equally explicit facts and register every new kind. `core/core_test.go:799-812,1069-1073` proves both registry completeness and dispatch-site exercise; update its operation count and fixture coverage with the new operations.

Checker core construction is the producer; import resolution is `resolveImports`. For source values, preserve already-bound U64 reads and snapshot their values into the immutable product. Derive copy/drop/share/send/escape facts from U64 children using `ability.Derive`; do not encode product construction as a move or borrow. `checkFileBytesEntry` is the narrow owner route analog:

```go
// internal/compiler/check/check.go:4840-4853
func checkFileBytesEntry(...) (core.Function, []diagnostic.Diagnostic, int) {
    // exact entry shape, acquisition/view/call bindings, then release
}
```

`checkFileBytesOwnerPostAssembly` independently finds the owner of each borrowed view and its last read (`check.go:4959-5000`). Extend both the entry matcher and post-assembly lifetime proof to accept only acquire → view → scan call → checked product projection → release → U64 return. The final view read must remain before release; pure record returns do not grant the owner route.

Each peer must derive the route from its own input and reject forged operation/type/field facts:

| Independent consumer | Existing route symbol and pattern to extend | Useful negative-control analog |
|---|---|---|
| Checker | `checkFileBytesEntry`, `checkFileBytesOwnerPostAssembly` (`check.go:4840-4959`) | `check/check_phase29_release_test.go`, Phase 37/39 route tests |
| Raw-core validator | `corevalidate.Validate` preflights raw input before `cloneProgram` (`corevalidate.go:232-256`); `validator.run` gates schema (`:340-440`); `fileBytesOwnerLifecycleValid` is the closed route matcher (`:1627-1665`) | direct in-memory mutation cases in `corevalidate_test.go` and `corevalidate_mutation_matrix_test.go` |
| Origin validator | `fileBytesOwnerOriginProblem` replays owner steps locally (`originvalidate.go:2076-2173`) | `originvalidate_phase18_test.go` directly tests payload-origin derivation/refusal |
| Path oracle | `ValidateFileBytesOwnerPaths` calls its own release-before-last-view-read proof and route matcher (`pathoracle.go:1640-1672`) | `pathoracle_phase29_release_test.go` |
| Interpreter | `RunFileApplication` validates then executes through the ordinary interpreter (`interp.go:721-749`); operation execution is the switch at `:2403-2620` | `filebytes_reader_test.go`, `native_phase39_longest_line_test.go` cleanup cases |
| C emitter | `checkFileBytesOwnerProgram` admits the shell and `validateFileBytesOwnerFunction` checks the closed function (`cgen_program.go:3251-3279`); operation lowering emits named C values (`cgen.go:930-1075`, `cgen_program.go:2230-2335`) | `cgen_program_test.go` payload lowering and native `phase29Lanes` O0/O3/O3-LTO |

The existing `OpConstructPayload`/`OpDestructurePayload` cases are only dispatch/typed-fact analogs. They consume and extract affine sum payloads; their ownership behavior must not be copied for copyable U64 records. Existing validator dispatches have several passes, so the operation registry test alone does not prove all type, authority, field and owner checks; add direct positive and forged/negative product tests to every named peer. `corevalidate.Validate` currently JSON-clones input at line 246, so raw product-fact limits must be counted before that call.

### Shared source scan, running consumer, surface, and evidence

**Analogs:** `examples/longest_line/lib/longest_line.schway`, `examples/longest_line/longest_line.schway`, `session_phase39_longest_line_test.go`, `native_phase39_longest_line_test.go`, `main_phase39_longest_line_test.go`, `surface/refusals.go`, and `surfacemanifest/manifest.go`.

The library currently owns one scalar `byte_len`/`byte_at` loop and returns a bound maximum (`lib/longest_line.schway:7-33`). Replace it with one scalar pass, keeping counters scalar through the loop and constructing `ScanStats` after the loop. The entry currently imports one helper and passes the borrowed view under the specialized owner route (`longest_line.schway:3-9,43-48`); change it to import `type ScanStats` plus `fn scan`, bind the returned product, project `longest_line_bytes`, then let the compiler-minted release occur after the final view read.

The source census in `session_phase39_longest_line_test.go:80-113` pins the two tracked source files and guards against copying the scan into the entry. Its adjacent answer/mutant root (`:133-195`) has ten independent literal longest-line cases and reached wrong-delimiter/final-suffix mutants. Reuse that structure for all four independent field answers; words-only mutants belong to the words projection and should be checked there, since they may leave the `longest_line` CLI answer unchanged. Preserve the public and physical checks in `cmd/schway/main_phase39_longest_line_test.go:118-263` and `native/native_phase39_longest_line_test.go:242-313`; exercise acquisition errors, cap 65,536/+1, empty failure stdout, path-free stderr, and exactly-once cleanup.

Surface refusal entries are simple stable triples (`surface/refusals.go:8-12,14-60`) returned as a defensive copy (`:62-75`). `surfacemanifest.Current` builds the installed description from checked route facts and `syntax.CurrentAuthoringBounds` (`surfacemanifest/manifest.go:106-110,200-227`); extend the manifest for admitted construction/projection/type import and explicit unsupported neighbors, including specialized owner route and absent Unit route. `cmd/schway.runSurface` already serializes the current manifest (`cmd/schway/main.go:140-158`). Extend `surfacemanifest/manifest_test.go` and the session surface controls; do not add a parallel manifest path.

The successor source inventory belongs in both independent consumers, with a new `testdata/phase40/new-fixture-ledger.json`. The closest patterns are `session_phase34_prechange_test.go:199-267,941-985` and `session_phase39_fixture_ledger_test.go:36-79,81-161`: sorted exact path allowlists, source hashes, reasons, missing/extra/tracked controls, and byte snapshots. Add Phase 40 successor rows while keeping Phase 39 ledgers and all M007 raw paths, goldens, receipts, and archives byte-for-byte unchanged.

## Schema Reader and Gate Census

The planner must make the `lang.core/1` additive-vocabulary versus `lang.core/2` decision after reviewing this complete seam set. `provisional lang.core/2` in research is an assumption, and no research cap is locked.

| Reader / writer | Current symbols and behavior |
|---|---|
| Core identifiers | `core.Schema` and `core.Schema1` are `/0` and `/1` (`core/core.go:10-13`). `core.Program.Schema` serializes the selected value (`:15-25`). |
| Source checker | `check.Program` starts at `/0` (`check/check.go:95`) and selects `/1` for structured scalar, terminal match, linear, and payload/match lowering (`:367,384,407,462`). |
| Raw-core gate | `(*validator).run` accepts exactly `/0` or `/1` (`corevalidate/corevalidate.go:340-342`); `/1` requires at least one linear body (`:391-403`), while linear and match-arm body cases require `/1` (`:422-440`). This is the primary core-schema reader. |
| Evidence writer | `evidence.Build` begins with `/0`, then branches when `checked.Program.Schema == core.Schema1` to evidence `/1`, core `/1`, execution `/1`, and diagnostic `/1` (`evidence/evidence.go:215-231`). |
| Evidence readers/identity | `evidence.Validate` adds `/1` identity claims and execution/foreign digests when `expected.Manifest.Schema == Schema1` (`evidence.go:334-407`); `manifestID` has a separate `/1` identity form (`:414+`). |
| Reducer | `dropOffpathForeignStage` branches on `p.Schema == core.Schema1` before directional signature facts (`reduce/reduce.go:455-475`). |
| Frozen compatibility tests | `core/core_phase35_test.go:28-42` pins `/0`, `/1`, operation and field counts; `session_phase35_prechange_test.go:242-243` pins core identifiers in the historical corpus. Preserve historical bytes; add current schema matrix controls rather than rewriting receipts/goldens. |

There are no core schema checks in the C operation emitter itself; its file-owner application admission is `checkFileBytesOwnerProgram`. `session` and native/evidence routes reach the raw-core gate through existing validation flows. A schema decision must still update the checker producer, `corevalidate` whitelist/feature requirements, evidence schema mapping/readers, reducer branch where relevant, and current tests in one compatibility plan.

## Shared Patterns

### Explicit identity and deterministic merge order

**Sources:** `modload/merge.go:45-53,92-112`; `check/check.go:2303-2329,2353-2397,6867`.

Sort imported modules by module name, preserve declaration and source order within each module, attach diagnostics to the importing unit, and derive imported type identity from the defining module/declaration. Never accept a same-name equal-shape foreign type through a bare-name fallback.

### Independent raw facts and bounded work

**Sources:** `corevalidate/corevalidate.go:232-256,340-403`; `modload/caps_test.go:69-140`.

Validate untrusted core fields before JSON cloning or expensive peer traversal. Use explicit finite limits with N/+1 controls at every untrusted boundary. Count declaration fields plus constructor/projection reference cells (or document a different exact unit); don't reuse the sum-alternative cap by convenience.

### Owner discharge and error tuple

**Sources:** `checkFileBytesOwnerPostAssembly`, `fileBytesOwnerLifecycleValid`, `fileBytesOwnerOriginProblem`, `ValidateFileBytesOwnerPaths`, `RunFileApplication`, and `checkFileBytesOwnerProgram` listed above.

Each consumer derives the closed route on its own. Keep acquire/view live through scan and projection, release exactly once afterward, and return only the checked U64. Preserve the binding-specific file cap and existing acquisition-error/CLI privacy contract.

### Diagnostic and surface stability

**Sources:** `diagnostic.Error` call sites in `check/check.go`, `check/check_phase34_refusal_test.go:185-223`, `surface/refusals.go:8-12`, `surfacemanifest/manifest.go:106-110`.

Pin stable codes, actual primary spans, unit attribution, canonical order, no machine repairs for prose hints, and manifest admission/refusal claims. Rendered location/snippets must not enter semantic identity.

### Historical evidence and test lanes

**Sources:** Phase 39 session/CLI/native tests and both inventory consumers cited above; `core/core_test.go:799-812,1069-1073`.

Keep interpreter literals, native O0/O3/O3-LTO, CLI differential answers, reached source mutants, owner cleanup observers, and source inventory as distinct claims. Do not substitute engine agreement for literal answers or alter historic evidence to fit the new source closure.

## No Exact Semantic Analog

| New behavior | Closest partial analog | Boundary for the planner |
|---|---|---|
| Nominal flat source `record` and copyable product value | `ast.DataDecl` / `core.DataType` | Sum variants have different identity and payload/authority semantics; keep product facts distinct. |
| Named `value.field` projection | `OpDestructurePayload` dispatch and field mapping | Sum payload destructure consumes a source alias; product projection reads an immutable copyable value and must not inherit consumption. |
| One pass returning all four `ScanStats` fields | Existing `longest_line(ByteView) -> U64` loop | Keep LF/ASCII whitespace/raw-byte contracts, derive all four answers in the single source function, and add independent literal field checks. |

## Planning Guardrails

- Keep the four target plans and every consumer obligation; do not drop a validator or safety control to meet the plan count.
- Preserve the locked grammar: dedicated `record`; explicit named fields in any order; bound `let`/`var` U64 operands snapshot into immutable values; construction/projection are let-bound; fields are whitespace-separated with no commas. No syntax re-evaluation is needed.
- Wrong-word mutants exercise `words` projection, not the `longest_line` CLI result.
- No dependency, backend, framework, or separate compilation is introduced.

## Metadata

**Analog search scope:** frontend AST/token/parser/formatter, module merge/import resolution, typed core/schema consumers, existing file-owner route peers, surface manifest, Phase 39 example and evidence roots.
**Files scanned:** 34 proposed changed/created files plus listed tracked analog ranges.
**Pattern extraction date:** 2026-10-19
