<user_constraints>
## User Constraints — verbatim locked decisions

## Implementation Decisions

### Product syntax and explicit module identity

- **D-01:** Add a dedicated nominal `record` declaration, distinct from sum
  `data` and foreign ABI `RecordLayout`. Use `Name { field: local ... }` for
  full construction and `value.field` for named projection. Canonical field
  entries are one per line, whitespace-separated without commas. There is
  one supported spelling, not parallel record/data/alias forms.
- **D-02:** Reuse the existing `type ScanStats` and `fn scan` items in explicit
  import/export blocks. A consumer must explicitly import the returned product
  type even when the call-result local is inferred. Exporting a product type
  exposes its named U64 fields for reading and complete construction; this
  slice does not introduce field privacy, opaque products or re-export syntax.
- **D-03:** Type identity belongs to the defining module and declaration, not
  bare spelling or equal field shape. Refuse hidden, missing, collided,
  mismatched and forged identities deterministically, including two equal
  shapes from different modules. Preserve existing whole-program source/type
  digest invalidation. No external layout, C ABI, serialization, stable size
  or separate-compilation guarantee follows from by-value execution.

### Complete values and calm canonical source

- **D-04:** Require every declared field exactly once with an explicit
  `field: value` label. Accept named fields in any source order; examples use
  declaration order, while the formatter preserves actual field order and
  comment attachment. Do not sort fields or turn order into a nominal identity
  substitute. Reject missing, duplicate, unknown and wrongly typed fields.
- **D-05:** Constructor operands are already-bound U64 values in the current
  scope, including reads of `let` and `var` locals. Construction snapshots
  their current values into an immutable product; later local assignment
  cannot change it. Do not force redundant immutable counter copies. No
  positional, shorthand, omitted/defaulted, spread or expression-valued fields.
- **D-06:** Introduce construction and projection as `let` bindings; function
  results remain bound locals. Admit ordinary unary product returns and
  call-result bindings needed by `scan`, followed by U64 projection. Derive
  abilities structurally from the U64 fields and preserve by-value semantics;
  do not misclassify the value as affine authority. General product parameters,
  explicit copy-expression forms, chained expressions, equality, mutation,
  partial initialization and product loop carries have no consumer here.
- **D-07:** Products remain flat and U64-only. Refuse nested, Bool or other
  non-U64, resource, owner, view, borrow and pointer fields independently.
  All scan counters stay scalar during the loop; construct only after it.
  No new lifetime or authority escape may hide behind a product name.

### Diagnostics and discoverability

- **D-08:** Report bounded independent field/import/projection causes in
  deterministic source order, preserving existing canonical module order and
  diagnostic identity rules. Suppress only dependent cascades when an invalid
  or ambiguous type makes those facts unknowable. Retain the existing parser
  recovery-point ownership, parse-error gate and explicit truncation behavior;
  recovered syntax must not reach checking or native emission.
- **D-09:** Point at the actual offending label/value/import/projection.
  Missing-field diagnostics name missing fields in declaration order and use
  a deterministic constructor anchor compatible with Phase 34's recovery/span
  contract. Research must validate the exact anchor rather than mechanically
  impose a zero-width span. Keep unit attribution and host-path privacy.
- **D-10:** Give actionable absent-form explanations for adjacent unsupported
  product/type-import forms. Selecting a value, deleting a field, changing a
  type or adding a semantic import is a prose hint, not a machine-applicable
  repair. Pin codes, spans, ordering and manifest claims with independent
  controls; rendered line/column/snippets must not perturb semantic identity.
  The installed surface manifest describes exactly the admitted contexts and
  refusals, including the specialized owner route and still-absent Unit route.

### Runnable gain and independent assurance

- **D-11:** Preserve the exact milestone byte contract: LF-count lines; words
  are nonempty runs outside ASCII 9–13 and 32; bytes count every byte; longest
  line excludes LF and includes a final unterminated suffix. Keep algorithms
  in Schway. Refactor `longest_line` to use this actual scan implementation,
  not a copy, four separate scans or a host-side counting primitive. Phase 41
  will consume this same module for `wc`.
- **D-12:** Explicitly widen the specialized file-owner route for the scan's
  product result and checked U64 projection. Establish acquire/view/scan/
  projection/release/U64-return in every relevant independent consumer; release
  remains after the last view read. Keep the binding-specific 65,536-byte cap,
  exact acquisition-error tuple, path-free stderr, empty failure stdout and
  exactly-once acquired-owner discharge. Do not infer this admission from pure
  record returns or allow general owner/scalar interleaving.
- **D-13:** Independently derive construct/project/type/import/authority facts
  in checker, raw-core validator and origin validator; independently establish
  the required lifetime route in path oracle, interpreter and C emitter, with
  module/session/evidence integration. Reach forged-fact, wrong-identity,
  early/double-release and unsupported-neighbor controls. Literal answers for
  all four fields, swapped-field/wrong-count mutations and current public
  longest-line regressions prove different claims from event agreement.
  Check new by-value lowering at existing O0/O3/O3-LTO levels and use the
  existing sanitizer lane for any changed memory-safety subject.
- **D-14:** Target four plans under the milestone's twelve-plan review ceiling.
  Enumerate all independent obligations before widening; every plan names a
  consumer behavior or safety obligation. If the complete work exceeds that
  ceiling, review scope before implementation, retaining controls. Do not
  split off an enabling-only phase or silently reduce accepted requirements.

### Research obligations and agent discretion

- **D-15:** Before planning, inventory source/type-node, merged product-field
  fact and raw-core/validator-work budgets. Choose explicit finite limits with
  exact-limit/limit-plus-one controls at all untrusted boundaries; do not reuse
  the unrelated 4,096 sum-alternative cap merely because it exists. Determine
  representation, nominal identity plumbing, lexical/constructor/projection
  ambiguity handling and deterministic diagnostic anchors from actual source.
  These are implementation research obligations, not open user preferences.
