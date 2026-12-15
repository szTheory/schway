# Schway Language Maturity — Current Evidence

## Phase 42 hosted evidence — 2026-12-14

`longest_line` and `wc` now have hosted results on macOS arm64 and Ubuntu x86_64,
including the race detector, at one frozen source
([receipt](phases/42-final-source-evidence/42-RECEIPT.md)). Admission is
unchanged. The receipt lists what this does not establish.

## Phase 41 completion — 2026-12-14

Phase 41 is verified `passed` with one developer override on diagnostic quality;
see the dated amendment in [PRODUCT-ROADMAP.md](PRODUCT-ROADMAP.md). `wc` and
`longest_line` maturity is unchanged: locally verified on macOS arm64, with no
hosted, Linux or race result for M008. Admission is unchanged: a file-route
consumer's record type must be imported from a library module, while the
consumer function may be local.

## Phase 41 implementation and local closeout — 2026-10-20

`wc PATH` now runs through the public interpreter and native routes, sharing
one ordinary-source `lib.scan` with `longest_line`. Its finite file-backed
Unit entry releases its owner before explicit writes and emits only
`LINES WORDS BYTES\n`. The actual result type is `ScanStats`, with fields
`lines`, `words`, `bytes`, and `longest_line_bytes`. Four tracked `.schway`
paths now live under `examples/longest_line`; the older three-path census
is historical.

Fresh checks after the security and guide repairs passed all 12 fixed task
groups: 23 package receipts and 632 test/subtest executions across 10 packages.
The [closeout receipt](phases/41-explicit-file-output-and-wc/evidence/41-closeout-local-controls.json)
binds commands, literal subject inventories, current input hashes and raw-log
digests. Independent security review closes 17/17 threats; the initial
48-file code review's one warning is repaired and its three-file re-review
is clean. Canonical goal verification is the remaining Phase 41 closeout gate.

The user-approved D-07 amendment distinguishes direct native SIGPIPE from
the Go CLI's normal exit 141, including the inherited-ignored launcher case.
No production signal policy was added. Three concurrency backstops and two
prohibition flags remain explicitly unverified; local checks do not establish
arbitrary-interruption cleanup, transactional stdout, human readability,
latency distributions or final macOS/Linux evidence. Phase 42 owns the latter
same-source hosted/full/race evidence. The inherited pre-release abort-like
exception remains outside the cleanup guarantee.

The [Phase 41 transition](phases/41-explicit-file-output-and-wc/41-TRANSITION.md)
records the ranked next capabilities and seed dispositions. All three seeds
remain dormant. Actual allocation is 2+5+4 plans with two provisional Phase 42
plans, within the explicitly reviewed 13-plan envelope. The dated discussion
and earlier pending-capability paragraphs below retain their historical
scopes; this amendment supersedes their present-tense Unit/wc and next-action
claims. No new dependency, backend, general framework or remote action follows.

## Phase41 discussion and allocation review — 2026-10-20

The selected next slice remains `wc PATH` sharing `lib.scan` with
`longest_line`, through a finite Unit file route with generated owner
discharge before explicit output. The discussion resolved the intended
cap/transport/flush/SIGPIPE policy and identified the current engine mismatch;
these are selected contracts, not implemented or newly tested capability.
[41-CONTEXT.md](phases/41-explicit-file-output-and-wc/41-CONTEXT.md) captures
the exact table, independent controls, seed dispositions and the full
program/blocker/slice/guarantee/evidence/owner/priority table.

Allocation review retains the approved two-consumer outcome: actual2+5 plus
provisional4+2 projects13 plans. The extra Phase40 plan addressed real G-40-1
feedback; the remaining allocation names runnable and safety obligations.
Controls stay intact; planning may combine complete work. Next is Phase41
research/planning, then Phase42 final same-source evidence; the named-tool
checker remains conditional. All three seeds remain dormant. Existing
Phase39/40 and hosted receipts retain their source scopes; no behavior suite
or remote action ran during discussion. Earlier dated pending-acceptance
paragraphs below are historical and superseded by Phase40's completion.

## Phase40 completion — 2026-10-20

Phase40 is complete:5/5 plans,37/37 canonical truths,6 requirements and
actual user approval of the assisted diagnostic recheck. The original
reported issue stays historical and resolved. Two focused CLI roots passed
again during closeout; the17-root/160-event and106-root/908-event receipts
below retain their separate recorded scopes. No final hosted or latency
distribution claim follows.

Next is Phase41 wc with explicit Unit output, followed by Phase42 final
same-source utility evidence; a named-tool bounded checker remains
conditional. Direct U64 literal construction is future polish rather than
a permanent binding ceremony; it has not been implemented or added to
Phase40 scope. The next planner must review the remaining plan allocation
after the real UAT gap required a fifth Phase40 plan. See
[closeout](phases/40-shared-scanstats-and-product-types/40-CLOSEOUT.md) for
the capability table, seed dispositions and retained metadata warnings.

## Diagnostic feedback follow-up — 2026-10-20

Actual Phase40 UAT feedback led to narrowly scoped named-field and
constructor-local guidance, with short multiline CLI/Glow80 examples. Fresh
bounded verification passed17 package/root pairs and160 test/subtest events
with no failures/skips; source hashes and exact scope are in
[the diagnostic delta receipt](phases/40-shared-scanstats-and-product-types/evidence/diagnostic-g40-1-final-checks.json).
Independent delta review is clean after a Unicode display-bound correction;
security now accounts for19/19 closed threats. The106-root/908-event receipt
below is historical at its recorded source. Human wording recheck remains
pending, so Phase40 remains open. No language admission or next-capability
priority changed: Phase41 wc, Phase42 final same-source receipts, then a
conditional named-tool checker. Seed dispositions remain dormant as scoped
in40-TRANSITION.md.

## Verification update — 2026-10-20

Phase40 final local acceptance passed 106 package/root pairs and 908 test/subtest names across 13 packages, with no failures/skips, after independent security closure (17/17) and clean code re-review. The actual scanner exposed the missing scalar-loop/product-tail composition; adversarial review also required consumer-local admission, malformed-before-clone accounting and real traversal reservations. These are now implemented and tested, with scope and intermediate failures preserved in [40-QUALITY-FIX](phases/40-shared-scanstats-and-product-types/40-QUALITY-FIX.md) and the [final local receipt](phases/40-shared-scanstats-and-product-types/evidence/40-FINAL-LOCAL-ACCEPTANCE.json). The canonical result belongs to the Phase 40 verification report; final dual-host evidence remains Phase 42. Immediate next capability is Phase 41 `wc`; near-term is Phase 42 same-source evidence for both utilities; subsequent parser/tool work remains conditional on a named consumer.

**Current source review:** 2026-10-20. The three tracked
`examples/longest_line` sources are pinned by the exact predecessor/successor
rows in `testdata/phase40/new-fixture-ledger.json`. This snapshot supersedes
earlier present-tense frontier and next-action claims below. Plan40-04 now
provides bounded local evidence for the shared scan and running product-backed
utility. Final same-source Ubuntu/macOS receipts remain Phase42 work. Hosted
M007 receipts remain historical at their recorded freeze. Cold/warm performance
distributions and human readability remain unmeasured.

## Current demonstrated frontier — 2026-10-20

| Capability | Current source boundary | Evidence anchor / limit |
|---|---|---|
| Scalar computation | U64/Bool scalar loops, checked addition/remainder, comparisons, bitwise and literal shifts; unary local/imported helpers | `examples/sum_to_n.schway`, `examples/fizzbuzz.schway`, `examples/crc32/lib/crc32.schway`; `TestPhase36ScalarCallLoweringAndTypePairs`. Nonliteral shifts, recursion and authority-bearing loop carries stay refused |
| Byte source libraries | Read-only ByteView length/index in scalar loops; ordinary-source Adler-32, CRC-32, longest_line and shared `scan(ByteView) -> ScanStats`; local function/type imports | `TestPhase36NativeFileByteViewLoopHelpers`, `TestPhase37CRC32Consumers`, `TestPhase40SharedScanPublicTracer`, `TestPhase40ProductLiteralFields`. No package/standard namespace or separate compilation claim |
| Bounded file applications | Public interpreter/native routes admit specialized PathToken-to-U64 and PathToken-to-Unit routes; the Unit route takes one flat U64 product result, projects needed counters, releases the owner and explicitly writes | `TestPhase41WCPublicTracer`, `TestPhase41UnitFilePhysicalCleanup`, the six independent Unit consumer matrices and retained Phase39/40 roots; sample binding cap 65,536 bytes. General owner/scalar interleaving stays refused |
| Output | Bounded literal/U64/LF writes are admitted after owner release in the finite Unit file route; no implicit Unit text or LF. Legacy U64 file entries retain return serialization | `TestPhase41UnitFileApplicationOutputCap`, `TestPhase41GeneratedCWriteAndFlushFailures`, `TestPhase41UnitFilePublicOutcomes`; cap-accepted chunks and transport prefixes have distinct exact outcomes, with no transactional or arbitrary-interruption claim |
| Products and type imports | Flat nominal U64 records support complete local construction, explicit type/function imports, unary returns and named projection; nested/resource/non-U64 fields, product parameters/carries and external ABI claims stay refused | `TestPhase40ProductSyntaxAndBounds`, `TestPhase40ProductTypeImportIdentityAndMergedLimits`, independent raw/origin identity controls, and `TestPhase40ProductC17ByValueLowering` |
| Agent feedback | Source coordinates/snippets, bounded syntax recovery, explicit absent-form refusals and installed shared-scan/product/Unit surface discovery | `TestPhase41InstalledUnitSurface`, `TestPhase41UnitOwnerRouteSurface`, `TestPhase41UnitFileDiagnosticGuidance` and retained Phase40 roots; the installed route executes `schway surface --json` |
| Assurance and resource scope | Independent checker/core/origin/path consumers, interpreter/native execution, reached mutations, physical cleanup controls and source-bound receipts have distinct scopes | M007 run 39305431405/1 at 1058d299/D096 is historical. Event agreement alone does not establish pure values; model replay does not prove host I/O or physical cleanup |

The shared scan now returns all four byte-defined counters from one ordinary
source loop, and the running `longest_line` imports and projects that result
through the narrow owner route. Separate Unit output remains a distinct Phase41
capability. Phase40 does not claim Unicode/locale semantics, external layout,
general owner/scalar interleaving, product parameters or resource-bearing
products.

### Phase 39 execution frontier — 2026-10-19

The scalar longest_line utility now runs on both public engines without semantic
widening. Fresh bounded acceptance passed139 test/subtest names in18roots across
CLI/session/native; two further Phase36 baseline roots passed; no failure/skip/stderr.
The ten literal raw-byte vectors per engine, wrong-delimiter/final-suffix mutants,
cap/cap+1/error/privacy tuples and six physical cleanup subjects establish APP-15/16.
Independent standard review is clean across14files, L1 security closes7threats,
and validation covers6tasks without manual-only criteria. Raw logs and the three
ranked next capabilities are in [39-TRANSITION](phases/39-scalar-longest-line/39-TRANSITION.md).
Canonical goal verification passed10/10; Phase39 is complete. No full/race or two-host claim.
The first runtime authoring signal exposed a no-op assignment rejected by Clang;
retained scalar copies resolved it within existing syntax. Two added sources needed
four inventory consumers maintained; future consolidation requires a named repeated
cost without losing independent validation. Products/type imports and Unit file
entries remain refused; arity-N is still unnecessary for the approved consumers.

### Historical Phase 39 Plan 01 checkpoint — 2026-10-19

**Source inspection:** `examples/longest_line/lib/longest_line.schway` now owns
the LF-delimited raw-byte maximum scan, and the entry composes it through the
existing bounded FileBytes acquire/view/release route. The adapter, header and
binding manifest are exact copies of the established CRC binding. No compiler
semantics or file authority changed.

**Newly executed local evidence:** the focused Phase 39 tracer, literal matrix,
reached mutation, helper and binding identity roots passed. The public matrix
ran all 10 fixed vectors on both engines; faithful source passed before both
wrong-delimiter and dropped-final-suffix mutants ran on both engines and
returned values different from the independent `4` answer. The Phase 28 and
Phase 30 live-census/golden roots and `TestLanguageMaturityCountsAreCurrent`
passed with exactly the two new source paths admitted and the historical golden
unchanged. These results are limited to the named focused local checks; they
are not full-suite, race, hosted, security-review, or human-readability
evidence. Plan 02 still owns file-cap/error tuples and physical cleanup, so
APP-16 remains incomplete. The existing M007 receipt scope remains historical,
and cold/warm whole-loop latency remains unmeasured. This dated note supplements
the 2026-10-19 source-review snapshot; it does not reclassify that snapshot as a
new full review.

