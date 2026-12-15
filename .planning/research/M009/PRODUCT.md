# M009 product and language recommendation

**Researched:** 2026-12-14. **Lens:** product, language design, DX.
**Method:** source inspection plus small probes with a CLI built from the current tree
into a scratch directory (`check`, `build`, `run`, `app run`). No test suite was run.
No repo source was changed.

## Recommendation

**M009: programs that can say no.** Ship `text_check PATH`, a file-hygiene gate over
the repo's own shell scripts, `.schway` sources, CI workflow and `go.mod`, let it
return a failing exit status, and fix the accept-then-fail defects found on the way.

```text
$ text_check scripts/codedigest.sh
0 0 0 0            # NUL bytes, CR bytes, lines with trailing space/tab, missing final LF
$ echo $?
0                  # 1 when any count is nonzero, after the counts are written
```

The only new language form is one statement in the `Unit` file route.

## Is there a real consumer?

**Nothing the repo already does is within reach of today's language.** What I checked:

| Candidate consumer | Real today? | Why it is or is not usable |
|---|---|---|
| `scripts/check-receipts.sh` reading `testdata/receipts/*.manifest` as `key=value` | Yes, it is the one in-repo key=value reader | `M008.manifest` is 158,661 bytes and `M007.manifest` 85,283; the file cap is 65,536. The gate also reads two logs, compares strings and takes three paths. A Schway program takes one path. |
| `*.expected.json`, `*.bindings.json` | Yes, read by Go | No gap for a Schway validator to fill; 20 of 373 tracked JSON files exceed the cap. |
| Planning state JSON | Read by external Node tooling | Outside this repo's build. |
| `codedigest.sh` | Yes | SHA-256 over a `git ls-tree` stream; wrong shape. |
| Whole-tree text hygiene | **No script or CI step found** that does it | A new consumer, not an existing one. All 198 target files are under the cap. |

So `text_check` is a credible consumer that M009 would create, inside the project's
own CI. It is modest. It is not something the repo was already missing loudly: all
198 files are clean today. Its value is that a Schway program becomes load-bearing:
if the compiler regresses, CI notices through a program the project uses.

A side finding for the receipts owner: `mf_get` in `check-receipts.sh` takes the
first match (`sed -n '1p'`), so a duplicated `programs=` or `controls=` line is
silently ignored. Fix that in shell if wanted; it does not justify a Schway checker.

## What the current source admits

Verified by probe:

1. **The scan and output parts of `text_check` already run.** A new `lib.text` scan
   plus a `wc`-shaped entry passed `check` and printed `1 1 0 1` on interpreter and
   native for a file with CR, NUL, trailing space and no final LF. `build` and
   `app run` work too. Only the failing exit status is missing.
2. **One ordinary line after the loop breaks it.** `trailing = trailing + blank`
   (or even `let extra = blank`) between the loop and the constructor is refused as
   `core.product_control_flow_refused`, at `[0:0]`, naming an internal operation ID.
   `validPostLoopProductTail` in `corevalidate.go` requires the tail block to hold
   exactly construct and return. Wrapping the statement in `if ... {} else {...}`
   creates a join block and passes. `lib/scan.schway` happens to have that shape.
3. **`check` passes, native `build` fails**, in three forms:
   - `y = y` gives clang `-Werror,-Wself-assign`;
   - `if y < y` and `if y == y` give `-Werror,-Wtautological-compare`.
   The user sees a clang error pointing into generated `program.c`. The no-op
   assignment case was noticed in Phase 39 and worked around in source. `y < 0`,
   `x & x`, `x % x` and an unused `let` built. Other warning classes are unprobed.
4. **The `Unit` entry cannot branch or compute.** `if` is refused; after the
   consumer call only field projections and writes are allowed; `defect` after a
   write is refused. There is no way to fail on a finding. All logic has to live in
   the scan and come back as `U64` fields.
5. **Refused as expected:** `>`, `-`, `else if`, two parameters, literal record
   fields. `else {}` is admitted.

From source and planning records, not re-probed: native `longest_line` does not check
its implicit write and can exit 0 (Phase 41 deferred items).

## Decisions

