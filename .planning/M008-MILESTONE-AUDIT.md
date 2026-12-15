---
milestone: M008
milestone_name: Composable Byte Scans and File Utilities
audited: "2026-12-14"
source_sha: b9ff679de931848c1cf622728593501563b9b3d6
codedigest: 4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472
status: gaps_found
scores:
  requirements: 13/14
  owner_verifications: 3/3
  phases_at_audit: 3/4
gaps:
  requirements:
    - id: EVD-18
      status: unsatisfied
      phase: "42"
      orphan_kind: expected_unfinished_owner
      evidence: Hosted macOS and Ubuntu full, race and producer receipts and final retained-byte binding are pending.
  integration: []
  flows: []
nyquist:
  compliant_phases: ["39", "40", "41"]
  partial_phases: ["42"]
  not_validated_phases: []
---
<!-- phase42-preparation/1 kind=audit source_sha=edb5109e03e4a61802e1e977b91160425060897a codedigest=4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472 disposition=EVD-18-pending -->

# M008 milestone audit

EVD-18 is the only unsatisfied requirement, and Phase 42 owns it. The milestone
cannot be archived until it closes. No integration or flow gap blocks the freeze.

Who checked: a `gsd-integration-checker` subagent ran the cross-phase check at
`9aa23ec5` and was not repeated after later corrections; `gsd-verifier`
subagents re-verified Phases 40 and 41 after each of them. The orchestrating
session wrote this record from their reports.

## Failed hosted attempt

The attempt at freeze `475c0095` failed on a data race in concurrent file runs,
dating from Phase 40, and on the race time limit. Both are corrected; see
`phases/42-final-source-evidence/42-FAILED-FREEZE-475c0095/RECORD.md`. The
Phase 40 report had marked concurrent runs verified from a run without the race
detector.

## Requirement joins

Phases 39, 40 and 41 each report `passed`. Each ID below is listed in an owning
summary's `requirements-completed` and checked in REQUIREMENTS.md.

| Requirement | Owner | Summary join | Consumer evidence | Disposition |
|---|---|---|---|---|
| APP-15 | 39 | 39-01 D1 | `longest_line` entry through `lib.scan`; public matrices; M008 cases | satisfied |
| APP-16 | 39 | 39-02 D1-D3 | `TestPhase39FileRunOutcomes`, physical cleanup, live boundary and error runs | satisfied |
| REC-01 | 40 | 40-01 D1, 40-04 D2 | `ScanStats` returned and projected by both entries on both engines | satisfied |
| REC-02 | 40 | 40-02 D2, 40-04 D3, 40-05 D3 | checker and peer refusal tests; live product probes | satisfied |
| MOD-08 | 40 | 40-02 D1/D3, 40-04 D5 | both entries import the type and function; a missing type import is refused | satisfied |
| APP-17 | 40 | 40-04 D4 | `longest_line` owner, scan, projection, release, return | satisfied |
| MOD-09 | 40 | 40-04 D1 | two consumers of one `scan`; live mutation; `TestPhase41WCSharedScanIdentity` | satisfied |
| DX-25 | 40 | 40-02 D4, 40-04 D6, 40-05 D1/D2 | diagnostics and `surface --json` probes | satisfied |
| APP-18 | 41 | 41-01 D1, 41-02 D1-D3, 41-03 D2 | `wc` Unit route on the interpreter and both native routes | satisfied |
| APP-19 | 41 | 41-01 D2, 41-03 D1/D4 | `wc` answers against the oracle; imports the shared `scan` | satisfied |
| APP-20 | 41 | 41-01 D3, 41-03 D3 | file errors, broken pipe and failed write on `wc` routes; fault and cap tests | satisfied |
| DX-26 | 41 | 41-04 D1/D2, 41-05 D1-D3 | surface and refusal probes | satisfied, accepted override |
| DX-27 | 41 | 41-04 D3 | `TestPhase41WCCleanCheckoutGuide`, in the M008 controls | satisfied |
| EVD-18 | 42 | none yet | manifest, driver, inventory, binder and CI declarations | pending |

## Flows

The integration check made 264 public runs across the interpreter,
`run --engine=native` and `app run` against an independent Python oracle. The
native `run` route skipped most random inputs. A mutation in `lib/scan.schway`
changed both utilities on both engines. The only mismatch was an empty PATH,
which the surface manifest documents.

## Found and fixed before the freeze

- `format` joined record fields, constructor fields, one-line statements,
  generic field types and a `match` after a statement, producing output that did
  not parse; `evidence` refused multi-field record programs. Fixed in
  `d771f352`, `7f011891` and `4fd5241c`.
- `app run --evidence=events` on `wc` always ended incomplete. Fixed in
  `0007359c` and narrowed in `21d9b506`.
- The guide claimed native output always reports a flush failure. Corrected in
  `dfe7b3cb`.
- Five warnings in the Phase 42 evidence tooling; see `42-REVIEW.md`.

- A local home-directory path was in tracked files and history. All branches
  and local tags were rewritten; see `HISTORY-REWRITE-2026-12-14.md`. Older
  commits stay reachable on GitHub through its pull request refs until GitHub
  Support removes them.

## Disclosed, not fixed

Accepted by the developer and recorded in Phase 41 `deferred-items.md`:

- the Unit-route diagnostic limits behind the DX-26 override;
- three further weak refusal messages;
- native `longest_line` does not check its implicit output write;
- a missing input under `--evidence=events` exits 125, not 65;
- pre-existing gofmt drift.

Not put to the developer:

- `check`, `originvalidate`, `pathoracle` and `cgen` write test witnesses to
  plain package variables, and `reduce` keeps real state in one. Nothing calls
  them concurrently; see Phase 40 `deferred-items.md`.
- The Unit capture validator still accepts a forged callee return without
  `function.called`, and a final `function.failed` beside a `returned` outcome.
  Value-returning applications already accept these shapes.
- A scalar-loop product tail with a `U64` parameter is refused with misleading
  "missing fields" and "already-bound local" messages.
- A match arm with a payload value formats with `(v)` on the next line. It still
  parses.
- The same validator assumes the last event belongs to the entry invocation: a
  forged document with a valued entry return followed by a Unit return from a
  different root invocation validates.
- An own-line comment after a generic record field formats as a trailing
  comment. Tokens are preserved.
- `lib/longest_line.schway` has no shipped consumer; only tests use it.
- `format --check` reports three of the four tracked `longest_line` and `wc`
  sources as non-canonical. The formatter fixes did not change their output.

## Claim limits for the receipt

- M008 case rows are printed from manifest values after their linked tests pass.
  The driver does not build or run `longest_line` or `wc` itself.
- Forged raw and origin identity, loader type-import identity and syntax
  refusals run only in the hosted `go test` and race steps.
- Local Linux rehearsal is arm64 only. No full or race suite has run locally on
  this source.
- CI no longer repeats the suite, race detector and vet inside the Phase 6 step.
  The `checks` job runs them on the same host and commit.
