# Requirements: M009 Honest Outcomes and Faster Feedback

**Defined:** 2026-12-14
**Core Value:** Give an AI agent and a human reviewer the shortest reliable path
from intent to sound, reproducible evidence without wasting iteration time or
hiding runtime costs.

## M009 Requirements

### Hosted feedback

- [x] **CI-01**: A contributor gets race and ordinary test results from separate
  jobs on each host, and a suite job that runs without the native toolchain
  requirement fails a check.
- [x] **CI-02**: A contributor can read the aggregate step logs without the long
  control-events hex lines. CI-04 removes the only steps that print them, so no
  artifact of current source carries them; M007 and M008 are rechecked at their
  tags.
- [x] **CI-03**: A contributor gets `session` results from parallel shards, and
  the run fails when a test is dropped, run twice, newly skipped or missing
  because a shard reported nothing.
- [x] **CI-04**: A contributor no longer waits for closed-milestone receipts to
  replay, and every process case and control root they ran still runs in a suite
  job.
- [ ] **CI-05**: The maintainer can compare wall time and queue time of two green
  hosted runs of the new layout with run 49445076540. The goal is under 20 minutes
  wall; a miss is reported, not hidden.

### Honest outcomes

- [ ] **EMIT-01**: A maintainer can change emitted C on purpose by regenerating
  one golden and reviewing its diff, with the retired historical goldens listed
  by what each one guarded and where that guard now lives.
- [ ] **OUT-01**: A user running a native program that returns `U64` gets exit 3
  and `unable to write application output` when stdout refuses or loses the
  bytes, through `app run`, `run --engine=native` and the built binary.
- [ ] **OUT-02**: A user sees the output-limit message and exit 65 only when the
  output limit is exceeded, never for a failed or short write.
- [ ] **OUT-03**: A script running with `--evidence=events` receives the
  program's own nonzero exit status, and an incomplete capture is still reported
  on stderr.

### Checked programs build

- [ ] **BLD-01**: A program that `check` accepts with identical operands, such as
  `y = y`, `y < y` or `y == y`, builds natively and gives the interpreter's
  answer, for every scalar operator and for both `let` and `var`.
- [ ] **BLD-02**: An author who puts a statement between a scan loop and its
  record constructor is told the file, line and statement, and is shown an
  accepted form.

### Final evidence

- [ ] **EVD-19**: A reviewer can read one receipt for a single source revision
  showing that macOS and Ubuntu passed the ordinary, race and shard-completeness
  jobs, with the run id, commit and code digest.

## Deferred

| Item | Why it waits | What would bring it back |
|---|---|---|
| `text_check PATH` with a failing exit statement | The check itself is largely make-work, and the statement is a new core operation | M010 consumer selection |
| Bounded `key=value` checker, JSON validator | No named consumer or schema | A real tool needs one |
| Literal fields in record constructors | No program in this milestone needs it | Repeated authoring friction |
| Weak or mislocated messages on refused file-route programs | They refuse correctly | A diagnostics pass, or a consumer blocked by one |
| `app verify` for file and `Unit` entries | Fails closed; a scope limit | A consumer needs it |
| Forged `Unit` capture documents | Needs control already past the trust boundary | Captures cross a trust boundary |
| Unsynchronized test witnesses and the `reduce` package variable | No concurrent caller | Concurrent compilation |
| Phase-directory archival and gofmt drift | Housekeeping with no user effect | A quick task |

## Out of Scope

| Item | Reason |
|---|---|
| New language surface | This milestone repairs and speeds what exists |
| New dependencies | Standard library only |
| A new milestone binder or evidence framework | The last phase records one receipt |
| Rechecking M008 against new source | M008 is rechecked only at tag `vM008` |

## Traceability

| Requirement | Phase | Status |
|---|---|---|
| CI-01 | Phase 43 | Complete |
| CI-02 | Phase 43 | Complete |
| CI-03 | Phase 43 | Complete |
| CI-04 | Phase 43 | Complete |
| CI-05 | Phase 43 | Pending |
| EMIT-01 | Phase 44 | Pending |
| OUT-01 | Phase 44 | Pending |
| OUT-02 | Phase 44 | Pending |
| OUT-03 | Phase 44 | Pending |
| BLD-01 | Phase 45 | Pending |
| BLD-02 | Phase 45 | Pending |
| EVD-19 | Phase 46 | Pending |

**Coverage:**
- M009 requirements: 12 total
- Mapped to phases: 12
- Unmapped: 0
