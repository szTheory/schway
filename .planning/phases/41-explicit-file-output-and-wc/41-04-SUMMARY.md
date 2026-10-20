---
phase: 41-explicit-file-output-and-wc
plan: "04"
subsystem: compiler/tooling
tags: [unit-output, file-applications, wc, diagnostics, clean-checkout, validation]

# Dependency graph
requires:
  - phase: 41-03
    provides:
      - "Bounded Unit file-output behavior and independent transport/cleanup observations."
      - "Shared scanner identity and source admission evidence for both utilities."
provides:
  - "Installed discovery for the bounded Unit file-output route and its refused neighbors."
  - "Locatable Unit-route diagnostics with checked, minimal corrections."
  - "Executable tracked-checkout guide for wc and longest_line on both public engines."
affects: [phase-41-verification, phase-42-host-validation, installed-cli-discovery, compiler-diagnostics]

# Actuals measured from the realized diff and persisted plan ledger.
actuals:
  tokens: 18693
  tasks: 3
  commits: 6
plan_head_before: d4484a3e9c086f0b4ebcf91d00c471a75b7c3bd2
plan_head_after: ad8ed29cee67b9b4a208477c31803cea29b62200

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Installed capability descriptions are pinned to independent accepted/refused facts and runnable public witnesses."
    - "Marked guide commands and literal expected tuples run in a checkout copied only from git ls-files."

key-files:
  created:
    - cmd/schway/main_phase41_discovery_test.go
    - cmd/schway/main_phase41_diagnostics_test.go
    - cmd/schway/main_phase41_guide_test.go
    - examples/longest_line/README.md
    - testdata/phase41/diagnostic-examples.md
    - .planning/phases/41-explicit-file-output-and-wc/41-04-03-red-evidence.json
    - .planning/phases/41-explicit-file-output-and-wc/41-04-02-red-evidence.json
    - .planning/phases/41-explicit-file-output-and-wc/41-04-01-red-evidence.json
    - .planning/phases/41-explicit-file-output-and-wc/41-04-01-installed-red-evidence.json
  modified:
    - internal/compiler/surfacemanifest/manifest.go
    - internal/compiler/surfacemanifest/manifest_phase40_product_test.go
    - internal/compiler/check/check.go
    - internal/compiler/syntax/parser.go
    - scripts/verify-phase41.sh
    - testdata/phase41/required-subjects.json

key-decisions:
  - "Describe the implemented finite Unit route and its staging refusals without adding a surface schema key or widening admission."
  - "Pair each locatable refusal with a short correction that passes the actual checker."
  - "Keep the user guide's output, file-error, byte, and signal expectations literal and run them on both public engines."
  - "Document the approved D-07 SIGPIPE boundary without changing production signal policy or generalizing beyond tested launch paths."

patterns-established:
  - "Clean-checkout guide validation stages new tracked inputs before git-ls-files copying and checks generated paths against git check-ignore."
  - "Guide text states measured local behavior and names the remaining cleanup, transport, and host limits."

requirements-completed: [DX-26, DX-27, APP-18, APP-19, APP-20]
coverage:
  - id: D1
    description: "Installed discovery describes the Unit route and refused neighbors and executes a public interpreter/native witness."
    requirement: DX-26
    verification:
      - kind: integration
        ref: "bash scripts/verify-phase41.sh 41-04-01"
        status: pass
    human_judgment: false
  - id: D2
    description: "Short refused examples report exact source facts and their minimal corrections pass the checker."
    requirement: DX-26
    verification:
      - kind: unit
        ref: "bash scripts/verify-phase41.sh 41-04-02"
        status: pass
    human_judgment: false
  - id: D3
    description: "The tracked guide runs both utilities on both engines and matches fixed normal, empty, missing, and over-cap tuples."
    requirement: DX-27
    verification:
      - kind: e2e
        ref: "bash scripts/verify-phase41.sh 41-04-03"
        status: pass
    human_judgment: false

# Metrics
duration: 21min
completed: 2026-10-20
status: complete
---

# Phase 41 Plan 04: Discover and diagnose file output Summary