| Decision point | Recommendation | Why | Reopen when |
|---|---|---|---|
| Program | `text_check PATH` | Runs today except for the verdict; one path, under the cap, has an independent oracle | A named tool needs a real config or JSON schema |
| `key=value` checker | Not M009 | The only consumer is blocked by size, input count and string comparison. Inventing a config file to check is backwards. | A tool gains a config under 64 KiB |
| JSON validator | Not M009 | No schema or consumer; needs nesting state the language makes very costly with no functions of two arguments | A named schema exists |
| Literals in record constructors | Not M009 | `text_check` builds its record from locals, so it gets no user from this milestone | A second authoring session hits it |
| Native `longest_line` write failure | **In**, Phase 44 | A program that reports success after losing output is a wrong answer | n/a |
| Verdict form | `reject_if_nonzero(local)`: last statement of a `Unit` file entry, at most once; 0 exits 0, nonzero exits 1 after writes are flushed | Needs no entry branching, `>` or exit-code table. Matches the 0 ok / 1 finding / above 1 trouble habit of [POSIX grep](https://pubs.opengroup.org/onlinepubs/9799919799/utilities/grep.html) | A consumer needs two distinct finding classes |
| Accept-then-fail | Fix the emitter so admitted self-operand forms compile | The checker's yes should mean buildable. Do not add source refusals for legal no-ops. | n/a |
| Post-loop refusal | A located source diagnostic that names the statement and shows the working shape; **do not** widen admission | Widening touches several independent validators; the message is the smaller fix | A second scan needs the same workaround |

Rejected verdict forms: arbitrary `exit(n)` (collides with 2, 3, 64 and 65);
`main -> U64` as exit status (changes what existing programs mean); a `defect`
(abort-like, skips release); compare stdout in a shell wrapper (works with no
language change, but every caller must then reimplement the verdict).

## Phase breakdown and requirements

Three phases, about 2 / 3 / 1 plans. Treat 8 plans as the point for a scope review.
Each feature phase ends runnable. Estimates are unvalidated.

### Phase 43: `text_check` reports, and accepted programs build

- **TXT-01** `text_check PATH` prints `NUL CR TRAILING UNTERMINATED` and LF on both
  engines. Definitions: count of byte 0; count of byte 13; count of LF-terminated
  lines whose last byte before LF is 32 or 9; 1 if nonempty and the last byte is not
  10, else 0. A CR before LF counts as CR, not as trailing space. An unterminated
  final line adds nothing to `TRAILING`. Empty file prints `0 0 0 0`.
- **TXT-02** Hand-written expected answers for: empty, lone LF, CRLF, NUL, space
  before LF, tab before LF, interior tab, unterminated, 65,536 bytes; 65,537 bytes,
  missing file and directory give the existing `FileError` outcomes. At least one
  reached wrong-result mutant per counter.
- **FIX-01** `y = y`, `y < y` and `y == y`, for `let` and `var` names, build and
  agree with the interpreter. A test enumerates every scalar operator with identical
  operands and requires that `check` pass implies `build` pass.
- **FIX-02** A statement between a scan loop and its constructor is refused with the
  source file, line, the statement's span and the accepted alternative. No `core.*`
  code at `[0:0]` is reachable from parseable source for this form.

### Phase 44: verdicts and honest output

- **VER-01** `reject_if_nonzero(x)` on a `U64` local is accepted only as the last
  statement of a `Unit` file entry. All other placements, a second occurrence, a
  literal or non-U64 operand get located refusals. `format` and
  `surface --json` describe it.
- **VER-02** Exit 0 when `x` is 0. Exit 1 when nonzero, with the same stdout and
  empty stderr. A failed write or flush exits 3 and wins over 1. Acquisition failure
  stays 65. The owner is released exactly once on every path.
- **VER-03** `run --engine=interpreter`, `run --engine=native`, `app run` and the
  built binary give the same tuple. The README exit table gains a named
  `ProgramRejected = 1`, pinned to `exitcode` like the other rows.
- **VER-04** Native `longest_line` with stdout refusing bytes exits 3, matching the
  interpreter and `wc`.
- **GATE-01** `text_check` exits 1 for any nonzero count. A script builds it once and
  runs it over tracked `*.sh`, `*.schway`, `*.yml` and `go.mod`, printing each failing
  path with its counts. It fails on a nonzero status of any kind, and on an empty file
  list. It runs in the existing CI guard step.
- **GATE-02** A seeded CRLF file and a seeded unterminated file make the script fail.
  A second implementation (short awk or Go in the test) agrees with `text_check` on
  every tracked target.
- **DOC-01** An executed clean-checkout guide, including `text_check A && echo clean`.

### Phase 45: final evidence

- **EVD-19** The existing two-host freeze, receipt and digest tooling covers
  `text_check`, its exit statuses and all M008 subjects. No new evidence machinery.
  Run `-race` in Phases 43 and 44 wherever a test starts goroutines, per the Phase 42
  lesson.

## Adversarial pass

**"This is a make-work consumer."** Largely fair for hygiene alone:
`git diff --check` against the empty tree already finds trailing whitespace,
`schway format --check` exists for `.schway` (though 19 of 26
tracked example files did not pass it in my loop, cause not examined), and awk could do the rest in ten lines.
The case is dogfooding plus the verdict form, not the check. If the user wants only
external value, no candidate on record has it, and the honest alternative is a
defects-only milestone (FIX-01, FIX-02, VER-04) of two phases.

**"You are picking the program the compiler already runs."** Yes, deliberately.
M008 shows that widening routes is expensive (2+5+5 plans in Phases 39-41 for two
utilities). This spends the budget on one new form and on reliability. The cost is
that it does not move toward parsing, strings, arity-N or general branching. M010
should, and needs its consumer named during M009.

**"One builtin is not as small as it looks."** It adds a core operation, so `check`,
`corevalidate`, `originvalidate`, `pathoracle`, `interp`, `cgen`, formatter, surface
manifest, exit table and `run` route mapping are all affected. Plan it as such. If
that estimate exceeds three plans, cut to printing counts plus a shell comparison and
keep the defect fixes.

**"Another special form for another special route."** True. `reject_if_nonzero`
is narrow and would become redundant once entries can branch and return a typed
error. State that in the decision record so it is not grown into `exit(n)`.

**"Put the gate in CI and a compiler bug blocks all work."** A red gate from a
toolchain regression is the intended signal, but the script must print whether the
build or the check failed. Keep it in one step that can be disabled in one line.

### Footguns

- The inner `else {}` blocks are mandatory and the post-loop rule is invisible;
  authoring the scan will hit FIX-02 before the fix lands.
- `TRAILING` excludes the unterminated last line. `UNTERMINATED` already fails it,
  but say so in the guide.
- Markdown is out of scope: trailing double space is meaningful, and 25 tracked
  files exceed the cap. Do not raise the cap for this.
- Go files are out of scope: `gofmt` owns them.
- A file of fixtures that intentionally holds CR or NUL would fail the gate. None of
  the current targets does; if one appears, list the exclusion in the script.
- Exit 1 is already named for `schway-repair`, and `app run` passes child statuses
  through, so document the domain.
- Changes under `examples/` and `scripts/` move the code digest and the live source
  inventories. Run the Inventory, Groundedness, Reconciliation and
  ValidationLifecycle selections in the owning phase.

### Leave out

Key=value and JSON parsing; literal record fields; `>`, `-`, `!=`, `else if`,
`&&`; arity-N; entry-level branching or arithmetic; multiple paths, globbing or
stdin; strings; line numbers in findings; admitting post-loop statements; a higher
file cap; any new dependency.

## Comparison with other languages

This did not change the answer. A brief search found no primary account of how Zig,
Hare or Gleam picked early programs, so no claim is drawn from them. The one external
convention used is the grep exit-status contract cited above.

## Confidence and gaps

- **High:** the probe results (language admits, refusals, three build failures).
- **Medium:** consumer assessment; I searched `scripts/` and CI, not every test.
- **Low:** plan counts.
- **Probe scope:** the built probe binary ran over all 198 tracked targets; every
  one printed `0 0 0 0` and exited 0.
- **Not checked:** how `schway run` file routes classify a child exit 1, and
  whether other checker-admitted forms trip `-Werror`.
