---
phase: 42-final-source-evidence
milestone: M008
created: "2026-12-14"
---

# Phase 42 transition

EVD-18 is pending until binder `final` mode passes. M008 delivered
`longest_line PATH` and `wc PATH` over a shared byte scan and a two-field record.

## Three next capabilities

| Program | Blocker | Smallest slice | Checker and guarantee changes | Evidence or debt | Owner | What would change the priority |
|---|---|---|---|---|---|---|
| `longest_line PATH` reports a failed write | Native output ignores the result of the implicit write and can exit 0 | Check that write in the native emitter and fail as `wc` does | Emitter and public-route tests only; no new admission | Accepted limit in Phase 41 deferred items | Unassigned; next milestone planning | A consumer pipes the output into anything that depends on the exit status |
| A record constructor such as `Count { value: 7 }` | Complete products require U64 local operands | Admit direct U64 literals in complete flat constructors | One literal type rule through checker, core, origin and path validation, interpreter and C emitter | Actual Phase 40 authoring feedback | Unassigned; future language and checker work | Repeated authoring friction, or a consumer needing a wider form |
| One named-tool bounded `key=value` checker | No named consumer, schema or error contract | One real tool, one finite schema, literal byte cases | Only the byte, control and error-value facts it needs | Existing parsing foundations, inspected only | Future tool owner | A named configuration need, or direct demand for JSON |

None is promoted to a requirement.

## Seeds

All three stay dormant, because no named witness appeared:
consumer-triggered failure observability, the bounded symbol and caller query,
and the comparison of contract and source forms.

## Delivery signal

The full race suite first ran on M008 source in the hosted attempt, and it found
a race that dated from Phase 40. Run the race detector in the owning phase
whenever a test starts goroutines.
