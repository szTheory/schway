# Phase 41: Explicit file output and wc — Context

**Gathered:** 2026-10-20
**Status:** Ready for research and planning
**Inspection baseline:** `efdd912f` (documentation successor of the completed Phase40 source).
**Decision authority:** The user selected all relevant areas, explicitly asked
for specialist fan-out, primary-source research and adversarial synthesis,
and delegated adoption of coherent recommendations. Three typed advisors
completed; the stream and admission advisors completed one bounded adversarial
follow-up. Decisions below are agent selections under that delegation, not
answers fabricated for individual human questions. Persistent
`workflow.auto_advance` is true; the ephemeral chain flag is already false.

<domain>
## Phase Boundary

Deliver APP-18, APP-19, APP-20, DX-26 and DX-27: runnable byte-defined
`wc PATH` through a separately admitted `main(PathToken) -> Unit`, consuming
the same ordinary-source `scan(ByteView) -> ScanStats` as `longest_line`.
Its output is exactly `LINES WORDS BYTES\n`, without a filename. Preserve
the existing binding-specific 65,536-byte file cap, U64 file applications,
flat U64 product/type identity and the 65,536-byte application-output cap.
Final same-source hosted evidence belongs to Phase42. This discussion does
not implement or demonstrate the new route.
</domain>

<decisions>
## Implementation Decisions

### Runnable gain and source authority

- **D-01:** Keep the accepted byte contract: count LF bytes as lines; words
  are maximal runs outside bytes 9–13 and 32; count all raw bytes. NUL and
  non-ASCII bytes are ordinary non-whitespace bytes. Format three unsigned
  decimal values separated by one ASCII space and terminated by one LF.
  Empty input prints `0 0 0\n`. This is Schway's byte profile, without a
  POSIX/Unicode/locale compatibility claim.
- **D-02:** Both utilities import one actual scan module. Do not duplicate
  its loop, rescan per field, or put counting/formatting recognition into a
  host primitive. Arrange example roots/module resolution so a change to
  the shared implementation reaches both consumers; verify that join.
  The compiler must not recognize `wc`, `ScanStats`, metric names, or field
  order as privileged spellings.

### Closed Unit route and lifetime

- **D-03:** Admit a distinct finite semantic family: acquire one bounded
  file owner, obtain its view, make one unary ByteView call returning a
  checked flat all-U64 product, project the required U64 locals, discharge
  the owner, perform zero or more existing literal/U64/LF writes, and
  return Unit. No implicit Unit serialization or added newline. Entry
  loops/branches, extra foreign/scalar calls, post-release view reads,
  output before discharge and authority-bearing results remain refused.
  The helper's existing scalar loops and branches remain available.
  Research may refine mechanical syntax, without widening this family.
- **D-04:** Preserve generated release from the acquisition's declared
  destructor policy; do not invent a manual source-release requirement.
  Materialize and independently check the release after the last view
  use and before the first explicit output operation. Validate owner,
  view, product, projection and release provenance in checker, core,
  origin, path, interpreter and native consumers. Reuse existing bounds;
  charge new projection/write/call-closure traversal before work or clone
  allocation. A shared admission boolean is not independent validation.
- **D-05:** Audit the whole reachable pre-release helper closure for
  output and owner/resource operations. A correct-looking entry must not
  conceal writes or authority effects in `scan` or a helper. Do not add
  a general effect system. Preserve and disclose the inherited exception
  for designated abort-like checked defects before release: no general
  unwinder or guarantee of destructor execution on every terminal defect
  is introduced. Exactly-once discharge applies to successful acquisition
  followed by success and the admitted output failures after discharge;
  failed acquisition has no acquired owner. Add a named pre-release defect
  control so this limit cannot disappear behind a broad cleanup claim.

### Exact output and process policy

- **D-06:** Resolve APP-20 through the table below before enabling admission.
  It is the selected contract for the **new Unit file route**, not a claim
  about current implementation. Preserve historical U64 and Phase27
  behavior with explicit regression controls. Reuse existing exit classes
  and output primitives; no stream-error language type or retry API.

  | Condition | stdout | stderr, assuming stderr is writable | Public outcome | Owner |
  | --- | --- | --- | --- | --- |
  | Success | Exactly explicit writes; `wc` prints `LINES WORDS BYTES\n` | Empty | 0 | Acquired and discharged once before output |
  | File cap exceeded | Empty | `FileError.FileTooLarge\n` | 65 | No acquired owner escapes; adapter partial acquisition follows existing policy |
  | Missing/unreadable/disallowed file | Empty | `FileError.FileUnavailable\n` | 65 | No acquired owner |
  | Acquisition allocation failure | Empty | `FileError.AllocFailed\n` | 65 | Existing adapter failure cleanup |
  | Application-output cap crossing, healthy transport | Prior complete logical writes; crossing chunk is not accepted | `schway: application output limit exceeded\n` | 65 | Already discharged once |
  | Detected short/failed output write or final flush, including EPIPE when ignored | Externally accepted prefix, possibly empty or part of a logical write | `schway: unable to write application output\n` | Existing Operational 3 | Already discharged once |
  | Broken pipe with ordinary default Unix SIGPIPE disposition | Externally accepted prefix | No new application diagnostic | SIGPIPE; shell/public normalized status 141 | Already discharged once |

  A transport failure while flushing the cap row's accepted prefix takes
  precedence over the cap diagnosis. Native success requires checking the
  final flush. Never rollback stdout, retry already accepted bytes, or
  rerun source effects to obtain evidence. The exact byte length accepted
  by a failing OS stream is not portable; deterministic injected cases
  pin their own exact prefixes, while real pipe cases assert the prefix
  policy and outcome. No visibility-timing equivalence between interpreter
  buffering and C stdio is claimed.
