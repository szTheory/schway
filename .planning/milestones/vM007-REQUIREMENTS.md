# Requirements Archive: M007 Bitwise Checksum and Composable Scalar Helpers

**Archived:** 2026-10-19
**Status:** SHIPPED — 19/19 validated

All 19 checked requirements and their single phase owners are preserved below.
No requirement was dropped. BIT-01's2026-10-14 value/causal distinction and
CALL-01/02's2026-10-14 reachable-evidence clarification remain part of the
accepted contract. The final [requirement joins](../audits/M007-final/REQUIREMENT-JOINS.json)
resolve CALL-01/02 and DX-24 summary metadata omissions without rewriting
source-bound summaries. [Final audit](vM007-MILESTONE-AUDIT.md).

The original requirements source SHA-256 is `45202fe2a1e1832497d5f08661069eb9ba2fd31e767392eb84a773854fa03075`.
Markdown links are rebased for archival. Future Requirements remain named
landings, not active or newly promoted M008 requirements. A fresh requirements
file is created by `$gsd-new-milestone`; none is active after this closeout.

---

# Requirements: Schway M007

**Milestone:** Bitwise Checksum and Composable Scalar Helpers
**Defined:** 2026-10-13
**Core Value:** Give an AI agent and a human reviewer the shortest reliable path from intent to sound, reproducible evidence without wasting iteration time or hiding runtime costs.

Research: [M007 fan-out synthesis](../research/M007/SUMMARY.md). Five lenses
(product, compiler/PL, security, devops/evidence, DX), each with an
adversarial pass, were synthesized and auto-followed on 2026-10-13. M006's
acceptance record is kept at
[milestones/M006-REQUIREMENTS.md](M006-REQUIREMENTS.md).

## M007 Requirements

### Carried debt and hardening (first code-moving phase)

- [x] **QLT-13**: The native app reads the evidence capture file through a reader bounded at limit+1 bytes, before it allocates anything. An oversize capture yields the named capacity outcome without allocating the full file. A seeded mutant that restores the unbounded read is caught.
- [x] **QLT-14**: The 32.1 review warnings are closed:
  - WR-01: the freeze gate gives the same verdict from any working directory, with a subdirectory test.
  - WR-02: `isAbortLikeDefect` accepts only the abort-like defect reasons it names, with the live owner checked, and a mutant that widens it is caught.
  - IN-01..03 and the deferred coverage-`kind` pin are each fixed or dispositioned in writing.
- [x] **QLT-15**: Phase 29 WR-02 and WR-03 are triaged, and each is either fixed with a test or recorded with a reason. Phase 28 gains VALIDATION.md and SECURITY.md built from existing evidence.
- [x] **EVD-16**: One milestone-agnostic freeze and receipt gate replaces the phase-specific `check-phase32-*` scripts. It takes the milestone's program list and codedigest as input, keeps all existing refusal behaviour, and needs no per-phase copy in later milestones.

### Diagnostics for agent authoring

- [x] **DX-20**: Text diagnostics show `file:line:col` and a one-line source snippet with a caret. JSON diagnostics add 1-based `line` and `col` to each span, next to the existing byte offsets. Codes are unchanged.
- [x] **DX-21**: A single syntax error yields one diagnostic for its recovery point, not a cascade of follow-on `expected }` / `expected declaration` errors. A pinned corpus of agent-style drafts shows the reduction.
- [x] **DX-22**: Constructs that remain absent are refused with a dedicated `surface.unsupported_*` code and a one-line hint. They include `&&`/`||`/`!`, more than one parameter, if without else, Bool literal tails, subtraction and dynamic shift amounts. The previous misleading parse errors no longer appear.
  - Phase 34 closure (2026-10-13): the seven current forms are verified; dynamic-shift refusal remains pending with BIT-02 in Phase 35, as explicitly assigned in the roadmap and 34-VERIFICATION.md.
- [x] **DX-23**: `schway surface --json` prints a versioned, deterministic manifest of the admitted surface: types, operators, statements, builtins, call rules and limits. A meta-test fails if an admitted construct or `surface.unsupported_*` code is missing from the manifest, or if the manifest names one that is not admitted.