- **D-16:** Reuse current local modules, source digests, bounded process/test
  runners, physical observers and cost lanes. Preserve all M007 raw paths,
  goldens, receipts and archived decisions. Preserve the user's modified
  `.planning/config.json` and research cache. Inspect repeated inventory cost
  before any consolidation; no general registry/evidence refactor is promoted.
  Planning uses source/static checks; runtime receipts follow execution and
  concrete remote actions retain their later commit-specific checkpoint.

Exact helper/file naming, core encoding, compiler work decomposition and
focused deterministic fixtures are delegated within these decisions. Prefer
no new dependency. No latency, human-readability or final two-host claim is
established by this discussion.

Deferred scope and canonical references remain in 40-CONTEXT.md.
</user_constraints>

# Phase 40: Shared ScanStats and product types — Research

**Researched:** 2026-10-19
**Domain:** Go-hosted compiler frontend, typed core, local modules, bounded file-owner route, C17 lowering
**Confidence:** HIGH for source seam map; MEDIUM for plan allocation; LOW for unmeasured budgets/schema recommendation.

## Summary

Phase 40 must deliver a running local scan, explicit product type import, immutable four-field result, projection through the current file-owner route, and the longest_line consumer. Product demos alone do not establish APP-17. Current ownership spans parser/checker/module merge, independent raw-core/origin validation, path oracle, interpreter, C emitter, surface, session and CLI tests. [VERIFIED: .planning/ROADMAP.md:68-91]

**Primary recommendation:** four consumer-bearing plans: local product semantics; explicit imported nominal identity; all independent owner-route peers and by-value native lowering; then the ordinary shared scan and public longest_line refactor. Source inspection does not show that full work cannot fit four plans. [VERIFIED: .planning/ROADMAP.md:83-91,139-152]

<phase_requirements>
## Phase Requirements

| ID | Exact requirement excerpt | Research support |
|---|---|---|
| REC-01 | “flat immutable product of named U64 fields” | AST/parser, checker/core representation, interpreter/C17 value, literal outputs. [VERIFIED: .planning/REQUIREMENTS.md:32] |
| REC-02 | “independent raw-core/origin validation refuse missing, duplicate, unknown or wrongly typed fields” | Independent source, raw-core and origin controls. [VERIFIED: .planning/REQUIREMENTS.md:33] |
| MOD-08 | “explicitly export ScanStats and scan” and “explicitly import the type and function” | Module merge, checker import identity, source/type digest mutation controls. [VERIFIED: .planning/REQUIREMENTS.md:34] |
| APP-17 | “project longest_line_bytes, release the owner and return U64” | Narrow route tests in checker, corevalidate, originvalidate, pathoracle, interp and cgen. [VERIFIED: .planning/REQUIREMENTS.md:35] |
| MOD-09 | “computes lines, words, bytes and longest_line_bytes in one pass” | Scalar source loop, post-loop construction, literal fields and source mutation controls. [VERIFIED: .planning/REQUIREMENTS.md:36] |
| DX-25 | “locatable diagnostics and truthful schway surface --json entries” | Surface/diagnostic changes and independent manifest drift controls. [VERIFIED: .planning/REQUIREMENTS.md:37] |
</phase_requirements>

## Project Constraints (from AGENTS.md)

- “Go 1.24 standard library hosts Stage 0”; “Readable C17 emitted to installed Clang is the development native path”; “Prefer standard-library-only and shallow audited boundaries.” [VERIFIED: AGENTS.md:35-38]
- “Text remains Git-friendly and formatter-owned”; deterministic fixtures, negative controls, properties, mutation, differential execution and sanitizers have distinct cost lanes. [VERIFIED: AGENTS.md:39-43]
- Initial host priorities are macOS and Linux; avoid host-specific type/layout contracts. [VERIFIED: AGENTS.md:44-45]
- Begin changes through a GSD command; the read-only init query already started this research workflow. No source/runtime files were changed. [VERIFIED: AGENTS.md:80-90]
- At planning transitions, compare roadmap/maturity claims with source/tests, review relevant dormant seeds, and surface three next capabilities with blocker, complete slice, checker change, evidence, owner and priority trigger. The context already gives all three and records scoped seed decisions. [VERIFIED: AGENTS.md:101-130; 40-CONTEXT.md]
- Every feature phase should have runnable gain and controls tied to the capability; each plan requires a named witness or safety obligation. [VERIFIED: AGENTS.md:125-130]

## Architectural Responsibility Map

| Capability | Primary owner | Secondary owner | Evidence |
|---|---|---|---|
| Record grammar, recovery and formatting | internal/compiler/ast + syntax | surface/diagnostic | Token-driven parser and formatter; current parser accepts only existing declaration forms. [VERIFIED: internal/compiler/syntax/parser.go:100-175; internal/compiler/syntax/format.go:1-180] |
| Product identity and source typing | check + core | corevalidate | Checker produces typed facts; corevalidate is source-blind and independently rejects inconsistent core. [VERIFIED: internal/compiler/corevalidate/corevalidate.go:229-255,340-440] |
| Explicit module type identity | modload + check | session/corevalidate | Module merge carries imported functions only today; checker explicitly refuses type items. [VERIFIED: internal/compiler/modload/merge.go:40-113; internal/compiler/check/check.go:2353-2385] |
| Owner/view/result route | check | corevalidate, originvalidate, pathoracle, interp, cgen | Closed shape matchers independently constrain the route. [VERIFIED: internal/compiler/check/check.go:4840-4959; internal/compiler/corevalidate/corevalidate.go:1627-1634; internal/compiler/originvalidate/originvalidate.go:2076-2183; internal/compiler/pathoracle/pathoracle.go:1617-1648; internal/compiler/interp/interp.go:721; internal/compiler/cgen/cgen_program.go:671-742] |
| Source scan and public program | examples/longest_line library and entry | session/native/cmd | Existing library/app boundary is the direct replacement point. [VERIFIED: examples/longest_line/lib/longest_line.schway; examples/longest_line/longest_line.schway] |

