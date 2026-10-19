---
phase: 38-milestone-receipts
plan: "02"
subsystem: milestone-evidence
tags: [github-actions, receipts, provenance]
requires:
  - phase: 38-01
    provides: Independently reviewed complete-tree freeze1058d299
provides:
  - Actual exact-scope human approval, non-force push and authenticated dispatch
  - One wholly successful same-source same-attempt two-host hosted run
  - Verified private artifact bytes and repository-relative staging binding
affects: [38-03-durable-ingest, M007-audit]
tech-stack:
  added: []
key-files:
  created: []
  modified:
    - .planning/phases/38-milestone-receipts/38-REMOTE-AUTHORIZATION.md
    - .planning/phases/38-milestone-receipts/38-HOST-OBSERVATION.md
key-decisions:
  - Actual user approval covers exactly9commits/41paths at1058d299 with threefalse inputs.
  - Accept all four required jobs and two artifact inventories from39305431405/1 only.
  - Keep four failed attempts historical and complete EVD-17 only in Plan03.
requirements-completed: []
coverage:
  - id: D1
    description: Exact-scope authority and executed dispatch are recorded.
    verification:
      - kind: manual_procedural
        ref: "38-REMOTE-AUTHORIZATION.md actual response i approve and authenticated dispatch39305431405/1"
        status: pass
    human_judgment: false
  - id: D2
    description: Both required host full/race suites and complete aggregates passed in one attempt.
    verification:
      - kind: e2e
        ref: "https://github.com/szTheory/schway/actions/runs/39305431405/attempts/1"
        status: pass
    human_judgment: false
  - id: D3
    description: Hash-equal staged raw bytes and authenticated bounded projection pass the real run-mode checker.
    verification:
      - kind: integration
        ref: "scripts/check-milestone-binding.sh run; .stage-39305431405-1 inputs"
        status: pass
    human_judgment: false
duration: 47min
completed: 2026-10-19
status: complete
---

# Phase38 Plan02: one complete approved hosted attempt

Run39305431405/1 passed all four required jobs at freeze1058d299827867b21f7ef0edeeda9f47fa7e5e76, digest096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a. Both macOS/Ubuntu full and race steps passed; each M007 producer passed106cases/17controls. Exact archive and raw identities are in38-HOST-OBSERVATION.md. The actual user response “i approve” was recorded2026-10-19T18:46:50.115465+00:00 as executor recording time. Push/dispatch history is committed3262bae2; the resulting successful observation accompanies this summary.

## Accomplishments

The approved non-force9commit/41path push targeted the freeze itself. Dispatch used the exact repository/ref/workflow/threefalse inputs. Bounded pre/post IDs selected exactlyone new authenticated matching run. Attempt-specific job and step results, artifact-ID download hashes, regular single-member ZIPs and full raw identities passed. Hash-equal temporary repository-relative copies passed run mode. No hosted retry occurred.

## Deviations and limits

The first local run-mode invocation hit sandbox denial of the default Go cache; direct go-list reproduced it. The unchanged checker passed with the established writable cache. No source change, synthetic result, alternate attempt or partial hosted result is substituted. Earlier four failures remain immutable. Temporary staging is never committed; Plan03 retains only exact relevant bytes and bounded provenance. This summary completes no requirement. EVD-17 remains Pending until actual durable-byte/final-descendant gates.

## Next

Ready for38-03, the planning-only durable ingest. Source/config/index protection remains in force.