- **D-07:** Preserve signal versus exit versus tool/capture outcomes as
  separate facts. Status141 above covers ordinary evidence-disabled public
  execution under the default signal disposition; inherited ignored
  SIGPIPE produces EPIPE and follows the detected-write row. Do not change
  process-wide signal disposition merely to manufacture parity. Existing
  evidence-enabled native execution can retain a raw child SIGPIPE while
  the wrapper reports a capture/tool failure (125); preserve and test this
  distinction, without claiming universal141 or verified capture. A Go
  failing writer alone does not exercise emitted C's `fwrite`/`fflush`.

  **D-07 amendment, 2026-10-20, approved by the user:** The preceding
  inheritance claim applies at the native process boundary. Direct native
  execution with SIGPIPE ignored reaches EPIPE/status3 and the exact
  transport diagnostic. The tested Go1.24 public CLI replaces the inherited
  disposition during startup; both tested launcher dispositions therefore
  produce native default SIGPIPE and normalized public141, without a new
  application diagnostic. Keep `ignored-public` as an explicit Go-boundary
  control with a positive launcher/disposition witness; do not remove or
  skip it. Preserve direct ignored-native and emitted-C fault evidence,
  physical release-before-output, and raw-signal/incomplete-capture/tool125
  distinctions. Add no production signal-preservation policy or process-wide
  disposition change. Phase42 checks these paths on macOS and Linux and
  records any host/runtime-specific difference explicitly. This supersedes
  only the original assumption of transparent ignored-SIGPIPE inheritance
  through the Go CLI. See `41-03-CHECKPOINT.md` for the retained failing
  probe, primary references and the user's approval.

### Independent evidence and usable feedback

- **D-08:** Independently authored literal answers cover each ASCII
  whitespace byte, adjacent separators, final word, CRLF, NUL,
  non-ASCII, empty and maximum-size input on both public engines. Reached
  wrong-whitespace, lost-final-word and swapped-output-field controls must
  fail. Reuse Phase40 scan answers as historical foundations; add integrated
  consumer checks instead of pretending engine agreement proves counting.
  A 65,536-byte input gives at most18 output bytes, so output-cap coverage
  needs a deliberate reduced-cap or other bounded admitted witness.
- **D-09:** Keep separate controls for forged Unit/type/projection/release
  facts, concealed transitive output/resource effects, early/double/missing
  release, post-release view use, implicit Unit/LF output, duplicated
  effects, cap boundaries, C write/flush failures, interpreter sink/transport
  failures and real subprocess broken pipes. Observe actual physical cleanup
  for successful acquisition and admitted output failures; event agreement
  alone is insufficient. Required native subjects must be reached, not
  silently skipped. Use exact named local selectors and independent expected
  inventories; full/race and final dual-host receipts stay in the existing
  hosted cost lane and Phase42. No broad local suite/capture-pressure run.
- **D-10:** Extend installed `schway surface --json` and locatable absent-form
  diagnostics to describe this precise Unit file route and refused neighbors.
  Retain the U64 route's decimal-plus-LF serializer. Short multiline examples
  should show the relevant declaration and a minimal accepted correction;
  name the offending form/field. Carry forward the actual Phase40 Glow80
  lesson without a general renderer rewrite. Temporary admission restrictions
  must read as compiler staging limits, not permanent language principles.
- **D-11:** Execute a tracked clean-checkout guide deterministically using
  existing guide-test patterns and ignored output locations. Show both
  utilities on both engines, exact output and file-error examples, byte
  semantics, cap, shared scan API and explicit-output/product restrictions.
  Derive outputs independently; never compute expected results with the
  same scan. Automate objective acceptance; human UAT is reserved for actual
  subjective feedback, without a fabricated readability/performance study.

### Allocation review and dependencies