## Standard Stack

| Component | Observed | Use |
|---|---|---|
| Go standard library | Go 1.24.0 (current shell) | Parser, checker, validators and test runners. [VERIFIED: go version command; AGENTS.md:35-38] |
| C17 / Clang | Apple Clang 21.0.0 available at /usr/bin/clang | Existing native pipeline; current host only. [VERIFIED: clang --version command; AGENTS.md:35-38] |
| New dependencies | None proposed | Custom compiler feature under standard-library-only boundary. [VERIFIED: 40-CONTEXT.md D-16; AGENTS.md:37-38] |

No new backend or framework is warranted. The syntax and consumer are already locked; general product parameter/copy expression syntax remains out of scope. [CITED: 40-CONTEXT.md D-01-D-07]

## Architecture Patterns

### Separate nominal product facts from sums and ABI layouts

core.Program currently contains Schema, Module, ModuleID, DataTypes, Functions and resolved function Imports. DataType is a sum-alternative declaration; RecordLayout records foreign C size/alignment/offset obligations. TypeRef stores a constructor string and TypeFact stores its shape and abilities. [VERIFIED: internal/compiler/core/core.go:10-25,37-50,243-269,633-657] Represent source records with their own declaration/fact type and stable defining-module identity. Keep ordered U64 fields in that declaration; do not repurpose DataType or foreign RecordLayout. Constructor facts must preserve source order for diagnostics while validating every declared field exactly once.

The checker helper currently generates semantic IDs with the exact expression “return "s1:" + module + ":" + kind + ":" + name”; no-argument typeKey uses “return value.Constructor”. [VERIFIED: internal/compiler/check/check.go:6852-6867] Treat this as an existing pattern, then make raw-core and origin peers independently rederive product identity from module plus declaration. Do not infer identity from a bare name or equal shape. [ASSUMED]

Core currently declares “Schema  = "lang.core/0"” and “Schema1 = "lang.core/1"”; corevalidate admits only those, and requires linear bodies to use Schema1. [VERIFIED: internal/compiler/core/core.go:10-13; internal/compiler/corevalidate/corevalidate.go:340-440] Recommendation: add an explicit next schema for product vocabulary, provisionally lang.core/2, while preserving /0 and /1 semantics and historical bytes. Update all active schema gates together. This is a compatibility task, not a claim that every historical evidence file must be regenerated. [ASSUMED]

The operation registry calls out check, corevalidate, interp, cgen, pathoracle and originvalidate as consumers; TestAllOperationKindsHandledAtEverySite exists to require exhaustive dispatch. It currently includes “OpConstructPayload OperationKind = "construct_payload"” and “OpDestructurePayload OperationKind = "destructure_payload"”. [VERIFIED: internal/compiler/core/core.go:707-723,882-890] Give product construction and projection explicit checked operations or equally explicit facts, register each operation, and update each dispatch deliberately. Do not encode the new semantics as plain OpCopy or payload operations. [ASSUMED]

Use a dedicated immutable product value in the interpreter: nominal identity plus declaration-ordered U64 slots. C17 may use an internal struct/by-value representation with field names mapped to those slots. No external layout, serialization or FFI guarantee follows. The checker snapshots each already-bound local's U64 value at construction, so later var assignment cannot mutate the product. [CITED: 40-CONTEXT.md D-03-D-07]

### Imported type facts

Module merge sorts imported modules by name, includes imported functions and rejects imported data today. It counts functions plus data in the merged declaration budget. [VERIFIED: internal/compiler/modload/merge.go:40-113] The parser already retains type import items; checker resolution currently emits module.type_import_unsupported and recognizes only fn exports. [VERIFIED: internal/compiler/check/check.go:2353-2385] Add type declarations into the merged canonical unit and source digest. Carry explicit type import/export identity into typed core, either with a kind-bearing import fact or a separate type-import fact. [ASSUMED]

The consumer explicitly imports type ScanStats and fn scan from one module. A call result's inferred type does not confer import authority. Same-name/equal-shape products from different modules have distinct nominal IDs. Check hidden, absent, duplicate, mismatched, collision and digest-mutation controls without a global bare-name fallback. [CITED: 40-CONTEXT.md D-02-D-03; .planning/REQUIREMENTS.md:34]

### Structural ability and flat boundary

ability.combineStructural ANDs copy/drop/share/send/escape across children, and U64 is listed among primitive constructors granting all five. [VERIFIED: internal/compiler/ability/ability.go:43-55,135-143] Derive product abilities from its U64 fields; independently reject any raw-core authority-bearing field rather than trusting checker grants. The accepted product creates no affine authority. [CITED: 40-CONTEXT.md D-06-D-07]

### Bounded budgets and raw-core preflight

The parser's exact existing discrete caps are “MaxSourceBytes = 1 << 20”, “MaxTokens = 1 << 17”, “MaxDeclarations = 4096”, “MaxFunctions = 1024”, “MaxImportsPerModule = 16”, “maxAlternatives = 4096”, “maxLinearBindings = 1 << 16” and “maxTypeNodes = 4096”. [VERIFIED: internal/compiler/syntax/parser.go:14-26,72-96] The imported-module loader separately bounds module count, import depth and total source bytes; TestPhase30CapsExactNAndNPlusOne is the existing exact-N/+1 control pattern. [VERIFIED: internal/compiler/modload/load.go:12-28; internal/compiler/modload/caps_test.go:69-140]

Recommended initial limits, to confirm against the chosen representation:

