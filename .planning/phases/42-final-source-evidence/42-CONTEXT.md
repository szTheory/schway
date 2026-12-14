# Phase 42: Final-source evidence - Context

**Gathered:** 2026-12-14
**Status:** Ready for planning
**Mode:** Autonomous; evidence infrastructure phase, discussion skipped

<domain>
## Phase Boundary

Bind accepted evidence for the two M008 utilities and the inherited pinned
programs to one final source (EVD-18), per the ROADMAP Phase 42 goal and its
three success criteria. No language, compiler or surface widening.

</domain>

<decisions>
## Implementation Decisions

### Claude's Discretion
How the M008 producer inventory and its missing, extra and duplicate controls
are built, using the existing freeze, receipt and digest tooling.

### Fixed by earlier decisions
- Order: build and check the inventory cheaply, run the M008 milestone audit and
  resolve blocking gaps, then freeze the source, then run hosted evidence.
- Push and workflow dispatch are the developer's actions. The plan stops at a
  checkpoint with the exact commands; no agent performs them.
- Full and race suites run on hosted CI. The two local full runs approved on
  2026-12-14 are used up.
- A failed or partial attempt never passes by mixing receipts; a deterministic
  correction needs a new freeze.
- Accepted limit: the Unit-route diagnostics in Phase 41 `deferred-items.md`.
  It stays a disclosed limit and is not fixed here.
- Plan allocation target: 2.

</decisions>

<code_context>
## Existing Code Insights

- `.github/workflows/ci.yml` runs on `workflow_dispatch`; jobs include
  `checks` (matrix) and `evidence-aggregate`.
- `scripts/check-freeze.sh`, `scripts/check-receipts.sh`,
  `scripts/codedigest.sh`, `scripts/check-milestone-binding.sh` and
  `scripts/evidence-run-record.sh` are the tooling to reuse.
- Phase 38 is the precedent for freeze, pre-freeze review and retained receipts.
- Phases 39-41 had drifted repository-wide guards because only phase-local tests
  ran: cheap local guard, surface and identity selections must pass before the
  freeze is proposed.
- Current branch is `phase26-validation`; nothing from M008 has been pushed.

</code_context>

<specifics>
## Specific Ideas

No specific requirements — infrastructure phase.

</specifics>

<deferred>
## Deferred Ideas

- Direct U64 literals in flat record constructors.
- A bounded `key=value` checker, once a consumer is named.
- Fixing the accepted Unit-route diagnostic limits.

</deferred>