- **D-12:** Retain the full approved two-utility outcome and provisionally
  keep four Phase41 plans plus two Phase42 plans: projected total13 =
  actual2 + actual5 + provisional4 + provisional2. This explicitly reviews
  the original12-plan ceiling; the extra Phase40 plan is justified by the
  real G-40-1 diagnostic UAT witness. The remaining four obligations are
  (1) outcome/admission contracts with a runnable tracer, (2) independent
  peer/refusal security closure, (3) integrated utility/failure/cleanup
  controls, and (4) installed discovery and executable guide closure.
  These are allocation responsibilities, not prescribed horizontal plans:
  the planner must keep vertical runnable gains, account for every safety
  obligation, and combine work if three complete plans suffice. Do not cut
  controls or defer `wc` merely to satisfy a number. Further growth requires
  another named consumer/safety review. Standard-library and copy-local
  implementation suffice; no new dependency, backend or planning framework.

### Agent Discretion

Choose file/module layout, test seams, deterministic fixture inventories,
mechanical matcher structure and short diagnostic wording during research
and planning. Resolve routine implementation details without another
interview. If an existing independent peer cannot express this contract,
surface the specific conflict before semantic widening; do not silently
broaden authority, alter legacy receipts or substitute an enabling-only phase.
</decisions>

<canonical_refs>
## Canonical References

Downstream agents must read the relevant sections before planning or implementation.

### Scope, current evidence and prior decisions

- `.planning/ROADMAP.md` — Phase41 success criteria and launch gate; Phase42 ownership.
- `.planning/REQUIREMENTS.md` — byte contract and APP-18/19/20, DX-26/27.
- `.planning/PROJECT.md` and `.planning/STATE.md` — project constraints and bounded local checks.
- `.planning/PRODUCT-ROADMAP.md` and `.planning/LANGUAGE-MATURITY.md` — current top amendments supersede historical present-tense snapshots below.
- `.planning/phases/40-shared-scanstats-and-product-types/40-CONTEXT.md` — flat product/type identity and route limits.
- `.planning/phases/40-shared-scanstats-and-product-types/40-CLOSEOUT.md` and `.planning/phases/40-shared-scanstats-and-product-types/40-TRANSITION.md` — actual completion, assisted UAT, allocation trigger, debt and evidence scopes.
- `.planning/phases/39-scalar-longest-line/39-CONTEXT.md` — byte/file boundary and independent answers.
- `.planning/research/M008/LANGUAGE.md` and `.planning/research/M008/QUALITY.md` — source appraisal, ownership/output obligations.

### Source witnesses and independent consumers

- `examples/longest_line/longest_line.schway`, `examples/longest_line/lib/scan.schway` and `examples/longest_line/file_bytes.bindings.json` — running predecessor, real shared scan and bounded adapter.
- `internal/compiler/check/check.go` — generated file release, owner admission and post-assembly route matcher.
- `internal/compiler/check/scalar.go` — existing write primitives and scalar helper admission.
- `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/originvalidate.go` and `internal/compiler/pathoracle/pathoracle.go` — independent closed-route consumers.
- `internal/compiler/interp/interp.go` — file serializer, bounded sink and abort-like live-resource exception.
- `internal/compiler/cgen/cgen.go` and `internal/compiler/cgen/cgen_program.go` — current conflated write failure helper, file lowering and abrupt defect exits.
- `internal/compiler/native/native_app.go` and `cmd/schway/main.go` — direct child streams, raw signal, wrapper/capture and interpreter transport outcomes.
- `internal/compiler/execution/execution.go` — application output ceiling.
- `internal/compiler/check/check_phase40_owner_route_internal_test.go`, `internal/compiler/pathoracle/pathoracle_phase40_product_test.go` and `internal/compiler/interp/interp_phase40_owner_controls_internal_test.go` — peer controls, including currently refused Unit neighbor.
- `internal/compiler/cgen/cgen_phase40_product_test.go`, `internal/compiler/native/native_phase40_product_test.go` and `cmd/schway/main_phase39_longest_line_test.go` — existing route/physical/public behavior anchors.
- `internal/compiler/cgen/cgen_phase31_filebytes_test.go` — exact ordered FileError table.
- `internal/compiler/interp/interp_phase27_output_test.go` and `internal/compiler/cgen/cgen_phase27_output_test.go` — existing output-cap completed-write policy; legacy behavior is preserved.
- `internal/compiler/surfacemanifest/manifest_phase40_product_test.go`, `cmd/schway/main_phase40_diagnostics_test.go`, `examples/crc32/README.md` and `cmd/schway/main_phase37_guide_test.go` — discovery, real diagnostic feedback and clean-checkout guide patterns.

### Seed review and primary documentation