| Budget | Recommended cap | Boundary controls |
|---|---:|---|
| Fields per record | 64 | 64 accepted; 65 refused at source and raw core |
| Product declarations | Existing merged declaration cap, 4,096 | Exact cap and +1 across modules |
| Aggregate product fact cells | 65,536 across declarations, constructor field-label references and projection references in all merged modules | Exact and +1 at parser/source, merged loader/check, typed core before clone, and origin peer |
| Per-peer product work | At most one indexed membership visit per counted field cell; saturating counter refuses above 65,536 cells | Exact and +1, with test proving preflight precedes traversal |

[ASSUMED] These are recommendations, not established production limits. The aggregate cap is independent from the unrelated sum-alternative cap and counts field-use fan-out as well as declarations. corevalidate currently JSON-clones the whole Program before validator.run; preflight product counts before that clone. [VERIFIED: internal/compiler/corevalidate/corevalidate.go:229-255,5643-5659] Its LinearWorkLimit is “return 16*facts + 17”, a separate existing cost formula, not a product cap. [VERIFIED: internal/compiler/corevalidate/corevalidate.go:89] Do not substitute Path oracle MaxPaths or scalar checker work for product limits. [VERIFIED: internal/compiler/check/scalar.go:36; internal/compiler/pathoracle/pathoracle.go:1640-1648]

The source budget must aggregate imported modules, not reset per file. Raw-core checks must include declared fields and all operation field references before clone or peer traversal. For map-backed label lookup, each fact cell can be checked once; avoid repeated all-fields-by-all-types scans. If implementation represents constructor facts differently, state the exact counted units and retain exact N/+1 controls at every untrusted boundary. [ASSUMED]

### The specialized owner route

checkFileBytesEntry currently admits PathToken -> U64, three or four legacy bindings, the ByteView call and release; checkFileBytesOwnerPostAssembly separately derives view ownership and last-read ordering. [VERIFIED: internal/compiler/check/check.go:4840-4959] Add a single closed shape for acquire → view → scan(ByteView) -> product → checked U64 projection → release → U64 return. Ensure release follows the final view read. The specialized route must not generalize to arbitrary owner/scalar interleaving. [CITED: 40-CONTEXT.md D-12]

Independent existing consumers that need their own positive route and direct forged/negative controls:

- corevalidate lifecycle and operation replay. [VERIFIED: internal/compiler/corevalidate/corevalidate.go:1627-1634,3208]
- originvalidate owner/origin and publication validation. [VERIFIED: internal/compiler/originvalidate/originvalidate.go:2076-2223]
- pathoracle file-owner path matcher. [VERIFIED: internal/compiler/pathoracle/pathoracle.go:1617-1648]
- interpreter file application path. [VERIFIED: internal/compiler/interp/interp.go:721]
- cgen application-shell admission and native file-owner emission. [VERIFIED: internal/compiler/cgen/cgen_program.go:671-742,3232-3440]

Each peer should refuse early release, double release, projection after release, forged type/field identity, borrowed escape and unsupported interleaving. A pure product return must not itself make the file-owner entry executable. Retain the exact 65,536-byte binding cap, acquisition errors, path-free stderr, empty failure stdout and exactly-once discharge. [CITED: .planning/REQUIREMENTS.md:27-36; 40-CONTEXT.md D-11-D-13]

### Diagnostics, surface and inventory

Pin source diagnostics by code, actual offending span, order, unit and stable semantic identity. Missing fields list declaration-order names at a deterministic constructor anchor, whose exact width must follow the Phase 34 recovery contract rather than an assumed zero-width span. Rendered location/snippet changes must not change semantic identity. [CITED: 40-CONTEXT.md D-08-D-10] Update the formatter, installed surface JSON and negative manifest controls together with admission.

Phase 39's tracked source closure is exactly examples/longest_line/lib/longest_line.schway and examples/longest_line/longest_line.schway. The sorted source census and testdata/phase39/new-fixture-ledger.json are checked by two historical inventory consumers. [VERIFIED: internal/compiler/session/session_phase39_longest_line_test.go:93-113; internal/compiler/session/session_phase39_fixture_ledger_test.go:21-33,90-100; .planning/phases/39-scalar-longest-line/39-02-SUMMARY.md:108-133] Phase 40's new scan source plus changed source closure needs explicit successor inventory rows in both consumers. Keep the Phase 39 ledger and its historical acceptance bytes unchanged; do not consolidate the independent Phase 34 and Phase 36 checks. [ASSUMED]

## Don't Hand-Roll

| Problem | Avoid | Use |
|---|---|---|
| Authority/copy behavior | General ability or affine framework | Existing sealed structural derivation for flat U64 fields; independent closed product checks. [VERIFIED: internal/compiler/ability/ability.go:43-55,80-111] |
| Product identity | Bare name, shape equality, foreign ABI layout | Defining-module identity and explicit type import/export. [CITED: 40-CONTEXT.md D-01-D-03] |
| File-owner admission | Generic owner/scalar interleaving | One narrow route check in each current peer. [VERIFIED: internal/compiler/check/check.go:4840-4959; 40-CONTEXT.md D-12-D-13] |
| Byte semantics oracle | Engine agreement or host-side count helper | Independent literal answers for each field and reached source mutations. [CITED: .planning/REQUIREMENTS.md:32-37] |
| Historical source inventory | Rewrite frozen Phase 39/M007 rows | Add a successor Phase 40 inventory entry and preserve old bytes. [VERIFIED: internal/compiler/session/session_phase39_fixture_ledger_test.go:36-44,90-100] |

## Four-Plan Obligation Allocation

