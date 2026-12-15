# Phase 43: CI feedback - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-14
**Phase:** 43-CI feedback
**Areas discussed:** Closed-milestone replays

---

## Closed-milestone replays

| Option | Description | Selected |
|--------|-------------|----------|
| Remove them outright | Least wiring. CI-02 is met by removal, with no new artifact. Rechecking means checking out the tag | |
| Manual dispatch only | Opt-in run keeps quiet logs and the artifact; more upkeep; CI-04 reworded | |
| Keep M008 until M009 ends | M008 stays checked against new source; CI-04 partly met | |
| You decide | Claude picks and records the reason | ✓ |

**User's choice:** You decide
**Notes:** Claude chose "Remove them outright". CI-02 and roadmap criterion 2 were reworded.

---

## Claude's Discretion

Closed-milestone replays.

## Deferred Ideas

None

## Decided autonomously

[auto] [Jobs] — Q: "How are suite jobs laid out?" → Selected: "Separate ordinary and race jobs, sharded session" (reversible technical — decided autonomously: workflow edit only)
[auto] [Shards] — Q: "How is lost coverage ruled out?" → Selected: "go test -list discovery plus fan-in check" (reversible technical — decided autonomously: one script and one job)
[auto] [Cache] — Q: "What happens to the setup-go cache?" → Selected: "Turn it off" (reversible technical — decided autonomously: one line per job)
[auto] [Receipts] — Q: "Which steps count as closed-receipt replays?" → Selected: "phase27, phase32 default, M007, M008" (reversible technical — decided autonomously: a revert restores any step)
[auto] [Order] — Q: "What is the order inside the phase?" → Selected: "Quiet and profile, split, shard" (reversible technical — decided autonomously: ordering only)