**Installed discovery and locatable diagnostics now lead developers to a tracked clean-checkout guide that runs `wc` and `longest_line` on both engines with exact byte and error results.**

## Performance

- **Duration:** 21 minutes, measured from the first task RED commit as the plan-start proxy.
- **Started:** 2026-10-20T20:55:12Z (plan-start proxy: first task RED commit)
- **Completed:** 2026-10-20T21:15:51Z (last task commit)
- **Tasks:** 3
- **Files modified:** 16 unique paths, including RED evidence.

## Accomplishments

- Added an installed surface description for the finite Unit file-output family, the retained U64 decimal-plus-LF behavior, current bounds, and compiler staging refusals. Its controls use independently authored facts and a runnable public witness.
- Added short multiline refusal examples that point to the offending token/form and show minimal corrections accepted by the actual checker.
- Added `examples/longest_line/README.md` and a clean tracked-source test. Its marked commands build both apps, execute normal/empty/missing/over-cap input cases through interpreter and native engines, check accepted/refused examples, enforce literal tuple results, and keep artifacts in ignored `.schway` paths.
- Kept the public signal observations at the approved D-07 boundary: direct native EPIPE behavior is distinct from Go 1.24 public CLI signal status 141 and from evidence-wrapper status 125. No production signal policy was added.

## Verification Evidence

| Task | Exact command | Result |
| --- | --- | --- |
| 41-04-01 | `bash scripts/verify-phase41.sh 41-04-01` | Passed 10 exact subjects across manifest and installed CLI packages; the tracer verification gate reran and passed. |
| 41-04-02 | `bash scripts/verify-phase41.sh 41-04-02` | Passed 26 exact diagnostic/example subjects. |
| 41-04-03 | `bash scripts/verify-phase41.sh 41-04-03` | Passed 33 exact subjects, including `TestPhase37GuideCleanCheckout`; both utilities, both engines, file errors, checked repair, independent controls, ignored artifacts, and unchanged tracked-source hashes. |

The Task 41-04-03 RED evidence records the new root failing because its planned guide was absent. The final verification used the fixed `/tmp/ai-lang-verification-gocache`; Go's default cache location was not writable in this sandbox.

## Task Commits

1. **Task 1 RED: installed Unit route surface controls** — `b4801ffa` (`test`)
2. **Task 1 GREEN: installed Unit route discovery** — `eff540cd` (`feat`)
3. **Task 2 RED: diagnostic examples gate** — `ffa6497d` (`test`)
4. **Task 2 GREEN: locatable Unit diagnostics** — `cb070ea5` (`feat`)
5. **Task 3 RED: clean-checkout utility guide gate** — `4d075406` (`test`)
6. **Task 3 GREEN: executable two-utility guide** — `ad8ed29c` (`feat`)

The measured plan range is `d4484a3e9c086f0b4ebcf91d00c471a75b7c3bd2..ad8ed29cee67b9b4a208477c31803cea29b62200` (6 commits). The separate SDK metadata commit follows the summary and state updates.

## Files Created/Modified

- `internal/compiler/surfacemanifest/manifest.go`, `manifest_phase40_product_test.go`, and `manifest_phase41_unit_test.go` — installed route facts and independent drift controls.
- `cmd/schway/main_phase41_discovery_test.go`, `main_phase41_diagnostics_test.go`, and `main_phase41_guide_test.go` — public discovery, diagnostic examples, and clean-checkout execution controls.
- `internal/compiler/check/check.go` and `internal/compiler/syntax/parser.go` — exact offending-field/form diagnostics for the planned refused neighbors.
- `testdata/phase41/diagnostic-examples.md`, `testdata/phase41/required-subjects.json`, and `scripts/verify-phase41.sh` — tracked examples and exact bounded verification inventories.
- `examples/longest_line/README.md` — runnable two-utility guide with literal tuple and boundary documentation.
- `.planning/phases/41-explicit-file-output-and-wc/41-04-{01,02,03}-red-evidence.json` — task RED records.

## Decisions Made