1. **Local product values and diagnostics — REC-01, REC-02, DX-25 local surface.** Add AST/parser/recovery/formatter support, explicit product core facts and construct/project typing, U64 ability derivation, value snapshots, field and raw-core preflight. Name construction/projection/refusal diagnostics and surface forms. Controls: missing/duplicate/unknown/wrong-type, non-U64/nested/authority, source order, var snapshot, exact limit/+1.
2. **Imported nominal identity — MOD-08.** Merge product declarations in canonical module order; resolve explicit type exports/imports; carry/import type facts into core; independently reject hidden, missing, colliding, mismatched and forged identities; preserve source/type digest invalidation. Add independent source-change/field-shape controls.
3. **Owner route and emitted product value — APP-17 and REC-02 peers.** Widen checker, corevalidate, originvalidate, pathoracle, interpreter and cgen only for the call-result projection route. Add owner lifecycle controls and by-value lowering at O0/O3/O3-LTO. Use focused sanitizer only for an actual changed memory-safety subject.
4. **Shared ordinary scan and runnable longest_line — MOD-09, APP-17 acceptance, DX-25 integration.** Implement one scalar byte pass for lines/words/bytes/longest-line; construct only after the loop; import the same scan/type in the running utility and project longest_line_bytes; extend literal/mutation/public/physical evidence and add successor source inventory rows.

Each proposed plan has a named consumer behavior or safety obligation. The owner-route plan is the risk center because six independent source/execution peers must agree, but inspection does not establish that it cannot fit the target envelope. If full acceptance exceeds four Phase 40 plans or the twelve-plan milestone ceiling, run the explicit scope review before implementation and preserve all controls; do not defer the runnable refactor or silently cut a peer. [VERIFIED: .planning/ROADMAP.md:83-91,139-152]

## Common Pitfalls

- Bare-name or equal-shape type lookup accepts a colliding imported type. Resolve identity through defining module and declaration and validate that fact independently. [VERIFIED: internal/compiler/check/check.go:6852-6867; 40-CONTEXT.md D-03]
- Counting only declaration fields misses constructor-reference fan-out and raw in-memory typed-core input. Count references as well and preflight before clone. [ASSUMED]
- Updating parser/checker without formatter and surface manifest creates a noncanonical or misleading language form. [VERIFIED: internal/compiler/syntax/parser.go:100-175; internal/compiler/syntax/format.go:1-180; .planning/REQUIREMENTS.md:37]
- General product-call acceptance does not widen the owner route in the other independent peers. [VERIFIED: .planning/ROADMAP.md:87; 40-CONTEXT.md D-13]
- Releasing before projection violates ByteView lifetime even though the product itself is copyable. [VERIFIED: internal/compiler/check/check.go:4952-4990; 40-CONTEXT.md D-12]
- Reusing 4,096 sum alternatives as a product-field cap lacks a domain justification. [VERIFIED: internal/compiler/syntax/parser.go:25-26; 40-CONTEXT.md D-15]
- Rewriting M007 or Phase 39 historical fixture/golden bytes to make current tests pass erases historical boundaries. Add successor evidence and preserve old artifacts. [CITED: 40-CONTEXT.md D-16; .planning/phases/39-scalar-longest-line/39-VERIFICATION.md]

## Code Examples

Chosen source form, from the locked context; this is proposed syntax, not executable syntax in the inspected source:

    export {
      type ScanStats
      fn scan
    }

    record ScanStats {
      lines: U64
      words: U64
      bytes: U64
      longest_line_bytes: U64
    }

    let stats = ScanStats {
      lines: lines
      words: words
      bytes: length
      longest_line_bytes: maximum
    }
    let answer = stats.longest_line_bytes

Keep scalar loop state in the source scanner, then construct the product after the loop. The consumer imports both type and function, binds the call result, projects one field, releases after the view's last read, and returns U64. [CITED: 40-CONTEXT.md D-01-D-07, D-11-D-12]

## Validation Architecture

Nyquist validation and security enforcement are enabled: exact config values are “"nyquist_validation": true”, “"security_enforcement": true” and “"security_asvs_level": 1”. [VERIFIED: .planning/config.json:22-50]

### Proposed commands and cost lanes

| Lane | Command proposal | Cost and accounting |
|---|---|---|
| Static/unit | go test -p=1 -parallel=1 ./internal/compiler/syntax ./internal/compiler/check ./internal/compiler/modload ./internal/compiler/core ./internal/compiler/corevalidate ./internal/compiler/originvalidate ./internal/compiler/pathoracle ./internal/compiler/surface ./internal/compiler/session -run '^TestPhase40' -count=1 -v -timeout=30s | Fast; 30-second timeout per test binary. |
| Interpreter literal fields | go test -p=1 -parallel=1 ./internal/compiler/session -run '^TestPhase40ProductLiteralFields$' -count=1 -v -timeout=30s | 12 literal vectors × 4 fields = 48 independently expected results. |
| Native lowering | go test -p=1 -parallel=1 ./internal/compiler/cgen ./internal/compiler/native -run '^TestPhase40ProductNative' -count=1 -v -timeout=180s | O0, O3 and O3-LTO; four projected fields per level = 12 by-value lowering subjects plus owner-route cleanup. |
| Public utility | go test -p=1 -parallel=1 ./cmd/schway -run '^TestPhase40LongestLine' -count=1 -v -timeout=180s | Ten longest-line byte vectors × two public engines = 20 subjects, plus reached source mutants. |
| Focused sanitizer | Existing native sanitizer runner, only if product/owner lowering introduces a memory-safety subject. | Separate cost lane; one valid product-through-owner execution. Do not use sanitizer as a type/lifetime oracle or run a broad corpus. |

These are new test roots to CREATE, not tests that have already run. -count=1 disables test caching. Run verbose and compare observed roots/subtests/subject counters against the inventory below. A missing root, “no tests to run”, or a skipped required subtest is not a pass. If Clang/LTO/sanitizer is unavailable, record a classified unavailable lane; do not silently convert it into passing coverage. The research performed no project tests, source execution, native build, sanitizer probe or broad suite.

