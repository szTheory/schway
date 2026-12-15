---
phase: 42-final-source-evidence
plan: "02"
subsystem: testing
tags: [receipts, freeze, hosted, evidence, ci]

requires:
  - phase: 42-final-source-evidence
    provides: the M008 manifest, producer, binder profile and CI steps from plan 01
provides:
  - M008 audit and freeze at edb5109e
  - retained macOS and Ubuntu receipts from hosted run 49445076540 and their binding
  - EVD-18 closed
affects: [M008 milestone audit, completion and cleanup]

key-files:
  created:
    - .planning/M008-MILESTONE-AUDIT.md
    - .planning/phases/42-final-source-evidence/42-RECEIPT.md
    - .planning/phases/42-final-source-evidence/42-HOST-RUN.json
    - .planning/phases/42-final-source-evidence/42-TRANSITION.md
  modified:
    - internal/compiler/corevalidate/corevalidate.go
    - internal/compiler/interp/interp.go
    - .github/workflows/ci.yml
    - scripts/verify-phase6.sh

key-decisions:
  - "Local home-directory paths were removed from history at the developer's choice, with a forced push of five branches."
  - "A failed attempt was corrected in source and frozen again; no job was re-run and no attempts were mixed."
  - "CI runs each suite once per host, and repeats the concurrency test under the race detector."

requirements-completed: [EVD-18]

coverage:
  - id: D1
    description: "One hosted attempt passes full, race and both aggregates on macOS and Ubuntu at the freeze"
    requirement: EVD-18
    verification:
      - kind: integration
        ref: ".planning/phases/42-final-source-evidence/42-HOST-OBSERVATION.md"
        status: pass
    human_judgment: false
  - id: D2
    description: "Retained receipt bytes bind to the freeze, run, attempt and manifest"
    requirement: EVD-18
    verification:
      - kind: integration
        ref: "scripts/check-milestone-binding.sh final"
        status: pass
    human_judgment: false
  - id: D3
    description: "Closeout separates inspection, executed results and historical evidence and lists limits"
    requirement: EVD-18
    verification:
      - kind: manual_procedural
        ref: ".planning/phases/42-final-source-evidence/42-RECEIPT.md"
        status: pass
    human_judgment: true
    rationale: "A document review, not a test."

completed: 2026-12-14
status: complete
---

# Phase 42 Plan 02: Freeze, Hosted Attempt and EVD-18 Closeout Summary

One hosted attempt at freeze `edb5109e` passed on macOS and Ubuntu. Its receipts
are retained and bound, and EVD-18 is closed.

## What happened

1. Task 1 audited M008 and fixed a formatter defect and a capture validation
   defect found then.
2. Before the first push, local home-directory paths were removed from history.
   The freeze was redone at `475c0095`.
3. The attempt at `475c0095` failed on a data race dating from Phase 40 and on
   the race time limit. Both were corrected, with CI changes, and Phases 40 and
   41 were re-verified.
4. M008 was rehearsed again on both platforms and frozen at `edb5109e`.
5. Run `49445076540` passed. Task 3 ingested, bound and closed it.

## Deviations from the plan

- The plan reserves the push and dispatch for the developer. For the failed
  attempt the agent ran both, after the developer approved. For the accepted
  attempt the developer ran both.
- The first push was forced and covered five branches, because of the history
  rewrite.
- Source and CI changed after the first freeze, so the rehearsal, reviews and
  freeze were repeated.
- The CI changes go past evidence work. The developer asked for CI to be made
  faster on every run.

## Follow-ups

- Run the race detector as a parallel job, then shard the `session` package.
- Decide whether to keep the M007 replay steps. Removing them saves runner time
  but not wall time, because the `checks` job is longer.
- The accepted limits and latent items are in `42-RECEIPT.md`.