Whole-program source imports remain separate from B1/DX-06/D-13-02b contracts.
Streaming, JSON, network protocols, general strings/collections, concurrency
and package/version semantics still need named consumers and independent
bounded designs. [PRODUCT-ROADMAP](PRODUCT-ROADMAP.md#horizons) owns their rolling
order rather than treating design-wiki syntax as implemented capability.

Retain z1g/trz/z1s dormant at query/search, bounded capture/replay and
formatter/checked-source; this review found no measured navigation gap,
unexplained named failure or contested-form consumer. The old capture-read
allocation concern was addressed in Phase 33. M007 raw phase paths, receipt
bytes and historical reports remain unchanged.

### Historical assessment header — 2026-10-03

**Re-assessed:** 2026-10-03, against current source and Phase 26's passed
5/5 goal verification. The checked scalar sum is now runnable through the
public app route. Current focused and full hosted receipts pass on Ubuntu and
macOS; details and remaining refusals are below. Earlier phase amendments are
preserved as dated evidence, not substituted for current implementation checks.
Future direction lives in [PRODUCT-ROADMAP.md](PRODUCT-ROADMAP.md).

### Phase 26 completion amendment — 2026-10-03

**Source inspection:** `examples/sum_to_n.schway` now uses local mutable U64
state, `<`, checked `+`, `if/else`, and pre-tested `while`; its immutable scalar
copy emits distinct dynamic occurrences. Checker, core validator, and origin
validator derive scalar admission independently with deterministic 65,536-work
budgets. Ownership, resources, loans, loan-derived provenance, and unsupported
cyclic events remain refused. The path oracle remains acyclic; it is not used
as a scalar-loop proof. No new backend or dependency was added.

**Newly executed hosted evidence:** focused run
[37118144404](https://github.com/szTheory/schway/actions/runs/37118144404) and full
run [37118315516](https://github.com/szTheory/schway/actions/runs/37118315516)
passed on Ubuntu and macOS at source revision
`46bee44ad87891d8a8547b2489f029d0fe237899`. Public inputs 0/10/1,000 produce
exactly `0\n`/`55\n`/`500500\n`; 1,001 fails without stdout. Direct overflow
fails with exit 65 and exact `schway: U64 addition overflow\n` stderr. Each
engine is checked against literal expected answers, including reached
wrong-result and skipped-iteration controls. Repeated-copy ordinals, forged
sequences, independent analysis exhaustion/refusals, and evidence capacity
controls pass. Full/race suites and current evidence aggregates pass too.
Independent verification passes 5/5 roadmap truths; review is clean and all
12 declared security mitigations are closed at ASVS L1.

**Limits and provenance:** no local tests or native runs were performed for
Phase 26. Prior M004 receipts remain historical. The 35-pair validation corpus
receipt is from hosted run 37098702559; current semantic proof comes from the
later implementation-bound runs above. Cold/warm latency distributions were
not measured. Capture remains separate from independent verification, and the
event peer checks structural attribution rather than proving overflow operands.
Equality, remainder, fixed text, shared output limits, and the complete M005
cross-program evidence/documentation contract remain Phase 27-owned.

### Phase 27 progress amendment — 2026-10-03

**Source inspection:** `examples/fizzbuzz.schway` composes the Phase 26 scalar
loop with U64 equality/remainder and literal-only text writes. The checker,
core validator, and origin validator derive the remainder and write facts
independently. Constant zero divisors are refused; dynamic zero divisors fail
in the interpreter and native app. Both `fizzbuzz.schway` and
`sum_to_n.schway` use the shared 65,536-byte whole-write output bound. Resource,
loan, loan-derived, and unsupported cyclic event carries remain refused.

**Newly executed local evidence:** focused Plan 27-07/27-08 selectors passed
on macOS/arm64 at implementation commit `21fb123`, covering exact answer
matrices, reached arithmetic/remainder/iteration mutations, overflow and zero
controls, repeated event identity and order, output/evidence capacity, and the
public app CLI. Interpreter and native builds were exercised. These focused
checks are not full-suite or hosted Phase 27 receipts.

**Still open:** Plan 27-09 owns the native host driver, same-revision receipt
gate, and CI matrix wiring; Plan 27-10 owns the clean-checkout guide and actual
macOS/Linux hosted receipts. EVD-12 and DX-16 remain open until those artifacts
and hosted runs are complete. Phase 25/26 receipts remain historical.

### Phase 25 closeout amendment — 2026-10-01

**Source inspection:** the emitter admits only the integrated shared and
exclusive U64 read-copy helpers; the independent path and origin peers accept
the exact transfer chain. The emitted pointer manifest carries no unsupported
alias, `restrict`, `noalias`, capture, alignment, or ownership promise.
Mutation, forwarding, retention, callbacks, nonlocal exits, wider pointer
forms, and borrowed-value return bypasses remain refused. The hosted result
below closes EVD-10 without widening this implementation boundary.

2026-10-10 (Phase 28): `core.entry_ambiguous` is a source refusal that exits 2 on check, build, both run engines and app verify; functions `main` never calls are pruned after validation so such programs run (examples/phase28/unused_function.schway); app verify source refusals exit 2 with the refusing code and still write the fail report, while capacity-exhausted cases stay unsupported with exit 3; core and origin refusals exit 2 on every command; one exit-code table in internal/compiler/exitcode, published in the README; app verify schema lang.app-verification/2 carries an outcome digest for capacity-exhausted cases; focused local tests (28-01..07), hosted CI not yet run.

2026-10-11 (Phase 29): source inspection and newly executed focused local checks (29-00..29-12); hosted CI run 38186068052 at 906d648 (macOS and Linux, including `go test -race` and the strict spike 008 step) passes; the 65,536-byte cap is kept, measured through the real fixture owner on both hosts in strict mode (spike 008 VALIDATED, plan 29-12; Stage A in 29-00-GATE-VERDICT.md was a gate-only proxy). A `ByteView {drop}` parameter is admitted on scalar loop functions that carry only U64 and Bool state; `byte_len` and `byte_at` have one meaning across check, corevalidate, originvalidate, pathoracle, the interpreter and C17 emission, with unsigned widening (`0x80` reads 128, `0xFF` reads 255). The bounds check is never elided: an out-of-bounds read exits 65 with stderr exactly `schway: byte index out of bounds` and empty stdout in the interpreter and native at -O0, -O3 and -O3 with LTO (examples/phase29/byte_index_oob.schway). `adler32(bytes: ByteView) -> U64` is pinned on both engines (empty 1, one 0x00 byte 65537, `a` 6422626, `Wikipedia` 300286872, 4,096 x 0x00 268435457, 5,552 x 0xFF 4052720524). Defined meaning (APP-10): Adler-32 follows RFC 1950 with modulus 65521 reduced on every byte (no deferred NMAX batching) and combined as b * 65536 + a via sixteen checked self-additions. Fixture bytes reach the program through a test-only fixture owner: the native gain is `schway build examples/phase29/adler32_fixture.schway --manifest examples/phase29/fixture_bytes.bindings.json --output ART` then `schway app run ART -- N`, the interpreter gain is `interp.RunWithFixtureBytes`; `schway run --engine=*` is unchanged. D-22 scope: releasing the owner before the last use of a view is refused by `check.release_while_view_live`, `core.release_while_view_live` and `pathoracle.release_while_view_live`; an owner move while a foreign-borrow view is live is refused only by generic or closed-shape matchers, not a loan law. Sanitizer evidence (examples/phase29/README.md) ran on darwin/arm64 with AddressSanitizer: adapter acquire/release, ten Adler-32 vectors and the out-of-bounds control each ran with no report; LeakSanitizer does not exist on darwin so no leak detection ran there (`detect_leaks=0`), and no Linux sanitizer lane exists yet (the hosted Linux run executes the plain and -race suites, not ASan); no lane is recorded PARTIAL for an unavailable AddressSanitizer. Known gaps: the formatter mis-formats scalar `var` statement bodies (pre-existing, not fixed), check's fixed point has no operand-type law for byte ops (source-level refusal exists), pathoracle refuses every cyclic CFG identically, and phase28 manifest rows for adler32_fixture.schway still show `native.build_failed` because that walker builds without a manifest.

2026-10-12 (Phase 32.1): `schway run` on an entry that cannot be bound from the command line (a parameterised `main`, engine interpreter or native) is a usage refusal `tool.run_input_required` (exit 64), not an operational failure; a `ByteView` `main` is refused at `check`; interpreter and native agree on non-bounds defects with a live fixture owner; the module-aware set is named once in `check.ModuleAwareRoutes()` (check, run, build, app verify, debug-map) and every other route reads a single file by design, so `explain` and `query` report the `module.imports_not_loaded` refusal as a passing lookup (exit 0) while the remaining single-file routes exit 2; the usage text lists every dispatched route including `stats` and `build --manifest`. Focused local tests (32.1-02..07); hosted CI not yet run for this phase.

**Newly executed checks:** `go test -count=1 ./...`, `go vet ./...`,
`go build ./...`, and `go test -race -count=1 ./...` passed locally on
macOS/arm64. The focused native contract tests and
`sh scripts/verify-phase25.sh` passed with Go 1.24.0 and Apple Clang 21.0.0 at
source revision `f00cdf8` with a modified working tree. Baseline `-O0`,
optimized `-O2`, and ASan+UBSan runs returned 65/66 and preserved the typed
0x43 failure before either helper. Reached wrong-result controls, distinct
conflict/escape controls, and pointer manifests passed. Across the three
lanes, cold Go-cache min/median/max was 2.44/2.72/2.73s and warm-cache
min/median/max was 0.27/0.43/0.53s. These are local checks, not hosted
receipts. The script reported every Linux family/lane row incomplete, so
EVD-10 remains open until hosted macOS and Linux runs report every family and
applicable lane.
**Historical receipts:** Phase 24 run 36856048690 and Phase 23 run 36707529870
remain scoped to their recorded source revisions and do not prove Phase 25
pointer behavior.

### Phase 25 security-audit amendment — 2026-10-02

**Source inspection:** at code revision `b19446f`, the command gate consults
`corevalidate`, then `originvalidate`, then `pathoracle`. The path oracle now
independently derives straight-line loan ancestry, last uses, access-family
conflicts, and terminal borrowed-result escapes from checked operations and
place/type facts, ignoring empty or forged `LoanEndpoints`. Its existing CFG
endpoint routine remains unchanged in scope. Origin problems identify the
function and return operation structurally; command diagnostics project those
facts to the actual result and borrow source tokens. The wire schema remains
`lang.diagnostic/0`, and the escape refusal has no repair suggestion.

2026-10-10 (Phase 27.1): schway build and schway app verify now apply the origin peer after corevalidate through the shared application admission helper, in the same order as schway check (CheckCommandFile: checker, corevalidate, origin peer); the interpreter application route is API-only; source inspection plus focused local tests (27.1-01); hosted run 38066884218 at e6ec151 failed on session meta-tests (fixed in 7936dac, no behavior change); hosted run 38068888687 at 7936dac passed on macOS and Linux with fresh receipts passing the pinned gate; see 27.1-HOST-EVIDENCE.md.

2026-10-10 (Phase 27.2): branch-free scalar bodies (let, var, mixed, pure copy, pure constant, Unit write-only) are admitted again end to end; producer-side fix in the checker scalar builder and cgen; validators unchanged; focused local tests (27.2-01, 27.2-02); hosted run 38080236918 at 112eaf7 green on macOS and Linux, see 27.2-HOST-EVIDENCE.md.

2026-10-10 (Phase 27.3): app verify of loop programs now names event-capacity exhaustion per case (native.event_capacity_exhausted, reported unsupported) instead of aborting the whole set; sum_to_n verifies n <= 14 through app verify; loop-free conformance C and all application C byte-identical; the Phase 27 guide writes outputs under ignored .schway/phase27; validators unchanged; focused local tests (27.3-01..03); hosted two-host run 38091738463 at d7ffbcd succeeded (workflow_dispatch), see 27.3-HOST-EVIDENCE.md.

**Newly executed checks:** the exact task commands passed locally with the Go
cache redirected to `/private/tmp/schway-gocache`. Named controls include
`TestPhase25PointerPathLiveOverlap`,
`TestPhase25PointerPathBorrowedResultEscape`,
`TestPhase25IndependentPeerMutations`,
`TestPhase25CheckCommandPeerGate`, `TestPhase25CheckCommandPeerObservation`,
`TestPhase25EscapeDiagnosticSourceAttribution`,
`TestPhase25EscapeDiagnosticFunctionIdentity`, and
`TestPhase25FamilyConflict`. They cover endpoint-claim mutations, separate
core/origin/path peer verdicts, command refusal, both escape access families,
exact primary/cause bytes, stable diagnostic identity, and no unsafe repairs.
Corevalidate's escape verdict is its non-callable signature fact;
originvalidate and pathoracle each return their own direct refusal. These are
Go unit controls, not native host evidence.

**Historical receipts:** the macOS/arm64 Phase 25 native lanes remain at
revision `f00cdf8`, and the earlier Phase 23/24 hosted runs remain scoped to
their own source revisions. This follow-up ran no native evidence script or
hosted workflow. Linux rows were incomplete; hosted macOS/Linux family-by-
lane receipts were still required, so EVD-10 stayed open at the time of that
follow-up. The three ranked next capabilities and their user witnesses,
blockers, slices, checker changes, evidence/debt, owners, and reprioritization
observations are unchanged.

### Phase 25 hosted-evidence closeout amendment — 2026-10-02

**Newly executed hosted checks:** GitHub Actions run `36971855722` tested
branch head `421b5b94eb867e940a207dfd64d7971dc8198172` at PR merge revision
`a90c27c5b432ef6fc59fbafaa68b50a1374ae138`. Its `checks` and `current evidence
aggregate` jobs passed on both native hosts. Checks included vet, build, full
Go tests, and race tests; the aggregate included the Phase 25 evidence script.
Linux ran Go `linux/amd64`, target `x86_64-pc-linux-gnu`, Ubuntu Clang 18.1.3;
macOS ran Go `darwin/arm64`, target `arm64-apple-darwin25.6.0`, Apple Clang 21.
Foreign, shared, and exclusive each passed baseline `-O0`, optimized `-O2`,
and ASan+UBSan on both hosts: all 18 host/family/lane rows passed, each with
expected/actual 65/66 and typed `0x43` use failure before helper calls. Cold
min/median/max was 9.350/9.540/9.980s (Linux) and 12.470/12.670/12.930s
(macOS); warm was 0.390/0.490/0.550s and 0.820/1.400/2.130s respectively.
Single-host script logs mark only the other host absent in that invocation;
the paired native aggregate supplies its independently run rows.

**Provenance boundary:** this hosted receipt is distinct from source
inspection, the local macOS Go/native checks at earlier revisions, and
historical Phase 23/24 receipts. It closes EVD-10 and establishes the current
Phase 25 matrix. It does not broaden the exact utility-chain admission or its
refusals: mutation, forwarding, retention, callbacks, nonlocal exits, wider
pointer shapes, and unsupported alias/alignment/capture/ownership attributes
remain unclaimed. The 2026-10-02 security assessment remains SECURED, ASVS L1,
15/15 mitigations closed, with zero open threats.

The next ranked capabilities are Phase 26 scalar computation (`sum_to_n`, then
FizzBuzz), one bounded checksum consumer with only the byte operations and
module imports it needs, and a bounded JSON configuration consumer only after a
real tool needs one. Each candidate requires its smallest complete slice,
checker/guarantee changes, evidence/debt, owner/next action, and a
reprioritization observation, as detailed below.

For each candidate, the smallest complete slice, checker changes, evidence,
owner/next action, and reprioritize observation determine whether its ranking
should change.

### M005 kickoff — 2026-10-02

The user accepted M005 Practical Computation: run bounded `sum_to_n`, then
FizzBuzz through ordinary Schway source. Kickoff source inspection confirms
`check.cfg_back_edge` still refuses cyclic CFGs in
`internal/compiler/check/check.go`; `examples/checksum.schway` remains a
provisional refused loop witness pinned by `TestPhase20ChecksumFrontier`
in `internal/compiler/session/session_phase20_test.go`. U64 support remains
limited to constants; arithmetic is absent. No project tests or native
evidence were run for this planning transition. Phase 26 now owns the smallest
runnable scalar computation slice. Preserve the resource/loan back-edge refusal
until fixed-point analysis and independent controls justify widening it.

The next recommendations remain: (1) complete M005 practical computation;
(2) after a named consumer, admit the minimum byte operations and local module
boundary for a bounded checksum; (3) admit a bounded JSON configuration reader
only when a real Schway tool needs it. Keep this order unless a named user
program shows that another smaller, safe runnable slice has greater value.

### Phase 26 discussion amendment — 2026-10-02

The user adopted the Phase 26 specialist recommendations: mutable local
`U64`/`Bool` scalar state, pre-tested `while`, `if/else` blocks, and only `<`
for the sum witness. U64 addition is checked; overflow maps to a program-level
application failure with bounded stderr and no stdout, rather than a
source-catchable typed error. Equality and remainder stay with Phase 27. These
are planning decisions, not implemented capability or new execution evidence.
Source inspection still finds `check.cfg_back_edge` in
`internal/compiler/check/check.go`, `TestBackEdgeRejected` in
`internal/compiler/check/check_test.go`, and the refused checksum frontier in
`TestPhase20ChecksumFrontier`. No project checks were run for this discussion;
M004 hosted receipts remain historical and do not prove M005 semantics.

### Phase 24 closeout amendment — 2026-10-01

Source inspection confirms that `examples/phase24/transfer.schway` and
`error.schway` admit the bounded file-byte owner through a helper return and a
later typed-error path. The acquisition-derived peers distinguish repeated
dynamic activations; the C emitter and native app tests exercise cleanup; an
independent physical observer checks actual allocation/use/free and five
reached destructor controls. Hosted CI 36856048690 passes the Phase 24 focused
aggregate and full/race suites on Linux/x86_64 and Darwin/arm64. This is newly
executed hosted evidence at `ed94ef7972b25deb85ab90fafbf3403dc31629f5`, not a
local test receipt. Model replay still does not claim physical cleanup or host
IO. Both shared and exclusive by-pointer bodies remain refused by native
emission.

### Documentation-gate amendment — 2026-09-27

Source inspection found the existing Phase 22 README covers its build, run,
manifest, evidence, replay, trust, and closure boundaries but lacked an explicit
same-run event-evidence command. The focused `TestPhase22READMEContract` and
named CLI checks passed on this macOS host after adding that example; no CI run
or Linux execution is claimed here. These are newly executed documentation and
CLI checks, distinct from the earlier Phase 22 verifier receipt. The regenerated
report at `2026-09-27T23:05:37Z` passes with 17/17 truths and the objective README
contract UAT. The contract test does not establish subjective readability.
This dated note records the earlier Phase 22 documentation gate; the current
thresholds below reflect the later Phase 23 closeout.

## Earlier capability inventory — read with dated amendments

M006 final hosted receipts: reopened 2026-10-13 (historical codedigest b9253457705a224a0580d74896e8e5bd3821446a1d467626b7d611ca0d1c4b5c)

The hosted receipts cover the M006 programs (checksum, adler_low, the adler32 library demo, the Phase 29 Adler-32 fixture and out-of-bounds control) plus sum_to_n and FizzBuzz (N2 closed). Receipt rows are default-build only; the optimization matrix is bound by the same run's go test lanes. Receipts were re-taken after Phase 32.1 at the 32.1 freeze; run 38315799626 is kept as historical; any later code change reopens them.

Amended 2026-10-13: Hosted run 38335175306 (headSha 9f8f878f) receipts were bound to codedigest b9253457705a224a0580d74896e8e5bd3821446a1d467626b7d611ca0d1c4b5c and are now historical; Phase 33 code changes reopened them. Phase 33 binds no hosted receipt. M006 receipts are historical; current hosted evidence resumes in Phase 38.

| Capability | Observed boundary | Source / evidence anchor |
|---|---|---|
| Source → checked core → interpreter/native C17 | A working compiler exists; Go 1.24/Clang remain the development path | `cmd/schway/main.go`, `internal/compiler/session/session.go` |
| Retained native application build/run | `schway app build` creates a retained artifact from an admitted source and closed local-C manifest; `schway app run` accepts bounded U64 input, launches once, and preserves ordinary streams/outcomes | `cmd/schway/main.go`, `session.go`, `internal/compiler/native/native_app.go`; Phase 22 `TestPhase22IdentityApplicationBuildAndRunCLI`, `TestPhase22RunApplicationPreservesStreamsAndProcessOutcomes` |
| Separate application evidence | Capture is a distinct report with disabled/incomplete/complete/capacity states and never claims verification; explicit `app verify` replays isolated inputs against independent expected answers | `native_app.go`, `main.go`; `TestPhase22EvidenceDisabledCompleteAndStreamIsolation`, `TestPhase22AppVerifyIndependentIdentityCases`, `TestPhase22AppVerifyModelOnlyOutcomes` |
| Live local foreign allocation | A public file-byte path admits only exact acquire/use/release contracts; Schway holds the acquired byte until local release, and an independent physical observer plus negative controls prove malloc → use → matching free → exit | `examples/phase23/file_byte.schway`, `examples/phase23/adapter.c`, `internal/compiler/cgen/cgen_program.go`, `internal/compiler/native/phase23_observer_test.go`, `scripts/verify-phase23.sh`; the focused script passed in hosted Ubuntu/macOS evidence aggregates at `f991298b`; local macOS/Linux-container receipts at `c50430d` are historical |
| Bounded transfer and typed-error cleanup | The Phase 23 file-byte owner can move through the Phase 24 helper/return path; repeated calls retain distinct identities and the `0x43` typed-error path releases C,B,A exactly once | `examples/phase24/transfer.schway`, `examples/phase24/error.schway`, `internal/compiler/session/session_phase24_model_test.go`, `internal/compiler/native/phase24_observer_test.go`, `scripts/verify-phase24.sh`; hosted CI 36856048690 passes at `ed94ef79` on Linux/x86_64 and Darwin/arm64 |
| Bounded shared/exclusive pointer successors | The integrated utility calls separate shared and exclusive U64 read-copy helpers; independent straight-line validation rejects incompatible overlap and borrowed-result escape, and command escape diagnostics name the result and borrow origin; only plain pointer shapes are emitted | `examples/phase24/transfer.schway`, `internal/compiler/cgen/cgen_program.go`, `TestPhase25PointerPathLiveOverlap`, `TestPhase25PointerPathBorrowedResultEscape`, `TestPhase25IndependentPeerMutations`, and session source-attribution tests; local Go controls and hosted run 36971855722 (18/18 native rows) pass |
| Local modules (whole-program composition) | An entry imports named functions from other `.schway` files under its own directory; the loader resolves each file through one closed route (no search path; `..`, absolute paths and symlinks refused), merges the loaded modules into one program, and the merged program is checked, interpreted and emitted together. Imported functions carry their module in identity, in `unit=` diagnostics and in native C names. *Added 2026-10-12 (Phase 30).* Not separate compilation; not B1/DX-06. *Amended 2026-10-12 (Phase 31, MOD-06):* build identity, the receipt and the evidence report carry a sorted `modules` list (path and sha256 of every loaded module file) whenever the program imports, and a program with no import is byte-identical to before | `examples/checksum/adler32.schway`, `examples/checksum/adler32_cli.schway`, `TestPhase30AdlerModuleAppCLI`, `TestPhase30AdlerModuleInterpreter`, `TestPhase30LibraryIsSingleCopy`, `TestPhase30CheckMergedProgram`, `TestPhase30ImportCycles`, `TestPhase30SameBareNameTwoModules`, `examples/checksum/adler_low.schway`, `TestPhase31ModuleDigests`, `TestPhase31SingleCopyAndDualFlip`; hosted CI not yet run for Phase 30 or Phase 31 |
| Bounded file checksum and second consumer | `checksum` reads one file of at most 65,536 bytes through a copy-local file adapter and prints its Adler-32 (Wikipedia gives 300286872); `adler_low` imports the same single library and prints the low 16 bits (920). Files over the limit, missing, directory, FIFO, `/dev/null` and unreadable paths are refused with `FileError.FileTooLarge`, `FileError.FileUnavailable` or `FileError.AllocFailed`, exit 65 (`AppInputRefused`), empty stdout and no path in stderr. The shape is a third owner shape (FileBytes) accepted independently by check, corevalidate, originvalidate, pathoracle and cgen. *Added 2026-10-12 (Phase 31).* Whole-program composition only; hosted CI not yet run for Phase 31 | `examples/checksum/checksum.schway`, `examples/checksum/adler_low.schway`, `TestPhase31ChecksumPublicRoute`, `TestPhase31AdlerLowPublicRoute`, `TestPhase31CaseMatrix`, `TestPhase31ReleaseExactlyOnce`, `TestPhase31BoundedReadMutants`, `TestPhase31Controls`, `TestPhase31ControlInventory`, `TestPhase31OracleRows`; hosted CI not yet run for Phase 31 |
| Calls between Schway functions | Multi-function programs run; call-graph cycles remain refused | Phase 11 archive; `testdata/phase07/call_basic.schway`; `session.RunInterpreter` / native path |
| Returns independent of parameter type | Admitted through the production pipeline | Phase 17 archive and `session_phase17_test.go` |
| Computed `Result` matches and payload returns | Admitted; this is not unrestricted statement control flow | `session_phase18_payload_test.go`, Phase 18 archive |
| U64 arithmetic and scalar computation | Constants, checked addition, `<`, `==`, `%`, Bool branches, mutable U64/Bool state, and pre-tested scalar loops run; constant zero remainder is refused and dynamic zero fails with a checked app outcome | `examples/sum_to_n.schway`, `examples/fizzbuzz.schway`, `check/scalar.go`, `TestPhase26ExactSumMatrix`, `TestPhase27EqualityRemainder`, `TestPhase27StaticZero`, `TestPhase27DynamicZero` |
| Fixed text and bounded application output | Literal-only text writes combine with U64 decimal/LF writes; a 65,536-byte shared whole-write ceiling fails closed while evidence capacity stays separate | `internal/compiler/execution/execution.go`, `interp_phase27_output_test.go`, `cgen_phase27_output_test.go`, `TestPhase27OutputEvidenceSeparation`, `TestPhase27OutputEvidenceExactLimit` |
| Bounded scalar CFG and repeated events | Three independent analyses admit scalar state with deterministic bounds; repeated copies have per-invocation/site occurrence identity | `check/scalar.go`, `corevalidate`, `originvalidate`, `TestPhase26AnalysisExhaustion`, `TestPhase26PeerOccurrenceOrder`, `TestPhase26SourceRepeatedCopyEvidence`; authority-bearing carries remain refused |
| Ownership/borrow checking | Affine ownership, interprocedural loans, independent core/origin validation, bounded path oracle | `check`, `corevalidate`, `originvalidate`, `pathoracle` |
| Evidence | Interpreter/native comparison, mutation controls, manifests, scoped optimizer/sanitizer lanes, structured diagnostics/repair | Phase 14–20 records; each claim retains its scope/grade |
| Phase 21 | Completed contract and emitter-retirement work, six plans, seven UAT cases | `milestones/M004-phases/21-native-emission-ownership-and-resource-discharge-m004/` |

Calls became executable in Phase 11. U64 constants landed in Phase 19. Older
claims that calls only check or that Byte is the only scalar are superseded.
The available compiler is not a general application runtime yet.

## Earlier refusal inventory — read with the current frontier above

| Missing or constrained | Practical consequence | Current evidence |
|---|---|---|
| General caller input and IO | The app route currently accepts one bounded U64 token; it does not provide general file, byte-string, or network IO | `cmd/schway/main.go:runApplicationRun`, Phase 22 CLI tests |
| Legacy differential run route | `schway run --engine=native` remains a conformance harness with synthesized inputs and O0/O3 comparison; effectful application code must use `schway app run` | `session.go:runNative`, `cmd/schway/main.go` |
| Schway foreign operations and pointer parameters | Phases 23–24 admit only the exact file-byte acquire/use/release and bounded transfer/error shapes. Phase 25 admits shared/exclusive U64 read-copy helpers only in its exact utility chain; other foreign-call shapes and broader pointer bodies remain structurally refused | `internal/compiler/cgen/cgen_program.go`, `TestPhase23OperationContract`, `TestPhase25ExclusivePointerRefusal`, `TestPhase25PointerPathLiveOverlap`, `TestPhase25PointerPathBorrowedResultEscape`, `TestPhase25EscapeDiagnosticSourceAttribution`, and peer mutation controls; hosted run 36971855722 passes all 18 family/host/lane rows |
| Host build closure | Known source/header/compiler/target inputs are identity-bound, but the SDK/linker/runtime closure is incomplete; app artifacts are not cacheable | `native/bindings.go`, `examples/phase22/BINDINGS.md`, Phase 22 build receipts |
| Schway-owned physical cleanup | A bounded owner stays live through helper use and is released exactly once on normal and typed-error paths; general cleanup shapes, fallible destructors, and nonlocal exits remain unadmitted. The C adapter owns file descriptors and frees partial buffers on acquisition failures | `examples/phase24/error.schway`, `examples/phase24/README.md`, `internal/compiler/native/phase24_observer_test.go`, `scripts/verify-phase24.sh`; hosted CI 36856048690 |
| Bounded M005 applications | `sum_to_n` and exact FizzBuzz run from ordinary source with checked equality/remainder, literal writes, and bounded output; general strings and byte/file IO remain unavailable | `examples/sum_to_n.schway`, `examples/fizzbuzz.schway`, Phase 26/27 focused controls; Phase 27's actual hosted macOS/Linux receipts and clean-checkout guide remain open |
| Resource/loan loop carries and cyclic path enumeration | Scalar-loop admission does not authorize ownership, resources, loans, or loan-derived provenance across back edges; the path oracle remains acyclic | Phase 26 category/peer mutation controls and `TestCompositionCycleGuardFailsClosed` |
| General strings, arrays, collections, reusable library packages | Ordinary JSON/HTTP libraries are not yet writable. Phase 30 local modules (whole-program composition) let one entry import functions from sibling files; there is no package or version story, no imported data or foreign declarations, no separate compilation; since Phase 31 loaded modules are hashed in build identity and evidence | current syntax/checker frontier; design wiki is prospective; `examples/checksum/README.md` |
| Recursion and broader resource control | Call cycles, nonlocal exits, cancellation, general fallible cleanup and escaped pointers require further contracts | callgraph and current foreign refusal boundaries |
| Entry selection | Entry is `main` first, then a unique in-degree-zero root, then a strictly larger closure; a genuinely ambiguous entry is refused with `core.entry_ambiguous` (exit 2) on check, build, run and app verify, and uncalled functions no longer block a run (`examples/phase28/unused_function.schway`) | `TestUnreachableFunctionProgramRuns`, `TestExitClassesUniformAcrossSurfaces`, `TestAppVerifySourceRefusalExitsInvalid` |

Phase 23 adds the first public foreign-C file-byte path. Its three exact
operation contracts acquire a byte allocation from a file, keep the local
owner live through use, and discharge it before returning. An independent
observer witnesses physical allocation, use, the matching free, and no
outstanding pointer; reached negative controls reject omitted, premature,
duplicate, and wrong-resource destruction. Acquisition tests include partial
allocation and injected close failures. The refreshed verification report
passes 5/5 truths; hosted run 36707529870 supplied passing Ubuntu and macOS
focused aggregates at `f991298b`. Earlier focused macOS and Linux-container
receipts after the close-failure fix remain historical evidence. No local
suite was rerun for the refresh. Phase 24 extends the same resource through a
bounded helper and caller, distinct dynamic activations, and a real typed error
after successful acquisitions. Its independent physical observer proves
post-transfer use, C,B,A destruction, zero outstanding pointers, and five
reached physical controls; hosted run 36856048690 passed focused receipts in
25s on Linux/x86_64 and 22s on Darwin/arm64, plus both full/race suites and
evidence aggregates. Model-only replay continues to report
`actual_host_io=false` and `physical_cleanup=false`. These checks establish the
bounded Phase 24 contract; they do not admit general cleanup or broader pointer
mutation, forwarding, retention, or escape shapes.

`examples/checksum.schway` was retired on 2026-10-12; see the PROJECT.md Phase 32
amendment. `wiki/example-tour.md` remains design exploration, not a supported
language specification.

## Corpus and guard census

Corpus: **173 `.schway` programs, 5,752 lines total** (~33 lines average,
193-line maximum). These counts match the current machine-checked tree; the
corpus predominantly contains focused semantic fixtures, not applications.

A non-test AST census finds **19 `len(Functions) != 1` guards across 6 files in 1 packages** (70 including tests):

| Package | Guards | Notable sites |
|---|---|---|
| `session` | 19 | Bounded historical verification/reducer lanes; inspect each site's purpose rather than inferring that public multi-function run is refused |

`internal/compiler/session/self_describing_docs_test.go` independently derives
these numbers with Go's parser. The count describes a syntactic predicate; it
cannot determine public capability. The model-only foreign-outcome interpreter
now carries acquisition-derived owner identity across the helper return into
the caller; historical single-function evidence lanes and multi-function
production execution still coexist. The reducer also supports multi-function
seeds; its `<= 1` and `== 1` shortcuts are outside this census.

Re-verify (approximate only — Go AST evidence is authoritative):
`rg 'len\([^)]*Functions\) != 1' internal cmd`.

Machine check: `GOCACHE=/tmp/ai-lang-verification-gocache go test ./internal/compiler/session -run '^(TestLanguageMaturityCountsAreCurrent|TestSelfDescribingDocsGuardIsNotInert)$' -count=1`.

## Next useful capabilities — 2026-10-20

1. **Finish final evidence for `longest_line PATH` over shared `ScanStats`.**
   The local slice is implemented and its actual interpreter/native source,
   metrics, mutations, owner cleanup and Phase39 current-source regressions
   pass. The remaining blocker is EVD-18's final same-source Ubuntu/macOS
   receipts plus the still-flagged MOD-08 unclassified probe. The smallest next
   action is Phase42's exact-source evidence/receipt closure; no additional scan
   feature is needed. Checker guarantees already include one byte loop, all
   four bound counters, direct type/function import, named projection and
   release-after-last-read. Owner: Phase42 evidence maintainer. Reprioritize if
   a host differs, an input digest changes, or the probe receives a concrete
   predicate.
2. **Add full byte-defined `wc PATH`.** The blocker is a file-backed Unit entry
   and the exact write-error/partial-output/cleanup law, not scan availability.
   Phase41's smallest complete slice reuses `lib.scan`, projects lines/words/
   bytes and emits exactly `LINES WORDS BYTES\n` after owner release. Checker
   changes must independently admit Unit owner output and preserve acquisition
   errors, output bounds and exactly-once cleanup on every admitted path.
   Evidence/debt: APP-18/19/20, DX-26/27 and EVD-18; Phase40 supplies metric,
   whitespace, native and physical-cleanup controls, while write failure and
   executable-guide checks remain open. Owner: Phase41 file/output contract
   owner. Reprioritize if a write failure forces a different partial-output
   contract or output bounds make the slice incomplete.
3. **Consider one named-tool bounded `key=value` checker.** No current consumer,
   schema, duplicate/unknown/missing-key policy or error contract exists. The
   smallest slice is one concrete tool and finite byte-bounded schema with
   independently specified valid/invalid inputs and explicit cleanup/error
   outcomes. Checker additions should cover only that schema's byte/index/
   control facts; no general JSON or parser-completeness claim follows.
   Evidence/debt: current bounded parsing and ownership are foundations only;
   no M008 checker evidence exists. Owner: future named tool/schema owner
   through normal requirements planning. Reprioritize when a concrete config
   consumer demonstrates a gap, or when direct JSON demand removes the need
   for an intermediate format.

The [active roadmap](ROADMAP.md) names owners and
four phase gates; the [product roadmap's current three recommendations](PRODUCT-ROADMAP.md#current-three-recommendations)
names each program, blocker, smallest slice, checker obligations, evidence/debt,
owner and observation changing its priority. Twelve plans is an unvalidated
review ceiling, never a safety waiver. Measure actual author/check/run/repair
friction as these sources are written; cold/warm latency remains unmeasured.
No completeness percentage or new backend follows from this forecast.

<details>
<summary>Historical thresholds from M005 planning, superseded above</summary>

1. **Finish Phase 27's exact FizzBuzz and cross-host evidence.** User-visible
   programs: ordinary `fizzbuzz.schway` and `sum_to_n.schway` produce exact
   bounded output. Current blocker: actual macOS and Linux native receipts at
   the same final revision, plus the linked clean-checkout guide. Smallest
   complete slice: implement the 27-09 host driver, receipt gate, and existing
   CI matrix wiring; then complete 27-10's guide and collect the actual hosted
   artifacts. Checker/guarantee changes: require two distinct hosts, matching
   source/fixture hashes, declared inputs, and successful jobs; unavailable or
   stale evidence stays open. The language checks already enforce static-zero
   refusal, dynamic checked failure, the shared output ceiling, and resource/
   loan loop refusals. Evidence/debt: Phase 26 U64-01/FLOW-01/FLOW-02/APP-07
   and Phase 27's focused local answer, mutation, output, and CLI checks are
   current; EVD-12 and DX-16 remain open. Owner/next action: execute Plans
   27-09 and 27-10; historical Phase 25/26 receipts do not count. Reprioritize
   by reacquiring both hosts if code, compiler, fixture, or CI inputs change
   after the claimed SHA, or leave EVD-12 open if either host is unavailable.
2. **Build a bounded byte utility and reusable local module boundary.**
   User-visible program: a `checksum` command reads a size-limited file and
   computes one specified checksum with exact success/error results. Current
   blocker: byte views, lengths/indexing, required checksum operations, and
   local modules are absent; scalar loops now exist, but resource/loan carries
   remain refused. Smallest complete slice: name one consumer and algorithm,
   specify empty/maximum/truncated behavior, then admit only its byte operations
   and an import used by a second consumer. Checker/guarantee changes: bounds,
   initialization, necessary scalar operators, borrow lifetime around iteration,
   cleanup on errors, and module visibility. Evidence/debt: Phase 24 RES-06
   cleanup, Phase 25 pointer controls, Phase 26 exact-loop and refusal tests,
   plus new byte-boundary and wrong-result controls; the provisional checksum
   fixture is still a refusal witness. Owner/next action: post-M005 consumer
   selection. Reprioritize if a real file tool needs a smaller byte API first.
3. **Enable one bounded JSON configuration consumer when a real need is named.**
   User-visible program: validate a size-limited config against one fixed schema,
   with exact success and typed-error results. Current blocker: byte indexing,
   aggregates, a bounded parser stack, and reusable modules remain unavailable;
   scalar loops alone do not supply them. Smallest complete slice: choose a
   consuming tool, define schema and byte/depth limits, and implement only its
   parser forms with failure cleanup. Checker/guarantee changes: bounds and
   initialization, parser-state ownership, borrow lifetime during iteration,
   and owned-buffer cleanup on every error. Evidence/debt: Phase 24 RES-06,
   Phase 26 scalar/refusal controls, and consumer-specific malformed, truncated,
   oversized, depth, and schema cases with independent answers. Assign new
   requirement/evidence IDs at kickoff; make no general JSON completeness claim.
   Owner/next action: post-M005 planning after a named Schway tool needs JSON.
   Reprioritize if another format or a smaller bounded representation serves
   the actual consumer.

M005 has delivered `sum_to_n`; reuse its checked scalar computation for
FizzBuzz. Equality/remainder, fixed text, shared output limits, and the complete
cross-program evidence/documentation contract remain Phase 27 work. Keep
resource/loan back-edge refusals until a named consumer and independent safety
evidence justify a wider contract.

</details>

Do not assign percentages to assurance or language completeness: neither has
a stable denominator. Report runnable witnesses, known refusals, observed
feedback cost, and next dependencies. D-12-43's wrong-slot mutation became
constructible in Phase 18; its historical unconstructibility was not a reason
to wait for arithmetic or aggregates.

## Phase 30 transition amendment

**2026-10-12.** Phase 30 added local modules as whole-program composition: the
loader merges an entry and its imports into one program that is checked and
emitted as a unit. The refusal frontier is the `module.*` code family (for
example `module.not_found`, `module.path_mismatch`, `module.import_cycle`,
`module.not_exported`, `module.escape`, `module.symlink` and the cap codes),
and a refusal inside an imported file reports `unit=<module>` with a span in
that file. The runnable gain is the Phase 29 Adler-32 program with the library
in `examples/checksum/adler32.schway`, imported rather than copied.

Explicit non-claims: modules are not separate compilation, add no per-module
interface artifacts, do not close B1/DX-06, and are not hashed in build
identity or evidence until Phase 31 (MOD-06). Hosted CI for Phase 30 has not
run. Full check: [30-TRANSITION-CHECK.md](phases/30-local-modules/30-TRANSITION-CHECK.md).

## Phase 31 transition amendment

**2026-10-12.** Phase 31 added a bounded file checksum (`checksum`, limit 65,536
bytes, outcomes `FileTooLarge`, `FileUnavailable`, `AllocFailed` all exiting 65),
a second consumer (`adler_low`) importing the one `adler32` library, and module
hashing: build identity, the receipt and the evidence report carry sorted
`modules` rows when a program imports. The runnable gain is in
`examples/checksum/README.md`. Explicit non-claims: modules remain whole-program
composition, not separate compilation, and do not close B1/DX-06; the
`examples/checksum.schway` frontier was retired on 2026-10-12 (see the PROJECT.md
Phase 32 amendment); the M006 receipts and the guide belong to Phase 32; hosted
CI for Phase 31 has not run. Full check:
[31-TRANSITION-CHECK.md](phases/31-bounded-file-checksum-and-second-consumer/31-TRANSITION-CHECK.md).

## Refresh triggers

**2026-10-08 source-review amendment.** The [Dashbit AI-era source appraisal](sources/DASHBIT-AI-ERA.md) and relevant
[dormant seeds](seeds/) are conditional research inputs, not capability
receipts. At existing planning transitions, compare a triggered seed with a
named consumer, present source witness, and refusal boundary; record a scoped
disposition in the active planning artifact. No recurring article study or
background scheduler is implied.

Refresh after a capability lands, a refusal changes, a milestone closes, or a
selected user program exposes an incorrect claim. At each planning transition,
review the current three recommendations in PRODUCT-ROADMAP and connect changed
syntax/core operations to the necessary checker/evidence obligations. Keep
historical receipts scoped to their revision, host, compiler, and exercised
paths. AGENTS.md specifies this agent-executed review; no background automation
is implied.

## Phase 33 transition amendment — 2026-10-13

Phase 33 implements bounded capture ingestion, owner/reason-scoped interpreter defects, generic freeze/receipt gates, and grounded carried-debt dispositions. Focused current checks and reached mutants are recorded in its five summaries; the review follow-up refuses malformed control lists. Phase 33 binds no hosted receipt. M006 receipts are historical; current hosted evidence resumes in Phase 38.

The current three capabilities are: agent diagnostics plus `schway surface --json` (Phase 34), bitwise/literal-shift/hex computation for CRC-32 (Phase 35), and scalar helper calls used by the CRC-32 module (Phase 36; integrated consumer Phase 37). Their named programs, blockers, smallest slices, checker obligations, evidence owners and reprioritization observations are in [33-TRANSITION-CHECK.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-TRANSITION-CHECK.md). Earlier recommendation sections remain historical; this dated amendment owns the current order.

All three conditional seeds remain dormant. The capture-allocation concern in the Dashbit source appraisal is resolved by `readApplicationCapture`, `TestPhase33CaptureReadBounded`, and the reached unbounded-read mutant. Current source search, capture, observers and replay supplied the diagnosis; no broader query, observability or source-form experiment is promoted.

## Phase 34 transition amendment — 2026-10-13

This evidence update distinguishes current source inspection and focused local execution from historical M006 receipts. It records the present runnable diagnostic and source-free discovery behavior, then retains Phase 35 and Phase 36/37 as planned capability ownership. Captured source may locate a diagnostic for presentation; build identity stays byte-based and repair remains authorized only by its exact byte edit. Human readability and end-to-end latency have not been measured.

| Program | Status | Blocker | Smallest complete slice | Checker/guarantee | Evidence/debt | Owner/next action | Reprioritization observation |
|---|---|---|---|---|---|---|---|
| Broken CRC/word-counter check and schway surface --json | implemented | None remaining for this bounded diagnostic and discovery slice | Keep the runnable broken-program check and source-free public surface discovery usable from one checkout; preserve refusal behavior when source is unavailable | Captured source supplies diagnostic locations; byte identity remains unchanged and repair authority remains the exact byte span and replacement, with cross-unit edits declined | DX-20; `internal/compiler/session/session_phase34_routes_test.go#TestPhase34SourceRoutePresentation`; `internal/compiler/session/session_phase34_surface_test.go#TestPhase34SurfaceManifestWitnesses`; `internal/compiler/session/session_phase34_prechange_test.go#TestPhase34PreChangeCProgramGolden`; `internal/compiler/session/session.go#BuildApplicationCommandFile`; `cmd/schway/main.go#runSurface` | Phase 34 | Reconsider if an admitted source route loses its snapshot or an independent cause changes the diagnostic contract |
| CRC-32 operator expression x ^ (y << 3) & 0xFF and Adler b << 16 | planned | bitwise operators and shifts are absent | Add literal shifts and independent vectors for the named bitwise forms | Prove literal operands, range bounds, and safe shift width before emission; retain refusal for dynamic shifts | BIT-01; EVD-17; CRC-32 independent vectors | Phase 35 | Reprioritize if a named consumer needs dynamic shift or different bounds first |
| Imported crc_step scalar helper inside a loop | planned | scalar helper calls are absent | Add an arity-one imported helper and one file consumer with an independent answer | Require arity-1, acyclic call structure, and result-defect behavior across checker and execution peers | CALL-01; APP-13; MOD-07; independent imported-helper result and defect cases | Phase 36; file integration in Phase 37 | Reprioritize if a second consumer or arity-N call is required |

| Seed | Disposition | Current source witness | Named consumer | Trigger/reason | Next action |
|---|---|---|---|---|---|
| z1g | retain dormant | `internal/compiler/session/session_phase6_query.go#QueryCommandFile`; `internal/compiler/session/session_phase6_explain.go#ExplainCommandFile` | crc_step declaration and all direct call occurrences | measured named query gap | Let this seed remain dormant until a named reviewer task shows a measured gap in current query plus ordinary search; then scope one source-unit query |
| trz | retain dormant | `internal/compiler/native/native_app.go#readApplicationCapture`; `internal/compiler/native/native_phase33_capture_test.go#TestPhase33CaptureReadBounded`; `internal/compiler/session/session_app_verify.go#VerifyApplicationCasesFile` | one named checksum/file utility failure | failure unexplained by current capture, observers, and replay | The old allocation concern is historical and was resolved in Phase 33 by the bounded read and reached unbounded-read mutant; remain dormant until a named failure remains unexplained |
| z1s | retain dormant | `internal/compiler/syntax/format.go#Format` | CRC/word-counter canonical source review | named canonical-source or contract dispute | Let this seed remain dormant until a named consumer or reviewer identifies a concrete canonical-source or contract dispute |

| Kind | Status | Evidence/claim |
|---|---|---|
| Source inspection | inspected | Read `internal/compiler/session/session.go`, `cmd/schway-repair/repair.go`, `.planning/PRODUCT-ROADMAP.md`, `.planning/LANGUAGE-MATURITY.md`, the three named seeds, and the Dashbit source appraisal; source inspection does not establish execution behavior |
| Focused execution | passed | Newly executed focused selectors: `TestPhase34SourceRoutePresentation`, `TestPhase34DiagnosticRouteInventory`, `TestPhase34RepairJSONCompatibility`, `TestPhase34CompatibilityDeltaLedger`, `TestPhase34PreChangeCProgramGolden`, `TestPhase34PreChangeCGoldenIsNotInert`, `TestPhase34BoolNameBaseline`, `TestPhase34IdentityBaseline`, `TestPhase34SurfaceManifestWitnesses`, `TestPhase16PublicEmitterConsumerInventory`, `TestPhase321RunInputRequiredCLI`, `TestPhase272AcceptedCorpusByteIdentity`, `TestPhase273ConformanceCorpusByteIdentity`, `TestPhase28PrunedEmitMatchesGolden`, and `TestEmittedCExitLiteralsMatchTable`; Phase 34 document controls are checked against the committed amendment |
| Historical M006 receipts | historical | M006 receipt records remain historical evidence scoped to their original revision and hosts |
| Phase 38 hosted binding | pending | Phase 38; not yet bound |
| Human readability | unmeasured | No human review; readability remains unmeasured |
| Whole-loop latency | unmeasured | No cold/warm whole-loop distributions; end-to-end latency remains unmeasured |

## Phase 34 completion review — 2026-10-13

The source-review follow-up corrected manifest route applicability and aggregate outer-body binding scope. The newly executed TestPhase34SurfaceLimitConsumers, TestPhase34InterfaceLimitWitnesses and TestPhase34LinearBindingLimitScope provide finite consumer, executable interface-threshold and direct AST-guard evidence; see the [review-fix record](phases/34-agent-diagnostics-floor-and-surface-manifest/34-REVIEW-FIX.md). Parser/checker admission and enforcement are unchanged. The next three runnable capabilities and retained dormant-seed dispositions are now recorded in [34-TRANSITION-CHECK.md](phases/34-agent-diagnostics-floor-and-surface-manifest/34-TRANSITION-CHECK.md): Phase 35 bitwise/CRC expressions, Phase 36 imported scalar helpers, and Phase 37 file CRC, second-consumer reuse and CLI interpreter parity. Final hosted binding remains Phase 38; human readability and whole-loop latency remain unmeasured.

## Phase 35 discussion review — 2026-10-13

At the pre-feature source inspection, hex is partially implemented rather than absent: generic number tokens retain spelling, lexer accepts `0x`/`0X`, scalar conversion accepts both, and legacy linear conversion recognizes only lowercase `0x`. Unprefixed `010` also has different current values by checker route; Phase 35 preserves that behavior as named debt instead of normalizing it. Bitwise operators, literal shifts and scalar grouping are still absent at this discussion baseline. No feature behavior tests were run here.

The [Phase 35 context](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-CONTEXT.md) separates source literal admission, independently checked IR immediate semantics, static value transfers, engine literal results and causal event validation. `executionpeer.Validate` currently checks observed causal structure, not numeric replay; no broader guarantee is claimed. The three runnable successors and z1g/trz/z1s dormant dispositions remain scoped there. Phase 38 owns hosted final evidence; human readability and whole-loop latency are unmeasured.

## Phase 35 maturity transition amendment — 2026-10-14

Source inspection at `83c01058` confirms the real Adler consumer now uses the
bounded `b << 16` form with its final addition intact. Fresh local runs passed
the checksum and `adler_low` answer tables on both engines and reached a copied
wrong-shift control. The source-free operator guide is tied to current manifest
contracts; the public conformance observation `outcome.value == 264` remains
distinct from the U64 application output `264\n`, and the alternate grouping
returns 8 on both engines. These receipts establish only the named local paths.
They do not close phase-wide verification, security/code review, Phase 38 hosted
binding, human readability, or whole-loop cold/warm performance.

| User-visible program | Current blocker/status | Smallest complete slice | Checker/guarantee changes | Evidence/debt | Owner or next action | Observation that changes priority |
|---|---|---|---|---|---|---|
| Grouped bitwise example and imported Adler checksum consumers | Implemented and locally witnessed; phase closeout and independent review remain pending | `x ^ (y << 3) & 0xFF` with alternate-grouping control, plus one-line Adler shift through `checksum` and `adler_low` | U64 operators, literal shift bounds, low-64-bit/logical shift behavior, expression-depth guard, and unchanged Adler answers/cleanup | BIT-01..04, D-07/D-18/D-20, EVD-17; fresh `TestPhase35ExistingAdlerAnswers`, `TestPhase35AdlerWrongShiftControl`, `TestPhase35OperatorDocumentation`, `TestPhase35PublicDocumentValues`, public 264/8 and application 264 newline selectors | Finish plan evidence; parent verifier, security audit, and code review own phase acceptance; Phase 38 owns hosted binding | A named consumer needs dynamic shifts or a different bound |
| Imported `crc_step` helper in a checksum loop | Planned Phase 36; scalar-expression helper calls and independent import/call defect evidence are absent | One arity-one acyclic imported U64/Bool helper and a call from the loop consumer | Check import identity, call arity, argument/result types, acyclicity, and independently mutated call/result behavior | CALL-01/02 and Phase 36 helper call/defect evidence; integrated consumer belongs to Phase 37 | Phase 36 owner; then Phase 37 consumer | A named consumer requires arity-N or another call shape |
| File CRC-32, second importer, and interpreter CLI use | Planned Phase 37; helper and file-input CLI route are absent | Bounded ISO-HDLC CRC-32 file program, second importer, public interpreter CLI parity, and guide | Preserve bounded file handling and module composition; check independent vectors, failures, mutation, and second-consumer behavior | APP-13/14, MOD-07, DX-24; CRC vectors and wrong-result/file failure controls | Phase 37 owner; Phase 38 binds hosted evidence | A real file consumer needs a different bounded input or failure contract |

The conditional seeds z1g, trz, and z1s remain dormant. z1g's current query
witness is `internal/compiler/session/session_phase6_query.go#QueryCommandFile`;
there is no measured navigation gap for the `crc_step` consumer. trz's witnesses
are bounded application capture (`readApplicationCapture` and
`TestPhase33CaptureReadBounded`) plus application verification; no unexplained
checksum failure exists, and the older allocation concern was resolved in
Phase 33. z1s's witness is `internal/compiler/syntax/format.go#Format`; no
canonical-source dispute is named. Revisit each only on its named trigger.
The Dashbit source appraisal remains contextual and supplies no evidence for a
generic database, telemetry, or source-query expansion.

Current execution receipts were produced locally on macOS/arm64 with Go
1.24.0 and Apple Clang 21.0.1 from checkout revision `26380801`. Historical
Phase 35-07 evidence remains scoped to revision `64dfec6f`: 33 fixture rows ran
at O0/O3/O3-LTO, and all 16 shift rows ran UBSan. It is not a fresh current
receipt. Phase 38 hosted evidence is pending; readability and complete
generate/verify/run/observe/repair cold/warm distributions remain unmeasured.

## Phase 35 closeout transition review — 2026-10-14

The implementation and independent repair work now support the bitwise/Adler slice. Phase acceptance is owned by [35-VERIFICATION.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-VERIFICATION.md), rather than the earlier implementation-only pending notes. The [transition check](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-TRANSITION-CHECK.md) records current source witnesses, the 94-name regression refresh, the target-freshness repair, 26 admission mutation controls and all evidence boundaries.

The next three scoped capabilities are: Phase 36 imported `crc_step` calls in a loop; Phase 37 bounded file CRC-32 with a second importer and interpreter CLI parity; Phase 38 reproducible two-host checksum/CRC receipts. The linked transition table names each program, blocker, smallest slice, checker obligations, evidence/debt, owner and priority-changing observation. All three conditional seeds remain dormant on their named source witnesses. Historical M006 receipts remain historical; final hosted binding, human readability and whole-loop cold/warm distributions remain pending or unmeasured.

Phase 35 final acceptance update (2026-10-14): canonical verification now passes 38/38 unique truths; all 33 vectors and 16 UBSan shift rows were freshly rerun locally, together with 15 arithmetic and 26 admission mutation controls. The earlier implementation-only pending notes remain historical. Security/review are closed; final two-host receipts remain Phase 38-owned.

## Phase 36 discussion transition — 2026-10-14

Source inspection for the [Phase 36 context](phases/36-scalar-helper-calls/36-CONTEXT.md)
distinguishes existing general direct-call machinery from missing scalar call
expressions and Bool signatures. U64/Bool scalar helper results will be
initialized but value-unknown to independent static analyses. Existing
InvocationSegment.Ordinal supports unique repeated activations without a new
wire field, but current producers/peer hard-code zero and repeated-call/event
capacity support still needs implementation. These are scoped obligations,
not demonstrated new capability.

An exclusively U64/Bool callee cannot read bytes. CALL-01's bounds row therefore
retains the existing owning-wrapper/ByteView callee regression and separately
checks a bounds fault while computing a new helper argument. The causal peer
receives no scalar values; numerical argument/result/defect claims require
independent engine answers. See the dated requirements clarification and
36-CONTEXT D-18. No Go/native behavior check ran during discussion.

The context's transition table records the next three capabilities: imported
helper in a loop (36), file CRC/second consumer/public interpreter CLI and guide
(37), final two-host revision binding after audit (38). Each has a named user
program, blocker, complete slice, guarantee/evidence owner and reprioritization
observation. All three conditional seeds remain dormant on named witnesses;
Phase 33 resolved the historical capture-allocation concern. Hosted receipts
remain historical/pending as previously labelled. Human readability and whole
feedback-loop cold/warm distributions remain unmeasured.

## Phase 36 completion — 2026-10-15

Scalar helper composition now has a runnable local/importer witness and bounded fresh evidence for source lowering, independent raw call contracts, engine values, causal attribution, ByteView bounds, capture outcomes, and the source-free surface manifest. The [Phase 36 acceptance receipt](.planning/phases/36-scalar-helper-calls/36-ACCEPTANCE-EVIDENCE.md) records the exact owner commands and logs. This is implementation and focused-check evidence; CALL-01/CALL-02 remain unclassified/unresolved, the descriptorless prohibitions remain unverified, and independent phase/security/review gates remain open. Human readability and full-loop cold/warm performance remain unmeasured.

Source inspection: The independent call transfers and refusal boundaries are in `internal/compiler/check/scalar.go`, `internal/compiler/corevalidate/corevalidate.go`, `internal/compiler/originvalidate/originvalidate.go`, and `internal/compiler/pathoracle/pathoracle.go`; repeated values and call ancestry live in `internal/compiler/interp/interp.go` and `internal/compiler/executionpeer/executionpeer.go`; the runnable local/importer programs are `examples/helper_calls/crc_step.schway` and `examples/helper_calls/importer.schway`.

New focused checks: The current amended final owner capture at full HEAD `979357388171339005fd6dbd65aa760810ae9384` freshly records the named claims in the linked acceptance receipt, including `internal/compiler/session/session_phase36_calls_test.go#TestPhase36ByteViewCallerArgumentBoundary`, `internal/compiler/session/session_phase36_calls_test.go#TestPhase36NativeByteViewCallerArgumentBoundary`, `internal/compiler/session/session_phase36_surface_test.go#TestPhase36SurfaceManifestCallWitnesses`, and the corrected emitter census. It passed 45/45 roots across 12 owner groups; actual logs are linked from the receipt. The prior-phase regression evidence remains a separate 80-root/13-command capture at source/test revision `b51043c6566f793893c8c4e143493e7ec3af5bcd` ([36-REGRESSION.md](phases/36-scalar-helper-calls/36-REGRESSION.md)); source files are unchanged from that revision through the current capture, so it was not rerun. The final 52-file code review has zero open dispositions at `97935738` ([review report](phases/36-scalar-helper-calls/36-REVIEW.md), [disposition](phases/36-scalar-helper-calls/36-REVIEW-DISPOSITION.md)). Earlier captures and the prior security record remain bound to their recorded revisions.

Historical receipts: Historical only; not fresh Phase 36 evidence. [Phase 35 verification](.planning/phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-VERIFICATION.md) passed on 2026-10-14 for its recorded source revision and host.

| Phase | Program | Blocker | Smallest slice | Guarantee/evidence | Owner/next action | Priority changes if |
|---|---|---|---|---|---|---|
| Phase 36 | Repeated `crc_step` helper calls through a local module, an importer, and a public application route | The implementation slice is present; phase verifier, security and code review are pending, and requirement edges have no SPEC classification | Finish independent acceptance of the bounded arity-one U64/Bool composition already implemented | Source lowering, independent raw/origin call contracts, interpreter/native values and defects, causal-only attribution, both bounds obligations, capture outcome, manifest census, and frozen C have separate receipt rows | Phase 36 verifier/security/review owners close their gates; keep CALL requirements pending until then | A named program requires another argument authority or call shape, or the exact independent answer/mutant evidence disagrees |
| Phase 37 | Bounded file CRC-32, second importer, interpreter CLI, and guide | No integrated file consumer, second importer, or interpreter file route is available yet | Use the current helper in one complete bounded file program and a second module consumer, with CLI parity and a runnable guide | Add literal independent CRC vectors, file-boundary/failure controls, module-identity checks, and reached wrong-result mutations across the applicable engines | Phase 37 owner plans and executes the complete consumer after Phase 36 audit handoff | A named file task needs a different size limit, input route, or error contract |
| Phase 38 | Final checksum/CRC evidence on Ubuntu and macOS | No final M007 hosted receipt is bound to the audited source revision | Run the agreed bounded acceptance on both hosts after preceding audits and bind exact logs to the same source and fixture revision | Require fresh non-skipped roots, consistent independent answers, and preserved app outcome on each host; do not transfer Phase 35 historical results | Phase 38 owner records hosted evidence after verifier/security/review handoff | Any host mismatch, revision drift, or platform-specific outcome changes the guarantee |

| Seed | Disposition | Source witness | Trigger observation | Next action |
|---|---|---|---|---|
| z1g | retain dormant | `internal/compiler/session/session_phase6_query.go#QueryCommandFile` and ordinary source search | The helper name and callsites are findable; no named task has measured an accuracy or material-cost gap | Keep dormant until a reviewer records a concrete lookup gap, then test one source-unit query |
| trz | retain dormant | `internal/compiler/native/native_app.go#readApplicationCapture`; `internal/compiler/session/session_app_verify.go#VerifyApplicationCasesFile` | The current bounded capture and replay explain the observed cases; Phase 33 resolved the old allocation concern, and no new unexplained failure is named | Keep dormant until one named program failure remains unexplained by current capture, observers, debug map, and replay |
| z1s | retain dormant | `internal/compiler/syntax/format.go#Format` | No named consumer or reviewer disputes a concrete source form or contract | Keep dormant until a real dispute exists, then compare paired forms against the same independent obligations |

## Phase 36 post-verification transition — 2026-10-15

This amendment supersedes the pending-gate statements in the earlier Phase 36
implementation snapshot. All eight plans and CALL-01/CALL-02 are complete.
The independent goal verifier passed 32/32 must-haves; the two previously
descriptorless prohibitions now have real producer-backed RED/clean/default
proof. The 52-file independent review is clean with no open finding, its later
proof-bridge supplement is reviewed separately, and all 24 L1 threats are
closed. The classifier's unclassified SPEC-less rows remain planning history,
not a claim of untested runtime contracts.

The 45-root feature and 80-occurrence regression captures retain their exact
source revisions in the acceptance/regression receipts. Later work adds only
phase-local proof wiring and planning records. No hosted run, new backend,
compiler/runtime dependency, subjective readability result or whole-loop
performance measurement is claimed. Current source witnesses remain the
checked scalar transfer, the independent peers, interpreter/native execution,
and the local/imported examples.

The three next capabilities are full file CRC-32 plus a second importer
(Phase 37, APP-13/MOD-07), public interpreter file CLI plus an executable guide
(Phase 37, APP-14/DX-24), and final audited two-host receipts (Phase 38, EVD-17).
Their programs, blockers, smallest complete slices, checker obligations,
evidence/debt, owners and priority-changing observations are recorded in
[36-TRANSITION-CHECK.md](phases/36-scalar-helper-calls/36-TRANSITION-CHECK.md).
The same transition rechecked the Dashbit appraisal and relevant z1g/trz/z1s
triggers against named consumers and current source witnesses: retain all three
dormant, with no measured navigation gap, unexplained failure or source-form
dispute. Phase 37 discussion is next; it has not started.

## Phase 37 discussion transition — 2026-10-15

The [Phase 37 context](phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-CONTEXT.md)
records 24 delegated decisions following three specialist reviews and an
adversarial synthesis. Existing checker/module source appears sufficient for
the complete table-free CRC library and second importer. This is source
inspection, not demonstrated execution of a new Schway consumer. The only new
behavioral calculation is the independent Python/zlib oracle, including
3735780942 for 65,536 x FF (Python 3.14.4, zlib compile/runtime 1.2.12).

The current blockers are public opaque-path parsing, a production bounded Go
reader, and file-application execution without automatic evidence accumulation.
The interpreter's fixed semantic adapter must be distinguished from arbitrary
native C bindings, and its 65,536-byte cap from the general configuration-dependent
FileBytes contract. Actual outcomes, numeric results and causal evidence keep
their separate authorities. The context's seven-column transition table owns
the next three recommendations and scoped dormant-seed dispositions. Final
hosted binding stays Phase 38 after audit; human readability and whole-loop
cold/warm distributions remain unmeasured.

Phase 37 research follow-up (2026-10-15): one temporary source passed public check
and native build/run with `3421780262` for `123456789`. An empty path returned
`(65, "", "")`, consistent with generated C and the current CLI test; the
context preserves that tuple. This is one new local constructibility probe,
not maximum-size/public-interpreter parity or a complete phase test receipt.

## Phase 37 source and evidence amendment — 2026-10-15

**Source inspection:** the ordinary CRC-32 module and second importer now sit
on the existing checked scalar-call/ByteView surface. Public source-file runs
use the separator-marked opaque path route. The interpreter uses its fixed Go
reader, including the 65,536-byte cap; native C continues to enforce each
binding's own cap. The fixed interpreter adapter is not a general foreign-code
execution facility. The executable guide explains ISO-HDLC versus POSIX
`cksum`/CRC-32/CKSUM and CRC32C, unsigned decimal output with a newline,
fixed file errors, empty-file behavior, and the distinct empty-path tuple.

**New local evidence:** C01-C26 ran at code revision
`b900dfe31abb600a82b31ab6e8cc2a8b9b1e74ca` on Darwin/arm64, Go 1.24.0.
All 63 Go root invocations passed, the three canonical prohibition subjects
reached their bad/clean/default assertions, and 78/78 guide tuples passed from
a copy made only from `git ls-files` entries. The clean-copy manifest bound
2,691 tracked paths. Focused ASan/UBSan, actual physical cleanup, reader
fault/bound, five reached CRC mutation, reuse, and public matrix controls ran
in their named owner commands. The fixed-source command logs and hashes are
linked from [37-ACCEPTANCE-EVIDENCE.md](phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-ACCEPTANCE-EVIDENCE.md).

**Historical receipts:** pre-addition baselines and older hosted receipts
remain historical at their recorded source revisions. This local capture is
not a Linux run, Phase 37 hosted receipt, independent phase verification,
security audit, review result, human readability assessment, arbitrary
interpreter cancellation proof, or cold/warm full-loop performance
distribution. A maximum-size read took 2.46 seconds in one local observation.
No-edit runs preserved module rows and InputID, while native artifact digest
and BuildID varied under the existing incomplete/non-cacheable receipt
contract; no deterministic executable claim follows.

The [Phase 37 transition check](phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-TRANSITION-CHECK.md)
records the current pending parent gates, three scoped next capabilities,
source witnesses, and z1g/trz/z1s dormant dispositions. M008
`wc`/`longest_line`, general arity expansion, and hosted two-host binding
retain their separate owners.

## Phase 37 accepted transition — 2026-10-15

This dated amendment supersedes the pending-gate statements above. Nine plans
and 21 tasks are complete; canonical verification passes 14/14 truths with
zero unverified behavior and no human-verification item. APP-13, MOD-07,
APP-14 and DX-24 are complete. Independent security re-audit closed 31/31
dispositions, validation is compliant and review has zero open findings.
The repaired private CRC helper owns eight rounds and is called once per
byte; structural activation evidence is separate from independent CRC values.
Five capture-growth and three reader mutations reached their named assertions.

New independent local checks on the repaired implementation include the
public expected-first matrix, actual native cleanup/ASan/UBSan, and 78 guide
tuples from a tracked-only copy. Source/data-flow inspection and exact commands
are in [37-VERIFICATION.md](phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-VERIFICATION.md);
the earlier implementation captures remain historical at their recorded
revisions. No dependency, backend, language construct or wire field was added.

The current three recommendations are audited same-source two-host receipts,
the existing M008 `wc`/`longest_line` landing, then a bounded key=value config
consumer before JSON. Their programs, blockers, smallest slices, checker
obligations, evidence/debt, owners and priority-changing observations are in
[37-CLOSEOUT.md](phases/37-crc-32-consumer-interpreter-file-route-and-guide/37-CLOSEOUT.md).
The same artifact records the relevant seed review: z1g/trz/z1s stay dormant
without a measured navigation gap, unexplained failure or source-form dispute.
Only EVD-17 is current milestone scope; later programs need normal ownership.

Phase 33–36 implementation remains complete, but their whole-phase reports
are stale after successor changes; focused regressions do not refresh those
fingerprints. Reconcile the canonical verifier-only route (earliest Phase 33),
then run the milestone audit and any gap closure before Phase 38. This run
stops before Phase 38 planning, push or hosted dispatch. Local evidence is
Darwin/arm64; final two-host receipts, subjective readability and whole-loop
cold/warm latency distributions remain pending or unmeasured.


## Phase 33 verification refresh after Phase 37 — 2026-10-15

This dated amendment updates the earlier freshness routing. Phase 33 now
passes independent 60/60 verification with a fresh 59-file fingerprint. Source
inspection and reached controls close incomplete coverage metadata and receipt
record/inventory false accepts; the shared gate follows the producer's real
whitespace and free-text stderr grammar. Compiler/runtime semantics and the
existing language frontier are unchanged. Frozen receipts/goldens remain
historical at their original source.

The final parent run passed 49 exact roots across six packages and seven
metadata/ledger roots, with no missing/fail/skip; the verifier executed its own
critical paths and checked current log/input bindings. No hosted result,
dependency or latency distribution is claimed. Phases 34-37 implementation
remains complete but their reports are stale, including Phase 37 after the
metadata corrections. Resume with `$gsd-execute-phase 34`, preserve completed
plans/UAT, then audit M007 and close gaps before Phase 38.

The current three recommendations remain same-source audited two-host CRC
receipts, the proposed M008 wc/longest_line pair, then a bounded fixed-schema
key=value consumer. Their programs, blockers, complete slices, checker laws,
evidence/debt, owners and reprioritization conditions, plus relevant dormant
z1g/trz/z1s dispositions, are in [33-CLOSEOUT.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-CLOSEOUT.md).
Only EVD-17 is active milestone scope; no later consumer was promoted.


## Phase 34 verification refresh after Phase 37 — 2026-10-15

This dated amendment supersedes the earlier Phase 34 freshness pointer.
Phases 33 and 34 now pass current independent verification (60/60 and 38/38).
The Phase 34 report binds 84 current source/evidence files; all 22 validation
rows passed 42 distinct names / 45 package roots and the regression union
passed 107 distinct names / 110 roots across 11 packages, zero missing/fail/skip.
The verifier checked current input/log bindings and ran seven independent
focused command groups. Review has no new findings and the L1 register remains
19 closed / zero open. No implementation, dependency, language admission or
hosted receipt changed. Historical successor capabilities retain their owners.

The exact next gate is `$gsd-execute-phase 35`, followed by stale 36/37 reports,
the M007 audit and gap closure before Phase 38. Preserve completed plans/UAT.
The current three recommendations remain audited same-source two-host CRC
receipts, proposed M008 wc/longest_line, then bounded fixed-schema key=value
configuration parsing. Their programs, blockers, complete slices, checker laws,
evidence/debt, owners, reprioritization conditions and dormant z1g/trz/z1s
source/consumer dispositions are in [34-REFRESH-CLOSEOUT.md](phases/34-agent-diagnostics-floor-and-surface-manifest/34-REFRESH-CLOSEOUT.md).
Only EVD-17 remains active; human readability and whole-loop cold/warm latency
remain unmeasured. No future consumer or dormant experiment was promoted.


## Phase 35 verification refresh after Phase 37 — 2026-10-15

This dated amendment supersedes the earlier Phase 35 freshness pointer.
Phases 33/34/35 now pass current independent verification (60/60, 38/38,
38/38). Phase 35's report binds 114 stable inputs. All four BIT requirements,
48 artifact declarations, 24 links and 23 decisions are accounted for, with
no gaps or human items. Two formerly null prohibition tiers now have explicit
mechanical descriptors: each false causal/numeric or lane claim fails while
clean/default subjects pass. No human waiver was inferred.

The final focused regression passed 165 names / 175 root executions in
16 packages, zero missing/fail/skip, including all 41 actual-source mutants
and the feature-only O0/O3/O3-LTO/UBSan lanes. Review has zero findings and
all 24 L1 threats remain closed. These are local source-bound observations;
no compiler admission, dependency, hosted receipt or human-readability claim
changed. Earlier receipts remain historical at their stated revisions.

Exact next gate: `$gsd-execute-phase 36`, then stale 37, M007 audit and gap
closure before Phase 38. Preserve completed plans/UAT and avoid rewriting
source-bound historical receipts merely to refresh dates. Only EVD-17 is
active milestone scope. The three recommendations remain audited same-source
two-host CRC receipts, proposed M008 wc/longest_line, then bounded fixed-schema
key=value configuration parsing. Their programs, blockers, complete slices,
checker obligations, evidence/debt, owners and priority-changing observations,
plus relevant dormant z1g/trz/z1s source/consumer dispositions, are in [35-REFRESH-CLOSEOUT.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH-CLOSEOUT.md).
Human readability and whole-loop cold/warm latency remain unmeasured.


## Phase 36 verification refresh after Phase 37 — 2026-10-15

Source inspection: scalar helper calls and the ordinary-source CRC/module/file
consumers remain implemented. Independent Phase 36 verification passes 32/32
with 62 bound inputs, 24 artifacts and 26/26 decisions; CALL-01/02 remain
complete. Four stale completed-phase roadmap plan counters were corrected.
WR-02 is a documentation-only core-validator comment warning deferred to its
next semantic edit; the runtime implementation is correct and the review is
not described as clean.

New focused checks: mapped 84 roots / 13 packages and prior-phase regression
167 names / 179 root executions / 16 packages passed, zero missing/fail/skip.
Both canonical prohibition producers independently proved actual-source bad
RED / clean GREEN / default GREEN. The verifier checked current hashes/logs,
ran critical behavior and report-grounding checks, then independently closed
the metadata gap. All 24 authored L1 threats remain closed. No implementation,
dependency or admission law changed.

Historical receipts: original source-bound Phase 36 captures and earlier
hosted receipts retain their revisions and limits; no current hosted/Linux,
human-readability or latency-distribution claim is made. Completed UAT was
preserved.

Fresh init.progress reports 34/36 passed and 33/35/37 stale. The new Phase 36
review/disposition records are covered by the earlier 33/35 reports. Exact
next gate is `$gsd-execute-phase 33`, then re-query (currently 35, 37); M007
audit/gap closure still precedes Phase 38. The canonical next-unimplemented
projection remains 38.

The current three recommendations remain audited same-source two-host CRC
receipts, proposed M008 wc/longest_line, then bounded fixed-schema key=value
parsing. Their programs, blockers, smallest complete slices, checker
obligations, evidence/debt, owners and priority-changing observations, plus
relevant dormant z1g/trz/z1s source/consumer dispositions, are in
[36-REFRESH-CLOSEOUT.md](phases/36-scalar-helper-calls/36-REFRESH-CLOSEOUT.md).
No future consumer or dormant experiment was promoted; only EVD-17 is active
M007 scope.


## Phase 33 terminal-evidence refresh — 2026-10-15

Source inspection and an actual pre-fix source overlay reproduced CR-02
terminal false accepts. The causal peer now binds ordinary terminal core
attribution, root outcome kind, explicit defect reason and activation
closure; it still does not replay numeric values. Independent verification
passes 60/60 with 65 covered inputs. Two pre-existing propagation false
rejections, CR-03/04, remain reviewer-classified BLOCKER findings deferred to
the execution-peer maintainer through the mandatory M007 audit before freeze.
The review is not clean; the verifier found no Phase 33 must-have gap.

New local checks passed 184 names /196 root executions /16 packages with
zero missing/fail/skip; the receipt binds 177 input hashes and16 raw logs.
The actual pre-fix overlay fails 30 test nodes; clean controls pass. The
verifier independently checked bindings and critical controls, corrected its
own stale fingerprint copy, and canonical status then passed. Historical
receipts remain at their revisions; no hosted/Linux result, new dependency,
language admission, human-readability result or latency distribution follows.

Fresh progress:33/34 passed,35/36/37 stale. Exact next gate is
`$gsd-execute-phase 35`, then re-query; M007 audit must explicitly resolve
CR-03/04 and other gaps before Phase 38. Three recommendations remain audited
same-source two-host CRC receipts, proposed M008 wc/longest_line, then bounded
fixed-schema key=value parsing. Their programs, blockers, complete slices,
checker obligations, evidence/debt, owners and reprioritization conditions,
plus source/consumer dispositions retaining z1g/trz/z1s dormant, are in
[33-REFRESH2-CLOSEOUT.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-REFRESH2-CLOSEOUT.md).
Only EVD-17 is active milestone scope; no future consumer or seed was promoted.


## Phase 35 terminal-evidence compatibility refresh — 2026-10-15

Source inspection retains the implemented bitwise/shift/hex and Adler behavior
with Phase 33's stricter terminal evidence. No compiler admission or dependency
changed in this refresh. Independent verification passes 38/38 with 87 covered
inputs, all four BIT requirements, 48 artifact declarations and 24 links.
The verifier corrected its freshness coverage to bind cited mutation/prohibition
sources directly; canonical status passed before completion.

New local evidence: all 22 task selectors passed 72 roots / 13 packages; combined
regression passed 184 names / 196 root executions / 16 packages, zero missing,
fail or skip, including all 41 source mutants and focused O0/O3/O3-LTO/UBSan.
Both mechanical prohibitions proved bad RED / clean GREEN / default GREEN.
Historical and hosted receipts retain their original scope. No current hosted,
Linux, human-readability or latency-distribution claim follows.

Fresh progress: 33/34/35 passed, 36/37 stale. Exact next gate is
`$gsd-execute-phase 36`, then re-query; mandatory M007 audit/gap closure precedes
Phase 38. Phase 33 CR-03/04 remain deferred BLOCKER propagation findings and
Phase 36 WR-02 remains a deferred comment warning. The current Phase 35 review
has zero new findings; these separate obligations remain visible and unresolved.
Only EVD-17 is active. Ranked next capabilities remain audited two-host CRC
receipts, proposed M008 wc/longest_line, then bounded fixed-schema key=value
parsing. Programs, blockers, complete slices, checker obligations, evidence/debt,
owners, reprioritization conditions and source/consumer dispositions retaining
z1g/trz/z1s dormant are recorded in
[35-REFRESH2-CLOSEOUT.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH2-CLOSEOUT.md).


## Phase 36 caller-shape repair and freshness transition — 2026-10-15

**Source inspection:** scalar helper calls and CRC/module/file consumers remain
implemented. Independent review found and closed a native classifier omission:
existing structured unused-Byte-to-U64 and ByteView-to-Unit callers now emit
without an unrelated eligible caller. The Byte formal remains provably unused;
helper callee signatures, independent peer laws, ownership/loan refusals and
wire fields are unchanged. No dependency or backend was added.

**New local evidence:** the post-repair21-task mapping plus two regressions
passes86 roots/13 packages. Final combined regression passes239 distinct names /
251root executions/16 packages, zero missing/fail/skip; both canonical
prohibitions prove actual-source bad RED and clean/default GREEN. Independent
review confirms the repair and its exact registered emitter consumer. The
independent goal verifier supports32/32 truths,24 artifacts,19 links and26 decisions.
Its canonical report owns final acceptance/freshness; an initial metadata gate
required explicit unplanned Phase 38 plan-count wording. No Phase 38 planning
or hosted authority follows from that wording correction.

**Historical receipts:** earlier captures retain their original source
revisions, including the initial failed inventory attempt. Final logs are
freshly executed; no full local suite, current hosted/Linux receipt, human
readability measurement or whole-loop cold/warm latency distribution is claimed.
The ByteView Unit regression proves translation-unit emission/linking and an
unrelated U64 entry result, not execution of that Unit body or a new value-call
signature.

Only EVD-17 remains active M007 scope. Source changes legitimately stale earlier
reports: the next freshness gate after this closure is `$gsd-execute-phase 33`,
then re-query (currently35 and37;34passes). Preserve completed plans/UAT. M007
audit/gap closure must explicitly disposition Phase 33 CR-03/04 before Phase 38
freeze; those remain deferred BLOCKER propagation findings, not fixed or
accepted risks. Phase 36 WR-02 remains separate deferred comment debt. Current
review has one warning and is not clean. Ranked next capabilities remain audited
same-source two-host CRC receipts, proposed M008 wc/longest_line, then bounded
fixed-schema key=value parsing. The complete program/blocker/slice/guarantee/
evidence/owner/reprioritization and dormant-seed dispositions are recorded in
[36-REFRESH2-GATES.md](phases/36-scalar-helper-calls/36-REFRESH2-GATES.md).


## Phase 33 dynamic scalar defect repair — 2026-10-15

**Source inspection:** explicit defects in dynamic scalar callers now select
the native structured terminal writer; application exit65/stderr and legacy
no-call emission bytes are preserved. No checker admission, wire field,
dependency or backend changed. New local evidence at28e6cae5 passed
240names /252roots /16packages, zero missing/fail/skip. The
identical new entry/nested-helper test fails on original source at an undefined
application-only helper and passes at O0/O3/O3-LTO after repair; independent
causal attribution and literal expected defects remain separate checks.

**Limits and debt:** the legacy no-call native explicit-defect path still
exits65 without a structured document, reproduced on original/currentsource.
CR-06 joins CR-03/04 as deferred BLOCKER audit obligations; no accepted-risk
or fix is implied. Current independent acceptance/fingerprint is owned by
[33-VERIFICATION.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-VERIFICATION.md).
Historical captures/goldens/hosted receipts retain their revisions; no full
local suite, hosted/Linux result, human readability or latency distribution
is claimed. EVD-17 remains active; mandatory M007 audit/gap closure precedes38.

The three next capabilities, complete slices/checker obligations, owners and
priority-changing observations plus scoped dormant z1g/trz/z1s dispositions
are in [33-REFRESH3-GATES.md](phases/33-carried-debt-bounded-capture-read-and-generic-freeze-gate/33-REFRESH3-GATES.md).
Capability order remains audited two-host CRC receipts, proposed M008
wc/longest_line, then bounded fixed-schema key=value parsing. No seed or future
consumer was promoted. Re-query canonical freshness after each report refresh.


## Phase 35 native-defect compatibility refresh — 2026-10-15

**Source inspection:** Phase 35 bitwise, literal-shift, hex, unused-Byte and
Adler contracts remain intact after the adjacent native scalar-defect repair.
Legacy no-call C output is preserved; that does not prove no-call native defect
parity. No compiler source, admission law, dependency or backend changed here.

**New local checks:** all 22 task selectors passed 72 roots/13 packages; the
bounded regression passed 240 names/252 root executions/16 packages, zero
missing/fail/skip, including 41 Phase 35 source mutants and focused optimized
value/UBSan lanes. Independent goal verification passes 38/38 with 88 covered
inputs, 48 artifact declarations, 24 links and 23 decisions. The independent
29-path review found no new Phase 35 issue. A report-format guard failure was
corrected and both canonical groundedness guards passed; no guard was weakened.
Historical receipts remain historical. No whole-project local suite, current
hosted/Linux receipt, human readability or cold/warm latency claim follows.

**Route and debt:** fresh progress reports 33/34/35 passed, 36/37 stale and 38
unplanned. Next `$gsd-execute-phase 36`, then re-query and mandatory M007 audit/
gap closure before Phase 38 freeze. Phase 33 CR-03/04/06 remain deferred BLOCKER
audit obligations; CR-05 is fixed. Phase 36 WR-02 remains deferred comment debt.
Only EVD-17 remains active. Preserve completed plans/UAT and user configuration.

The three next capabilities remain audited same-source two-host CRC receipts,
proposed M008 wc/longest_line, then bounded fixed-schema key=value parsing.
Programs, blockers, complete slices, guarantee changes, evidence/debt, owners
and reprioritization observations plus scoped z1g/trz/z1s dormant dispositions
are in [35-REFRESH3-GATES.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH3-GATES.md).
No seed or future consumer was promoted. See [35-REFRESH3-CLOSEOUT.md](phases/35-bitwise-operators-literal-shifts-and-hex-literals/35-REFRESH3-CLOSEOUT.md)
for acceptance provenance and transition limits.


## Phase 37.1 terminal-outcome discussion amendment — 2026-10-16

The M007 audit inserted Phase 37.1 for CR-03/04/06. Discussion source inspection
and bounded probes corrected the CR-04 acceptance target to the admitted
foreign.failed → OpFail path; the historical synthetic OpReturn probe does not
establish source admission. Newly executed model-only Phase 24 traces and a
refused modified-core candidate support that correction, without a universal
raw-core claim. A separate actual native application probe reproduced admitted
control/NUL reason-byte corruption. No production repair is claimed yet.

The [37.1 context](phases/37.1-close-gap-legacy-terminal-outcomes/37.1-CONTEXT.md)
records exact counted-reason semantics, independent causal limits and the dated
compatibility decision before emitter edits: preserve original C goldens and
amend active expectations only by reviewed exact path/route rows. It also owns
the current three program/blocker/slice/guarantee/evidence/owner/reprioritization
rows and source/consumer dispositions retaining z1g/trz/z1s dormant. Order stays
audited same-source two-host CRC/checksum receipts, proposed M008 wc/longest_line,
then bounded fixed-schema key=value checking. No future capability or experiment
is promoted. Fresh gates and audit follow implementation; EVD-17 remains pending
and Phase 38-owned. Historical receipts, summaries and completed UAT retain their
scope. No current hosted/Linux, readability or cold/warm latency result follows.

### Mechanically checked census correction — 2026-10-16

The fresh Go AST/document guard observed 169 source programs / 5,551 lines and
70 including-tests single-function guard predicates; the earlier current
paragraph stated 162 / 5,352 / 55. The current paragraph is corrected. The
non-test census remains 19 predicates across six files in one package. These
are tree facts, not language-completeness or public-admission measures. No
source, test or fixture was changed to obtain the corrected counts.

### Phase 37.1 reason-text admission decision — 2026-10-16

A further bounded probe confirmed malformed UTF-8 reason bytes pass current
quoted-source admission but cannot retain identity in the existing JSON string
projection. [Context D-21](phases/37.1-close-gap-legacy-terminal-outcomes/37.1-CONTEXT.md)
records the narrow source/raw-core validity correction, preserving valid UTF-8
including controls/NUL and lossless source recovery. This is a planned safety
repair, not implemented capability or a new wire format.

## Phase 37.1 terminal-outcome completion — 2026-10-16

Legacy and dynamic child-defect closure, checked modeled foreign.failed → OpFail attribution, and no-call native structured defects are repaired and independently verified (22/22 truths). Static counted buffers preserve valid UTF-8, control and NUL reason bytes. Malformed defect reasons are refused at source and raw-core admission before JSON cloning. The five exact C amendments preserve original corpora and goldens.

All affected predecessor reports are fresh and passed. The fresh [M007 audit](M007-MILESTONE-AUDIT.md) closes CR-03/04/06 with no new blocking regression. Earlier dated pending/blocker text remains historical. Current proofs contain 19 passing roots and 254 subtests. The bounded predecessor regression accounts for 250 selectors/251 events with explicit receipt reuse and capture-pressure exclusion. Review, security and six documentation guards pass.

The [transition table](phases/37.1-close-gap-legacy-terminal-outcomes/37.1-TRANSITION.md) names programs, blockers, complete slices, guarantee changes, evidence, owners and priority triggers. The order remains final same-source Ubuntu/macOS CRC/checksum receipts; proposed M008 wc/longest_line sharing a module; then bounded fixed-schema key=value checking. Seeds z1g (query/helper navigation), trz (capture/replay failure diagnosis), and z1s (formatter/checked-source review) remain dormant on their named source and consumer witnesses. No experiment, dependency, backend or future requirement was promoted.

EVD-17 remains unchecked/Pending and Phase 38 remains unplanned. Local process, model and causal evidence does not bind hosted receipts or prove physical cleanup, absent payload values or executed CFG branches. The delegated diagnostic wording acceptance is not an independent readability study. Whole-loop latency remains unmeasured; historical receipts retain their revisions. A future push/dispatch checkpoint must name the actual freeze commit.

## Phase 38 preparation amendment — 2026-10-16

The M007 receipt producer and binding checks are implemented at source 0d5d5144 (codedigest b978317a…466fd): 106 required process rows, 17 control roots and 480 exact event names, preserving all 39 M006 rows. Bounded real CRC, Go-event, inventory, provenance/type, worktree/preparation-byte and pipeline controls pass; independent preparation code review is clean and security closes 7/7 declared threats. Phase 33 verification is refreshed/passed; other implemented phases remain current. These are local preparation checks, not full producer or hosted receipts. EVD-17 stays Pending.

The three useful next capabilities remain final audited same-source Ubuntu/macOS receipts, proposed wc/longest_line module reuse, then bounded fixed-schema key=value checking. The complete program/blocker/slice/guarantee/evidence/owner/priority-trigger table remains in phases/38-milestone-receipts/38-CONTEXT.md; for its first row the producer blocker is now closed and actual freeze authorization/hosted execution/final binding remain. z1g/trz/z1s retain dormant status on the named query/search, capture/replay and formatter/checked-source witnesses. No experiment, language feature, backend, dependency or future requirement is promoted. The new milestone audit must still precede actual freeze; push/dispatch require the full actual-commit checkpoint.

## Final Phase38 preparation audit — 2026-10-16

The preparation source is now 06e72dda0addd2744106e22ef35fec539337999b (codedigest f21194d7244778ac073269734e0103a6e1e0f6c59335e84305176401b465aadf). Source-bound review is clear and security closes7/7 threats after reached config/history/final-candidate regressions. Phase33's canonical refresh is passed; all six implemented phases remain fresh. The new pre-freeze M007 audit joins18/19 requirements with EVD-17 alone pending and no other implementation blocker. The inventory remains106cases/17roots/480events; no full producer, broad local suite, race lane or capture-pressure rerun is claimed. Prior dated snapshots retain their original evidence.

The three-capability order and seven-field table in phases/38-milestone-receipts/38-CONTEXT.md remain current. Preparation implementation is complete; actual freeze, explicit remote authorization, same-attempt Ubuntu/macOS observations and final copied-byte binding are still required. z1g/trz/z1s retain dormant on their named query/search, capture/replay and formatter/source-review consumers. No feature, dependency, backend or future requirement was promoted.

## Hosted M007 regression closure —2026-10-16

Authorized freeze24cfc634 completed hosted run38991888297/attempt1with both full-test and aggregate failures; race steps did not execute.27distinct regression roots require the inserted Phase37.2closure before Phase38 can select a replacement freeze. Three source-grounded triage reports distinguish legitimate M007 contract changes, compatibility consumer omissions and actual test-harness defects. Earlier preparation passes and18/19source-only audit claims remain historical. The event inventory is now corrected to693exact events across17roots/106process rows, preserving39inherited rows, but it has not produced passing hosted receipts. Current owner fingerprints may be stale after digest edits and will be refreshed after closure, not mislabeled fresh now.

The complete seven-field three-capability table is37.2-CONTEXT.md: existing CRC/checksum receipt capability is blocked by the27-root closure then new38audit/freeze/approval/hosts/final binding; proposed wc/longest_line and bounded key=value programs remain future consumers. z1g/trz/z1s retain dormant on query/search, capture/replay and formatter/checked-source witnesses because existing logs/source explain these failures and no navigation gap or contested source form was observed. No new language feature, dependency, backend or future requirement is promoted.

## Phase37.2 bounded closure evidence — 2026-10-17

The27regression roots from failed hosted run38991888297/1 now have source-grounded repairs and an actual passing local closure gate at sourcebcfc6c69 (codedigest1d58d24b…36e41). The retained ledger contains24sequential GoJSON captures,198selected root/subtest run/pass observations and54bound inputs. Twenty-three roots have full selected local coverage; four keep exact Phase38 parent residuals. Independent code review is clean, security closes19/19 authored threats and the fresh M007 audit retains18/19 requirements with EVD-17 alone pending. The46standard-library gate controls include negative byte/event/source/report/history cases. These observations do not claim a successful current hosted/full/race/producer/native-matrix run or independent human readability/whole-loop latency result.

The [current seven-field capability table](phases/37.2-close-gap-hosted-m007-regression-contracts/37.2-TRANSITION.md) keeps final same-source Ubuntu/macOS CRC/checksum/helper receipts first, proposed wc/longest_line shared-module programs second, and bounded fixed-schema key=value checking third. The first row's source-regression blocker is closed; new actual freeze, explicit new-SHA authorization, complete hosted execution and final copied-byte binding remain Phase38 work after closure lifecycle finalization. The old24cfc634approval is consumed.

The same transition records source/consumer-based dormant dispositions for z1g query/helper navigation, trz capture/replay diagnosis and z1s formatter/checked-source review. Existing source/logs explained the failures; no measured navigation gap or contested source-form trigger was observed. Phase33bounded capture reading supersedes the earlier allocation concern as current work; no broader observability/source-form experiment is promoted. No dependency, backend or future requirement was added. Earlier dated snapshots retain their original revision and scope.

## Phase38 replacement-freeze preparation — 2026-10-17

Phase37.2 completed independent26/26 verification and all four roadmap criteria. A later pre-freeze source review found two remaining host assumptions in the Phase38 test wrapper; ca5f78a4 corrects them without changing production semantics. Fresh bounded protocol/probe evidence and all24closure captures pass at codedigest9cb98969…b1ff3; the unchanged finite gate passes46controls and its actual current-source ledger join passes after fresh independent review/security/integration and the18/19audit. Four partial parent scopes and expensive native/mutation/full/race/producer checks remain hosted Phase38 work; EVD-17 remains Pending and the earlier failed actual-SHA approval is consumed. No current Linux/hosted, readability or latency-distribution result follows.

The three next capabilities retain their full seven-field definitions in37.2-TRANSITION: existing CRC/checksum/helper programs with final same-source two-host receipts, then proposed wc/longest_line shared-module reuse, then bounded fixed-schema key=value checking. The first next action is now Phase38 actual freeze/freshness/approval rather than Phase37.2 lifecycle. The current query/search, capture/replay and formatter witnesses still do not trigger z1g/trz/z1s: retain all three dormant, with the Phase33 bounded-read correction superseding the historical capture-allocation concern. No experiment, future requirement, dependency or backend is promoted.

## Corrective receipt preparation — 2026-10-19

The cdd959fd/run39177462726/1 failure is retained separately from24cfc634: no full/race check ran because vet found an unused test import; aggregates exposed missing nested CRC events. Currentbb42source corrects the import and797-event inventory with a real NUL source-event comparison, preserving106cases/119reached/39inherited. Independent review/security/integration clear the corrected source;24freshbounded captures/198names/958events and46validator controls pass. Current audit/ledger/fingerprints/newfreeze still need final binding. The complete seven-field table in37.2-TRANSITION remains the current scoped top three: existing checksum/CRC/helper receipts first, proposed wc/longest_line module second, bounded key=value checker third. Both failed run identities belong to first-row evidence/debt; Phase38preparation owner must finish actualFcheckpoint beforehosted/finalingest. No new requirement is promoted.

Transition review reread living roadmaps, all three seed triggers and the local Dashbit appraisal. Retain z1g dormant at QueryCommandFile/ordinary-search for CRC-helper review; no measured navigation gap. Retain trz dormant at readApplicationCapture/replay for the current failures, which source/API/logs explain; Phase33 bounded reading supersedes the old allocation concern. Retain z1s dormant at syntax.Format/checked-source review; no contested source-form consumer. No new dependency, backend, experiment, scheduler or planning framework. Historical receipts retain their source, and no hosted success, physical cleanup, hermeticity, independent readability or latency distribution is inferred.

## Terminal receipt correction transition — 2026-10-19

Source inspection at 83dc33cfbe469e770b30f679b946409f32776b81/0cc2a233cc1a350bfb0b85defe0672ea4747f264b618291327bf552e3f8b77e3 finds three missing manifest native lane events, eleven stale emitter line coordinates and two active-document notation issues corrected; no language capability or guarantee changed. Newly executed evidence:24fixed captures/198names/958events;15guard roots/72names;committed10name protocol;46Nodecontrols. Historical run39181251608/1 failed allfourjobs after15aggregatecontrols; neither race ran. This is a third distinct retained failure, never green evidence. EVD-17 remains Pending; Phase38 owns actual new freeze, exact-SHA approval, complete two-host full/race/producer receipts and durable final ingest.

The existing seven-field table in37.2-TRANSITION remains the scoped top three: (1) existing CRC/checksum/helper receipts, blocked by EVD-17, smallest slice one complete accepted hosted run; guarantee unchanged, three failed archives/debtEVD-17, ownerPhase38, reprioritize on reproduced semantic failure; (2) proposed wc/longest_line shared-module program, blocked by next-milestone requirements, smallest two-consumer byte helper with complete I/O/error/cleanup, trigger module/checker guarantees, refsB1/D-13-02b, owner next-milestone language/checker planning, reprioritize if current byte operations cannot express it; (3) bounded fixed-schema key=value checker, blocked by named schema/consumer, smallest parser/refusal/limit slice, trigger byte/index/control-flow guarantees only as needed, refs existing bounded-parser debt/roadmap, owner schema/consumer phase planning, reprioritize on concrete demand or unsupported operation. No future requirement is promoted.

Transition reread both living roadmaps, three seed triggers and local Dashbit appraisal. Retain z1g dormant at QueryCommandFile/ordinary search for CRC helper review: no measured navigation gap. Retain trz dormant at readApplicationCapture/replay: source/API/logs explain these failures and Phase33 bounded reading supersedes old allocation concern. Retain z1s dormant at syntax.Format/checked-source review: no concrete source-form dispute. No experiment/dependency/backend/scheduler/framework is introduced. Source inspection, new checks and historical receipts remain distinct; no physical cleanup/hermeticity/readability/latency distribution follows from this transition.

## Complete C-generation inventory transition — 2026-10-19

Actual source 7a5761040850e085c4a783396eb624db240f5bf9/096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a closes the three phantom counted-root lane declarations with an independent complete94-name contract and reachedRED/GREEN/three negativecontrols/actualselectednesting. Inventory797; no language feature, checker guarantee, dependency or backend changes. Run39195111181/1 has two failed aggregates and two passed full suites with races still observed separately; it cannot satisfy EVD-17 or authorize newsource. Independent review/security/integration clear this two-file correction;24fresh captures/198names958events,10nameprotocol and46validator controls pass, with expensivewholelanes stillhosted. Priorreceipts keep source identities.

The complete seven-field table above remains current: existingCRC/checksum/helper receipt closure first (blockerEVD-17; smallestacceptedtwohostrun+finalbinding; no newguarantee; fourattempt histories; ownerPhase38; reprioritize on reproducedsemanticfailure), proposedwc/longest_line sharedmodule second (next-milestonecontractblocker; two-consumerbytehelper/errorcleanup; module/checkerlawsasneeded; B1/D-13-02b; next-milestoneowner; prioritychangesifbyteoperationgap), boundedfixed-schema key=valuechecker third (namedconsumer/schemablocker; limit/refusalparser; byte/index/controllawsasneeded; existingboundedparserdebt; schemaowner; concrete demandchangespriority). No requirement promoted.

Livingdocuments, seedtriggers and localDashbitappraisal reread. Retainz1g dormant atQueryCommandFile/ordinarysearch forCRChelperreview withoutmeasuredgap; trz dormant atreadApplicationCapture/replay becausecurrentlogs/sourceexplainfailure andPhase33boundedread supersedesoldallocationconcern; z1s dormant atsyntax.Format/checkedsource review withoutcontestedformconsumer. No experiment/framework/scheduler. Sourceinspection/newchecks/historicalreceipts are distinct; no physicalcleanup/hermeticity/readability/latencydistribution inferred.

## Phase38 retained hosted receipt — 2026-10-19

Newly executed [run39305431405/1](https://github.com/szTheory/schway/actions/runs/39305431405/attempts/1) passed both Linux/macOS full/race jobs and complete evidence aggregates at freeze1058d299827867b21f7ef0edeeda9f47fa7e5e76, canonical digest096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a. Each M007 log has106cases/17controls and797 required Go event names, including the complete94-name C-generation and32-name session inventories.38-HOST-RUN.json and the exact retained38-HOST-UBUNTU.log/38-HOST-MACOS.log are bound by the existing copied-byte/final-current-descendant gate;38-RECEIPT.md states scope and38-TRANSITION.md carries the complete seven-field capability/owner/priority table. Four failed archives remain historical; earlier approvals and partial successes are not substituted.

The existing CRC/checksum/helper receipt blocker is now resolved by this run and retained-byte checks; final Phase38 review/lifecycle completes against actual HEAD. No language semantics or checker guarantee changes. Next runnable gains remain proposed wc/longest_line sharing one bounded module, then a named fixed-schema key=value checker. Their exact contracts and requirements belong to next-milestone planning, with B1/D-13-02b and bounded-parser debt preserved. Reprioritize for a reproduced semantic defect, missing byte operation or concrete consumer demand. z1g/trz/z1s retain dormant dispositions with source witnesses/consumers in38-TRANSITION.md; no measured navigation gap, unexplained failure or contested source form appeared. No new dependency/backend/framework or seed experiment is promoted. Source inspection, new execution and historical receipts remain distinct; no hermeticity, signed provenance, universal correctness, general physical cleanup, readability or latency distribution is inferred. The descriptor-less transparency item remains flagged-unverified for final claim review.

## Phase38 completion and human scope review — 2026-10-19

Phase38 completed with3/3plans,19/19verified truths and all3roadmap criteria.
The user explicitly approved the scoped receipt wording with “yes”;38-UAT.md
records the actual response and executor recording time. The earlier
flagged-unverified prohibition remains historical; its judgment is human-resolved,
with no invented mechanical enforcement or broader guarantee. Original source,
manifest, raw receipt bytes, failed histories and preparation identities remain
unchanged. Final-source checks are repeated after all completion commits.

The CRC/checksum/helper two-host receipt obligation in the complete seven-field
38-TRANSITION table is now satisfied; its next administrative action is the
final milestone audit. Next runnable gains remain proposed wc/longest_line
sharing local code under the next-milestone contract, then a bounded named-schema
key=value checker. Contract/schema ownership, B1/D-13-02b and parser debt remain
with their named future owners; a reproduced semantic defect, missing byte
operation or concrete consumer demand changes priority. QueryCommandFile/search
for CRC-helper review, readApplicationCapture/replay for diagnosis, and
syntax.Format/checked-source review still do not trigger z1g/trz/z1s: retain
all three dormant. No new requirement, experiment, dependency or backend is
promoted. Newly executed hosted39305431405/1, source inspection and historical
receipts retain their distinct scopes. M007 is not archived by this update.

## M007 archival transition — 2026-10-19

M007 is archived with 19/19 requirements, 8 passed pre-close phase gates and 50 plans.
The final audit carries two summary metadata limitations, with explicit
owner/coverage/consumer joins and no blocker. Phase 36's current deferred
section resolves historical scanner rows from existing dated repairs; six
prior acknowledgments remain disclosed. Original phase paths, preparation
bytes, raw host logs and four failed histories are retained. Completion adds
no language capability or checker guarantee; the successful historical receipt
is 39305431405/1 at 1058d299/D096. Fresh closeout gates check consistency after
actual planning commits; they do not re-execute full/race or broaden claims.

The three ranked capabilities are now proposed wc/longest_line sharing local
code, bounded named-schema key=value checking, and bounded JSON configuration
validation. The [final audit's seven-field table](vM007-MILESTONE-AUDIT.md#next-capabilities-and-conditional-seeds)
retains each user-visible program, blocker, smallest complete slice, required
checker laws, evidence/debt, owner/next action and reprioritization condition.
Fresh requirements ownership is `$gsd-new-milestone`; no M008 ID is promoted.

Transition review read both living roadmaps, all three seed triggers and the
local Dashbit appraisal. Retain z1g dormant at QueryCommandFile/search for
CRC-helper review without a measured navigation gap; trz dormant at
readApplicationCapture/replay because current evidence explains the named
failures and Phase 33bounded reading supersedes the old allocation concern;
z1s dormant at syntax.Format/checked-source without a contested-form consumer.
No experiment, dependency, backend, scheduler or general framework is added.


**Archival freshness note:** All eight gates passed at the pre-close boundary.
After the deliberate root REQUIREMENTS.md removal, Phase 33's historical raw
lookup alone reports stale because that declared shared path is absent.
Restoring its exact original bytes makes 8/8 pass; removal reproduces that one
status. The other seven remain passed. Reports, fingerprints and source are
unchanged; receipt/closure/documentation gates pass. This records the retired
administrative path, rather than a new behavior or verification override.
See [archival presence check](milestones/vM007-CLOSEOUT/ARCHIVAL-PRESENCE.json).