### CREATE: exact intended root and subtest inventory

| Package | Root and exact child inventory |
|---|---|
| internal/compiler/syntax | TestPhase40ProductSyntaxAndBounds: record-declaration; whitespace-fields-no-commas; written-order-and-comment-attachment; recovery-gate-prevents-checking; per-record-field-limit-N; per-record-field-limit-N-plus-one. |
| internal/compiler/check | TestPhase40ProductConstructionProjectionAndDiagnostics: all-fields-declaration-order; all-fields-any-order; let-var-snapshot; missing-fields-declaration-order-and-constructor-anchor; duplicate-field; unknown-field; wrong-field-type; non-u64-field; nested-field; expression-valued-field-refused; known-field-projection; unknown-field-projection; unary-product-call-return; product-parameter-refused; copy-expression-refused; chained-expression-refused; partial-initialization-refused; product-loop-carry-refused. TestPhase40ProductFileOwnerRoute: acquire-view-scan-project-release-return; release-before-last-view-read; double-release; projection-after-release; unsupported-owner-scalar-interleaving; pure-product-return-does-not-admit-file-route. |
| internal/compiler/modload | TestPhase40ProductTypeImportIdentityAndMergedLimits: explicit-type-and-fn-import; missing-type-import; type-not-exported; exported-type-missing-declaration; duplicate-import-collision; same-name-equal-shape-distinct-module; mismatched-definition-identity; canonical-module-order; merged-field-limit-N; merged-field-limit-N-plus-one. |
| internal/compiler/corevalidate | TestPhase40ProductRawCoreFactsAndPreflight: valid-complete-product; missing-field-fact; duplicate-field-fact; unknown-field-fact; wrong-field-type; non-u64-or-nested-field; forged-product-type-id; duplicate-or-forged-product-id; forged-field-projection; wrong-schema-product-operation; raw-fact-limit-N-before-clone; raw-fact-limit-N-plus-one-before-clone. TestPhase40ProductCoreOwnerLifecycle: valid-route; early-release; double-release; project-after-release; unsupported-interleaving; product-only-return-does-not-authorize-route. |
| internal/compiler/originvalidate | TestPhase40ProductOriginAndOwnerControls: valid-route; forged-product-type; forged-field-projection; product-containing-view-refused; early-release; double-release; borrowed-value-cannot-escape; product-only-return-not-owner-evidence. |
| internal/compiler/pathoracle | TestPhase40ProductFileOwnerPaths: valid-scan-project-release-route; projection-before-release-required; early-release; double-release; forged-product-result-type; unknown-projection-field; unsupported-interleaving; pure-product-return-not-file-route. |
| internal/compiler/surface | TestPhase40ProductSurfaceManifest: complete-construction-and-projection-admitted; explicit-type-import-required; nested-and-non-u64-forms-absent; owner-route-exact-shape; Unit-entry-still-absent; stale-manifest-control; overstated-product-form-control. |
| internal/compiler/session | TestPhase40ProductLiteralFields: empty; lf-only; two-lf; one-byte-lf; crlf; nul-byte; unterminated-suffix; high-bytes; middle-shorter; two-equal-lines; all-six-ascii-whitespace; max-file-size. Each checks all four literal outputs through the single source scan (48 output cases). TestPhase40ProductImportDigestControls: imported-type-source-change; imported-field-shape-change; hidden-type; unimported-type; same-name-cross-module-collision. |
| internal/compiler/interp | TestPhase40ProductRuntimeValue: construct-project-return-by-value; arbitrary-source-order-preserved; let-var-snapshot; copyable-flat-u64-product; file-owner-view-live-through-projection; owner-released-on-success; existing-file-errors-preserved. |
| internal/compiler/cgen | TestPhase40ProductC17ByValueLowering: O0; O3; O3-LTO; source-order-independent-field-map; internal-layout-only-no-ffi-claim. |
| internal/compiler/native | TestPhase40ProductNativeLowering: O0; O3; O3-LTO. TestPhase40ProductNativeOwnerCleanup: success-one-release; cap-65536; cap-plus-one-65537; missing-file; read-error; allocation-failure; early-release-core-refusal; physical-missing-free-mutant-reached. |
| cmd/schway | TestPhase40LongestLineSharedScanPublicMatrix: empty/interpreter; empty/native; lf-only/interpreter; lf-only/native; two-lf/interpreter; two-lf/native; one-byte-lf/interpreter; one-byte-lf/native; crlf/interpreter; crlf/native; nul-byte/interpreter; nul-byte/native; unterminated-suffix/interpreter; unterminated-suffix/native; high-bytes/interpreter; high-bytes/native; middle-shorter/interpreter; middle-shorter/native; two-equal-lines/interpreter; two-equal-lines/native. Assert 20 subjects. TestPhase40LongestLineMutationControls: faithful/interpreter; faithful/native; swapped-field-label-mutant/interpreter; swapped-field-label-mutant/native; wrong-lf-delimiter-mutant/interpreter; wrong-lf-delimiter-mutant/native; dropped-final-suffix-mutant/interpreter; dropped-final-suffix-mutant/native. Assert every listed public mutant executes and diverges from the independent longest-line answer. Exercise wrong-word-count mutations against the words projection in TestPhase40ProductLiteralFields, not the longest_line CLI, whose result may correctly stay unchanged. |

The twelve literal input rows should pin all four fields:

