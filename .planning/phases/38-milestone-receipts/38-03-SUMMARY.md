---
phase: 38-milestone-receipts
plan: "03"
subsystem: milestone-evidence
tags: [durable-receipts, source-binding, planning-only]
requires:
  - phase: 38-02
    provides: Authenticated complete39305431405/1 and exact artifact bytes
provides:
  - Exact retained Linux/macOS raw logs and bounded same-attempt provenance
  - Final-source acceptance after the actual planning-only ingest commit
  - Current source-grounded consumer and seed transition
  - EVD-17 completion supported by copied-byte and actual-descendant gates
affects: [M007-audit, next-milestone-contracts]
tech-stack:
  added: []
key-files:
  created:
    - .planning/phases/38-milestone-receipts/38-HOST-RUN.json
    - .planning/phases/38-milestone-receipts/38-HOST-UBUNTU.log
    - .planning/phases/38-milestone-receipts/38-HOST-MACOS.log
    - .planning/phases/38-milestone-receipts/38-RECEIPT.md
    - .planning/phases/38-milestone-receipts/38-TRANSITION.md
  modified:
    - .planning/phases/38-milestone-receipts/38-VALIDATION.md
    - .planning/phases/38-milestone-receipts/38-FREEZE.json
    - .planning/REQUIREMENTS.md
    - .planning/PRODUCT-ROADMAP.md
    - .planning/LANGUAGE-MATURITY.md
key-decisions:
  - Retain unmodified artifact log bytes and bounded provenance, with no job environment dump.
  - Resolve actual HEAD after each commit and preserve freeze/source/config/history authority.
  - Keep original preparation marker and execution revisions; update only the validation byte-hash link.
  - Retain all four failed histories and the descriptor-less transparency item as flagged-unverified.
requirements-completed: [EVD-17]
coverage:
  - id: D1
    description: Exact versioned raw logs and bounded provenance bind one complete hosted attempt to the frozen source.
    requirement: EVD-17
    verification:
      - kind: e2e
        ref: "38-HOST-RUN.json; GitHub39305431405/1 all four required jobs"
        status: pass
      - kind: integration
        ref: "scripts/check-milestone-binding.sh final with durable38-HOST paths"
        status: pass
    human_judgment: false
  - id: D2
    description: Actual postcommit planning descendant and protected configuration pass source and ingest-history gates.
    requirement: EVD-17
    verification:
      - kind: integration
        ref: "phase38 final status=pass candidate=9fc7f4a09a0df12de13ba2391891a26451997012; repeated after later commits"
        status: pass
    human_judgment: false
duration: 5min
completed: 2026-10-19
status: complete
---

# Phase38 Plan03: retained same-source two-host evidence

Exact raw M007 logs from39305431405/1 are retained and source-bound at freeze1058d299827867b21f7ef0edeeda9f47fa7e5e76, digest096798cfa201b78eeb919e73783a30e2dad40ad9e2b6907dee1300f82f39e46a. Both hosts passed full/race checks and complete aggregates; each producer passed106cases/17controls/797 required event names.38-RECEIPT.md and38-HOST-RUN.json retain precise program/optimization/provenance/byte scope.

## Accomplishments and task history

1. Ingest entry was actual9381028a6089adf3ddada05bed0da9e217af1ac4 before durable edits. Both copied raw hashes/counts matched private authenticated downloads; final mode passed against exact durable filenames. No temporary stage was committed.
2. Commit9fc7f4a retains only the7planning evidence/transition/living-document paths. Actual postcommit final gate passed candidate9fc7f4a09a0df12de13ba2391891a26451997012. Three complete capability rows and scoped dormant-seed dispositions are in38-TRANSITION.md; next runnable gains remain proposed wc/longest_line shared module, then bounded key=value consumer. No future requirement was promoted.
3. Validation records all8tasks covered with no missing/partial gap, actual authorization and host/byte/source checks. Only its preparation SHA link changes in FREEZE; the actual freeze/digest/manifest/config/authority and original marker/execution identities remain fixed. Canonical EVD-17 completion follows these gates. Final mode is repeated after this summary/lifecycle commit and every later report/completion commit; any failure restores Pending and halts advancement.

## Limits and deviations

No source, fixture, test, workflow, script or dependency changed. Protected workspace config, lock/cache and private sibling remain excluded. The earlier local cache denial was corrected using the established writable cache, without a hosted retry or source change. Four failed archives stay immutable and historical; earlier summaries retain empty completion arrays. The descriptor-less scope-transparency prohibition remains flagged-unverified for independent final claim review, with no invented mechanical test or dismissal. Receipts support named consumers only; they do not establish hermeticity, signed provenance, universal correctness, general physical cleanup, human readability or latency distributions.

## Next

All3plans have execution summaries. Required final security, code review, goal verification, metadata freshness and actual-final-HEAD checks run before phase completion. M007 is not archived by this plan.