### Bitwise operators and literals

- [x] **BIT-01**: U64 `^`, `&` and `|` are admitted in scalar code. Interpreter and native agree with literal expected answers at -O0, -O3 and -O3 with LTO. Check, corevalidate and originvalidate derive scalar transfers independently, with a wrong-result transfer mutant per op per value-deriving peer caught. Engine wrong-result controls are caught by independently authored expected answers. Executionpeer independently validates each op's event-free causal admission and catches fabricated step/defect events; it does not prove pure numeric results.
  - Dated evidence amendment (2026-10-14, Phase 35 D-18): the original requirement said “Each peer (check, corevalidate, originvalidate, executionpeer) derives the ops independently, and a wrong-result mutant per op is caught.” Source inspection of `executionpeer.Validate` shows observed causal structure only and no entry-value input. This amendment assigns value versus causal controls to their actual independent knowers, preserving defined answers and the event-free/no-new-defect contract without inventing result replay.
- [x] **BIT-02**: U64 `<<` and `>>` are admitted only when the shift amount is an integer literal from 0 to 63.
  - Amounts of 0, 31, 32 and 63 give pinned answers on both engines and at every optimization level.
  - An amount of 64 or more, or a non-literal amount, is refused at check, core and origin with a named code. Generated C never contains an unguarded shift.
  - `<<` drops high bits by definition, which the manifest and guide document.
- [x] **BIT-03**: Hex integer literals (`0x…`, case-insensitive digits) are admitted wherever decimal U64 literals are. Overflowing or malformed hex is refused with a named code, and the formatter keeps the source spelling.
- [x] **BIT-04**: `examples/checksum/adler32.schway` uses `b << 16` in place of 16 doublings. All of its pinned answers, and the checksum and `adler_low` outputs, stay byte-identical on both engines.

### Scalar helper calls

- [x] **CALL-01**: A scalar function can call another scalar function with one U64 or Bool argument and use the U64 or Bool result in an expression or assignment. This includes calls to imported module functions. Recursion stays refused by the call graph. Callee defects (overflow, remainder, bounds) surface with the callee's reason and exit 65 on both engines.
- [x] **CALL-02**: Calls are derived independently by check, corevalidate, originvalidate and the execution peer. Mutants that drop the argument, the result or a callee defect are caught. Programs without scalar calls keep byte-identical generated C.

**Phase 36 source-grounded acceptance clarification (2026-10-14):** The original
CALL-01/02 wording above and the roadmap criteria are preserved as provenance.
`36-CONTEXT.md` D-08/D-15/D-17/D-18 define their reachable evidence: new U64/Bool
helpers have overflow/remainder callee-defect rows; byte-bounds remains an
existing owning-wrapper-to-ByteView callee regression, plus a separate new
`byte_at` argument fault that prevents helper entry. U64/Bool-only helpers have
no byte input and cannot themselves raise a byte-index defect. Check proves
source lowering; core/origin independently enforce initialized, typed call
arguments and fresh results; interpreter/native literal answers and seeded
faults detect same-typed argument/result substitutions or swallowed numerical
defects. Executionpeer validates causal call/return/defect attribution and
repeated activation identity, without scalar-value replay. A structurally valid
false-success trace is not independent numeric proof. All four U64/Bool
argument/result pairs remain required. No requirement owner or new ByteView
scalar-to-scalar call admission follows. See
[36-CONTEXT.md](../phases/36-scalar-helper-calls/36-CONTEXT.md).

### CRC-32 consumer

- [x] **APP-13**: `examples/crc32/crc32.schway` reads a file of at most 65,536 bytes and prints its CRC-32/ISO-HDLC as bare decimal. It is built from an ordinary-source `crc32` module that uses a bit-at-a-time loop with no table.
  - Pinned answers:
    - empty input gives 0;
    - one `0x00` byte gives 3523407757;
    - `123456789` gives 3421780262 (0xCBF43926);
    - 65,536 bytes of `0xFF`;
    - 65,537 bytes is refused with the existing oversize outcome;
    - a missing or unreadable file gets the shared outcome.
  - Answers are checked against Python `zlib.crc32` with armed controls.
  - The guide states that this is not POSIX `cksum` (CRC-32/CKSUM).