| Input label | Independent expected tuple (lines, words, bytes, longest_line_bytes) |
|---|---|
| empty | (0, 0, 0, 0) |
| LF | (1, 0, 1, 0) |
| LF LF | (2, 0, 2, 0) |
| a LF | (1, 1, 2, 1) |
| CR LF | (1, 0, 2, 1) |
| a NUL b c | (0, 1, 4, 4) |
| x LF last | (1, 2, 6, 4) |
| bytes C3 A9 | (0, 1, 2, 2) |
| ab LF c | (1, 2, 4, 2) |
| ab LF cd LF | (2, 2, 6, 2) |
| a, TAB, b, VT, c, FF, d, CR, SPACE, e, LF, f | (1, 6, 12, 10) |
| 65,536 x bytes | (0, 1, 65,536, 65,536) |

The mixed-letter whitespace row includes every ASCII whitespace byte 9–13 and 32; the file-boundary owner controls separately exercise 65,537 bytes as FileTooLarge. Preserve LF-counting, LF-excluded line length, final unterminated suffix and raw-byte accounting. [CITED: .planning/REQUIREMENTS.md:1-23,32-37]

Raw-core and origin controls must directly submit forged in-memory typed core; checker-produced programs cannot prove those independent validators reject forged facts. Product-limit N/+1 rows must exist at source parsing, merged source, raw core before clone and each peer's work preflight. [VERIFIED: internal/compiler/corevalidate/corevalidate.go:229-255,5643-5659]

### REUSE: existing regression roots, not Phase 40 tests

These named roots exist by source inspection; none was rerun in this research:

- cmd/schway: TestPhase39LongestLinePublicFileRunTracer, TestPhase39LongestLinePublicFileMatrix (10 literal inputs × two engines = 20), TestPhase39LongestLinePublicMutationControls, TestPhase39FileRunOutcomes. [VERIFIED: cmd/schway/main_phase39_longest_line_test.go:118-263]
- session: TestPhase39LongestLineBindingIdentity and TestPhase39LongestLineAnswersAndDefects; latter has ten literal cases and reached wrong-delimiter/final-suffix source mutants. [VERIFIED: internal/compiler/session/session_phase39_longest_line_test.go:93-195]
- native: TestPhase39LongestLinePhysicalCleanup children are success-and-consumer-release, cap-and-cap-plus-one, read-eio, malloc-null, missing-free-mutant and short-read-mutant. [VERIFIED: internal/compiler/native/native_phase39_longest_line_test.go:242-313]
- modload: TestPhase30CapsExactNAndNPlusOne is precedent only; it does not test product limits. [VERIFIED: internal/compiler/modload/caps_test.go:69-140]
- core: TestAllOperationKindsRegistered and TestAllOperationKindsHandledAtEverySite must register and dispatch new operations. [VERIFIED: internal/compiler/core/core_test.go:799,1069]
- native: phase29Lanes establishes O0, O3 and O3-LTO, with strict C17 warning flags. [VERIFIED: internal/compiler/native/native_phase29_test.go:29-43]

Phase 39 acceptance is historical and is not current Phase 40 execution. Preserve M007 archive/phase/testdata/golden bytes and Phase 39 acceptance records; add successor source inventory entries for Phase 40 in both existing independent inventory consumers. [CITED: 40-CONTEXT.md D-16; .planning/phases/39-scalar-longest-line/39-VERIFICATION.md; internal/compiler/session/session_phase39_fixture_ledger_test.go:21-33,90-100]

## Security Domain

Security enforcement is enabled at ASVS level 1; exact config values are “"security_enforcement": true” and “"security_asvs_level": 1”. [VERIFIED: .planning/config.json:49-50]

| ASVS area | Applies | Control |
|---|---|---|
| V2 Authentication | No | No authentication surface changes. |
| V3 Session Management | No | No session lifecycle changes. |
| V4 Access Control | Yes, compiler visibility | Re-derive type export/import visibility and defining-module identity. |
| V5 Input Validation | Yes | Bound source labels, merged facts, raw-core facts and validator traversal. |
| V6 Cryptography | No new cryptography | Existing source/type digest remains identity/invalidation evidence, not authorization. |

Concrete threats are forged/colliding type facts, oversized product fact graphs, and projections that outlive the ByteView owner. Keep internal C storage separate from external FFI claims. [CITED: 40-CONTEXT.md D-03, D-07, D-12-D-13]

## Environment Availability

| Dependency | Observed availability | Use |
|---|---|---|
| Go | go1.24.0 darwin/arm64 | Existing compiler/test runner. [VERIFIED: go version command] |
| Clang | Apple Clang 21.0.0 at /usr/bin/clang | Existing native compiler path. [VERIFIED: clang --version command] |
| Strict C17 | Existing flags include “-std=c17”, “-Wall”, “-Wextra”, “-Werror”, “-pedantic” | Native tests. [VERIFIED: internal/compiler/native/native_phase29_test.go:29-43] |
| Sanitizer runtime | Not probed | Probe only if lowering changes memory safety. |
| Linux host | Not available in this research shell | Hosted Phase 42 evidence remains separate. [VERIFIED: AGENTS.md:44-45] |
| New packages | None proposed or installed | Standard-library/copy-local boundary. [VERIFIED: AGENTS.md:35-38; 40-CONTEXT.md D-16] |

## Assumptions Log

| # | Claim | Section | Risk if wrong |
|---|---|---|---|
| A1 | Use a next core schema, provisionally lang.core/2, preserving /0 and /1. | Representation | Wider reader/evidence updates than additive Schema1; compatibility inventory may change the choice. |
| A2 | Per-record 64 and aggregate 65,536 fact cells are suitable finite product budgets. | Budgets | Too small limits later consumers; too large costs validator memory/work. |
| A3 | Use separate product declaration facts and explicit construct/project facts. | Representation | Another encoding may be cheaper, but must preserve nominal identity and independent derivability. |
| A4 | Add successor source-inventory rows in both independent historical consumers. | Inventory | Existing ledger schemas may need narrow Phase 40 extensions. |
| A5 | Proposed 30/180-second test timeouts fit execution. | Validation | Native one-shot work may require measured adjustment during phase execution. |