- `.planning/seeds/SEED-261008-z1g-bounded-symbol-and-caller-query.md`, `.planning/seeds/SEED-261008-trz-consumer-triggered-failure-observability.md` and `.planning/seeds/SEED-261008-z1s-compare-contract-and-source-forms.md` — conditional triggers, retained dormant below.
- `.planning/sources/DASHBIT-AI-ERA.md` — existing local appraisal; no new framework follows.
- [Go io.Writer](https://pkg.go.dev/io@go1.24.0#Writer), [Go signal/SIGPIPE](https://pkg.go.dev/os/signal#hdr-SIGPIPE), [POSIX write](https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/write.html), [POSIX fwrite](https://pubs.opengroup.org/onlinepubs/9699919799.2018edition/functions/fwrite.html), and [POSIX wc](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/wc.html) — primary semantics consulted by the advisors. Some Open Group parent fetches returned403; the advisors' consultation and actual repository source remain distinct from executed checks. No external spec overrides the selected byte profile.
</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable assets

The running predecessor already imports `lib.scan`, which computes all four
metrics. Source omits a manual destructor call: the checker materializes
release from the acquisition policy. Existing write operations and scalar
Unit entries do not currently admit file-backed Unit. The file interpreter
always serializes its U64 return; its sink buffers output. Native writes
through C stdio; its current helper conflates cap overflow with short fwrite
and ignores final flush failure. These are source-inspected gaps, not newly
reproduced failures.

### Established patterns and integration

Independent owner-route predicates currently expect U64 and one projection.
Extend their semantic family without compiler recognition of utility names.
Inspect transitive helper effects, not only the top-level entry. Existing
surface, diagnostic and tracked-checkout guide controls can be extended
without a new test framework. A runner-level failing Go writer does not
prove C's write/flush failure handling. Retain raw process outcome separately
from evidence completeness and wrapper status.

No Phase41 SPEC, context, plan, checkpoint, blocking handoff, codebase map,
advisor profile or matching pending todo existed at entry. The three most
recent prior contexts (40,39,38) were consulted. No packaged spike/sketch
manifest added a new decision.
</code_context>

<specifics>
## Transition, Evidence and Priority

This discussion used source inspection, three advisor results, two bounded
adversarial follow-ups and primary documentation. No Go/native behavior
suite or hosted action was run. Phase39/40 results retain their source-bound
historical scopes; Phase40 remains completed with actual assisted approval.
No cold/warm latency or unassisted readability improvement is claimed.

| User-visible program | Current blocker | Smallest complete slice | Checker/guarantee changes | Evidence/debt | Owner / next action | Observation changing priority |
| --- | --- | --- | --- | --- | --- | --- |
| `wc PATH` sharing scan with `longest_line` | Unit file route and unresolved current writer/flush divergence | D-03 route and D-06 table with the actual second consumer | Independent admission, transitive effects, discharge before output, exact failure policy | APP-18/19/20, DX-26/27; Phase40 local scan/cleanup receipts; controls not yet executed | Phase41 research/planning, then runnable tracer | A peer cannot enforce the route, or a write/cleanup control contradicts D-06 |
| Both utilities with final same-source macOS/Linux evidence | Phase41 implementation and final audit/freeze | One complete accepted two-host set through existing gates | Inventory, source/fixture identity and copied-byte provenance; no new language law | EVD-18; historical M007/39/40 receipts; MOD-08 anonymous probe remains unclassified without invented credit | Phase42 evidence owner after Phase41 | Host disagreement, drift, missing required subject or actual classification for the probe |
| One named-tool bounded key=value checker | No named tool, finite schema or error policy | One concrete schema, bounded valid/invalid inputs and attributable errors | Only byte/control/error/cleanup facts the consumer needs | Existing parser/byte foundations; no consumer evidence yet | Future tool/schema owner before promotion | A concrete tool or direct JSON demand supplies a smaller useful consumer |

Retain all three seeds dormant. z1g: ordinary search and `QueryCommandFile`
sufficed to locate scan/writer/validator consumers; no measured accuracy or
cost gap. trz: current sink, runner, capture and physical observers explain
the writer mismatch; no unexplained failure justifies a new observer. z1s:
Phase40's constructor concern was explained and accepted; literal-constructor
polish has a language/checker owner, but no paired source-form experiment is
promoted. The local Dashbit appraisal supports the concrete second consumer
and independent guarantees, without changing requirement ownership.
</specifics>

<deferred>
## Deferred Ideas

Direct literal constructor polish; general expression-valued constructors;
arity-N; product parameters/carries; nested/resource products; output while
an owner is live; entry control flow/general effect system/unwinder; streaming;
strings/writable buffers/raw byte output; broader file authority; Unicode or
locale wc compatibility; package registry/standard namespace; separate
compilation/B1/DX-06/D-13-02b; generic observability/query/source databases;
JSON/schema parsing without a named consumer. Phase42 owns final hosted
evidence; a concrete remote checkpoint remains separately authorized.
</deferred>