- [x] **MOD-07**: A second consumer imports `crc32` from the module without copying it and prints a pinned answer on both engines.
- [x] **APP-14**: `schway run --engine=interpreter` runs file-bytes programs such as `crc32` and `checksum` from the CLI, and gives the same stdout, stderr and exit code as native for every pinned case. Interpreter/native parity for file input is no longer Go-level only.
- [x] **DX-24**: `examples/crc32/README.md` is an executable clean-checkout guide, run by a test the way `TestPhase32GuideCleanCheckout` runs its guide.

### Evidence

- [x] **EVD-17**: Hosted ubuntu and macOS receipts for every M007 and earlier pinned program are bound once to the final M007 codedigest, after the milestone audit and in its last plan. No per-phase hosted receipt binding is required.

## Future Requirements (named landing)

- **M008:** arity-N functions, records with only scalar fields, exported module types, and a `wc` + `longest_line` consumer pair. These are the first two prerequisites for JSON.
- **After M008:** a bounded key=value config parser (a record holding a view, errors carrying a line number), then a bounded JSON config validator with the JSONTestSuite y_/n_ subset as gates.
- Reducing the foreign-adapter boilerplate needed to run byte programs (about 40 lines per program).
- Checked U64 subtraction, once a consumer needs it.
- Module-aware `evidence`, `interface` and `query`.

## Out of Scope

| Feature | Reason |
|---------|--------|
| HTTP client/server | Framing differentials and request smuggling; network I/O cannot be digest-bound or deterministically double-engined; already out of scope in PROJECT.md |
| JSON in M007 | Needs records, arity-N and a bounded parser stack; staged after M008 |
| Dynamic shift amounts | Would add a defect path and C17 UB guard; literal-only covers CRC-32 |
| CRC lookup table / POSIX `cksum` variant | Table needs aggregates; CKSUM is a different algorithm, and naming one variant avoids a differential |
| Hex output / writable byte buffers | First writable buffer (CWE-787) deserves its own consumer; decimal output suffices |
| Test-seam refactor (29 WR-04, 30 IN-01), D-27.1-10 set | Churn with no feature need; revisit when those packages are rewritten |
| M005 N4 note | Obsolete after EVD-13 removed the n bound from the reason |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| QLT-13 | Phase 33 | Complete |
| QLT-14 | Phase 33 | Complete |
| QLT-15 | Phase 33 | Complete |
| EVD-16 | Phase 33 | Complete |
| DX-20 | Phase 34 | Complete |
| DX-21 | Phase 34 | Complete |
| DX-22 | Phase 34 | Complete |
| DX-23 | Phase 34 | Complete |
| BIT-01 | Phase 35 | Complete |
| BIT-02 | Phase 35 | Complete |
| BIT-03 | Phase 35 | Complete |
| BIT-04 | Phase 35 | Complete |
| CALL-01 | Phase 36 | Complete |
| CALL-02 | Phase 36 | Complete |
| APP-13 | Phase 37 | Complete |
| MOD-07 | Phase 37 | Complete |
| APP-14 | Phase 37 | Complete |
| DX-24 | Phase 37 | Complete |
| EVD-17 | Phase 38 | Complete |

DX-22's dynamic-shift-amount item is delivered by Phase 35's BIT-02 refusal,
registered as a `surface.unsupported_*` code in the Phase 34 manifest; DX-22
stays owned by Phase 34.

**Coverage:**
- M007 requirements: 19 total (corrected 2026-10-13 at roadmap creation; the
  kickoff count of 20 was a miscount — 19 IDs are defined above)
- Mapped to phases: 19
- Unmapped: 0

---
*Requirements defined: 2026-10-13*
*Last updated: 2026-10-13 after M007 roadmap creation*