## Open Questions for the Planner (RESOLVED)

**Planner resolutions — 2026-10-19:** These are decisions recorded from the existing plan set, not newly executed checks. The dated recommendations in the Assumptions Log remain research provenance; the resolutions below supersede A1's provisional /2 and refine A2's proposed budgets. Runtime, sanitizer and Linux results remain unestablished.

1. **Schema mechanics:** Enumerate current typed-core readers/projections before choosing /2 versus additive Schema1 vocabulary. Current validation admits /0 and /1 only and distinguishes linear bodies. [VERIFIED: internal/compiler/core/core.go:10-13; internal/compiler/corevalidate/corevalidate.go:340-440]
   **RESOLVED — 2026-10-19:** Plan 40-01's representation/compatibility contract selects additive lang.core/1 after the recorded reader census (core.Schema/Schema1, check.Program, corevalidate linear gates, evidence.Build/Validate/manifestID and reduce.dropOffpathForeignStage). Task 40-01-03 requires legacy /0 and /1 byte/schema/evidence/reduction compatibility, product /1 admission and product /0 refusal; Plan 40-02 inherits this choice for optional TypeImports. No /2 is introduced. A1 remains the original provisional recommendation, superseded by this plan choice per D-03/D-15/D-16.
2. **Counted product cells:** Confirm the combined count of declared fields plus constructor/projection references. Retain exact N/+1 controls at every untrusted boundary. [ASSUMED]
   **RESOLVED — 2026-10-19:** Plan 40-01's budget contract and Task 40-01-02 define 1..64 fields; 16,384 source cells per file (record headers, declared fields, constructor headers/entries and projection selectors); 65,536 merged source cells; and 65,536 raw cells counting declaration headers/fields, product TypeFacts, product-valued signature/call-result references, type-import facts, construct headers/entries and projections, including malformed/unreachable facts. Each independent peer preflights before clone/index/traversal and allows at most 4*C+16 work, capped at 262,160 charged visits. Task 40-02-02 owns merged/imported N/+1 controls; Task 40-01-02 owns source/type/raw/work N/+1 controls. Existing type-node, declaration and loader limits remain distinct. These explicit limits refine A2 per D-13/D-15; their tests are planned, not reported as run.
3. **Missing-field span anchor:** Follow Phase 34 recovery/span ownership at the actual AST node; do not assume a zero-width span. [CITED: 40-CONTEXT.md D-09]
   **RESOLVED — 2026-10-19:** Task 40-01-03 selects the nonempty constructor type-name token, stored explicitly in the AST, as the deterministic missing-field anchor; missing names follow declaration order. Its diagnostic controls retain Phase 34 recovery/span ownership, parse-error gating, rendering and semantic-identity rules. This implements D-08/D-09 without imposing a zero-width span; implementation and diagnostic execution remain pending.
4. **Host lanes:** Clang is present, but sanitizer availability and Linux execution remain unknown; do not report either as passed. [VERIFIED: shell probes; AGENTS.md:44-45]
   **RESOLVED — execution-time availability verification deferred, 2026-10-19:** Task 40-03-03 requires O0/O3/O3-LTO, physical cleanup and the focused ASan/UBSan faithful-plus-injected-control subjects. If a required Clang/LTO/sanitizer lane is unavailable, execution must retain its raw failure/classified-unavailable receipt and leave coverage pending; required skips cannot pass. Plan 40-04 inherits that policy for actual shared-source evidence. Final hosted Linux/two-host evidence remains owned by Phase 42 per D-13/D-16 and the phase boundary. No sanitizer or Linux execution result is claimed by this resolution.

## Sources

- .planning/phases/40-shared-scanstats-and-product-types/40-CONTEXT.md — locked decisions, source form, route, seed dispositions and three forward capability rows.
- .planning/REQUIREMENTS.md:27-49 — requirement wording and byte/file contract.
- .planning/ROADMAP.md:68-91,139-152 — goal, criteria, route gate, four-plan target and ceiling.
- AGENTS.md:35-47,80-130 — stack, source/evidence, portability, workflow and transition directives.
- .planning/STATE.md:1-19 — current Phase 40 planning state; treat older history below frontmatter as historical.
- .planning/config.json:22-50 — validation and security flags; user-edited config was preserved.
- .claude/skills/spike-findings-ai-lang/SKILL.md and its differential-verification-harness, interface-origins/abilities, evidence/trust and native-lowering/FFI references.
- internal/compiler syntax, AST, module, checker, core, ability, corevalidate, originvalidate, pathoracle, interpreter, cgen, surface, session, native and CLI source/test files cited above.
- examples/longest_line/longest_line.schway and examples/longest_line/lib/longest_line.schway — current source, inspection only.
- Existing Phase 39 tests and ledgers — regression/inventory patterns, not Phase 40 runtime evidence.
- Rust/Go/rustc/Clang primary-source analogies are already listed in locked context and were not repeated; Schway choices remain authoritative.

## Metadata

**Confidence breakdown:** Source ownership/refusals HIGH; plan decomposition MEDIUM; product caps/schema version LOW pending compatibility and count validation.

**Research date:** 2026-10-19
**Valid until:** 2026-11-18 for inspected source map; re-read source before implementation.

## Parent reconciliation — 2026-10-19

The researcher wrote its report before an interrupted handoff; on resumption it returned RESEARCH COMPLETE without further exploration. Parent removed duplicated context markup and corrected the word-count mutant consumer: a words-only defect need not change longest_line output. All numeric budgets and the provisional schema remain recommendations for planner review, not locked user decisions. Native command selectors must explicitly select both C17ByValueLowering and ProductNative roots rather than silently miss the cgen root. The report is source inspection; Go/Clang version probes only confirmed tool presence.