- Keep route discovery aligned with the compiler's finite checked family; refused entry control flow, extra effects/calls, live-owner output, post-release view use, and authority-bearing products remain staging limits.
- Keep the CLI diagnostic contract locatable and actionable while preserving admission rules.
- Use the established ignored `.schway` output convention and the shared `file_bytes.bindings.json` manifest; do not add a new wc subcommand or dependency.
- Preserve the approved D-07 signal results as observations of the tested direct-child and Go public-CLI boundaries.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Corrected the guide test's marked-fence parsing and exact prose matching**
- **Found during:** Task 3 (clean-checkout guide)
- **Issue:** Setup-name attributes can contain hyphens, and Markdown line wrapping split required boundary phrases.
- **Fix:** Accept hyphens in marked attributes and compare required prose after whitespace normalization.
- **Files modified:** `cmd/schway/main_phase41_guide_test.go`
- **Verification:** `bash scripts/verify-phase41.sh 41-04-03` passed all 33 exact subjects.
- **Committed in:** `ad8ed29c`

**2. [Rule 1 - Bug] Made expected result rows valid Go literals**
- **Found during:** Task 3 (guide-test compile)
- **Issue:** Raw Go strings cannot contain Markdown backticks used by the table rows.
- **Fix:** Use escaped ordinary strings for the independently authored literal tuples.
- **Files modified:** `cmd/schway/main_phase41_guide_test.go`
- **Verification:** The test compiled, and the final exact task verification passed.
- **Committed in:** `4d075406`

**3. [Rule 1 - Bug] Matched the guide test to the public build command's success output**
- **Found during:** Task 3 (clean-checkout guide)
- **Issue:** Native builds emit `built <output-path>` followed by LF; the test initially expected empty stdout.
- **Fix:** Assert the independent literal build-success line for each output path.
- **Files modified:** `cmd/schway/main_phase41_guide_test.go`
- **Verification:** `bash scripts/verify-phase41.sh 41-04-03` passed all 33 exact subjects.
- **Committed in:** `ad8ed29c`

**Total deviations:** 3 bounded Rule 1 test-harness fixes. No runtime admission, production signal behavior, dependency, or architecture was changed.

## Issues Encountered

The sandbox denied writes to Go's default user cache. Using the repository's fixed verification cache under `/tmp` allowed the bounded package compile and exact task runners to execute. No verification group remains unrun.

At closeout, the SDK requirement readiness gate returned all five plan IDs ready. `requirements.mark-complete` updated DX-26/DX-27 traceability to Complete and reported APP-18/19/20 already complete, but `write_set_complete` was false because the checkbox matcher returned `applied: false` for every bold-ID checkbox. Per project instructions, the requirement formatting and SDK were left untouched; the checkbox surface still needs its normal owner to reconcile it. `state.update-progress` also declined because this STATE.md has no body `Progress:` line; the SDK left its frontmatter progress percentage unchanged.

## User Setup Required

None. Native guide execution uses the project's installed Clang requirement; no external service or secret is needed.

## Next Phase Readiness

Plan 04's discovery, diagnostics, and local guide evidence are ready for the parent-owned Phase 41 goal verification. The roadmap remains `In Progress` and Phase 41's phase checkbox remains open until that verification. The requirement traceability row is complete for DX-26/DX-27, but their checkbox surfaces did not update; do not treat the SDK write set as fully applied. Phase 42 still owns final-source and macOS/Linux host evidence. The plan's descriptor-less prohibition and concurrency/interruption backstops remain unverified; this summary does not convert them into broader cleanup, signal, concurrency, or portability guarantees.

---
*Phase: 41-explicit-file-output-and-wc*
*Completed: 2026-10-20*
## Self-Check: PASSED

- All created guide, test, examples, and RED-evidence files exist on disk.
- All six task commits are ancestors of the current plan head `ad8ed29c`.
- The persisted plan ledger measures 6 task commits from `d4484a3e` through `ad8ed29c`; the final SDK metadata commit is separate.
- The source scan found no newly introduced TODO/FIXME/placeholder stub patterns, and the plan verification groups all passed.
