# Phase 40 diagnostic contract assessment — 2026-10-20

This is an agent technical/product-copy assessment of DX-25 and D-08..D-10, under the user's delegation to synthesize and follow coherent recommendations. It is not a human readability study or a simulated user approval.

| Case | Actual message / source | Assessment against the agreed contract |
|---|---|---|
| Missing fields | `constructor is missing declared fields: ` plus declaration-ordered names, check.go product construction | Identifies the incomplete construction and names exactly what must be supplied; constructor anchor and field order are independently tested. |
| Unknown projection | `record has no field with this name`, at ProjectionFieldSpan | Identifies the invalid field selection at its actual token. The supported action is selecting a declared field; no semantic replacement is silently chosen. |
| Hidden or mismatched type import | `module ... does not export type ...`; `callee product result requires an explicit import of its defining type`; mismatched identity message | Identifies the missing visibility or identity cause. The export/import must be made explicit or a matching type selected; the tool does not grant authority or apply that semantic edit. |
| Adjacent unsupported form | `Use a fully initialized local U64 record with named fields bound to U64 locals; product parameters, nested/resource fields and general record expressions are not admitted.` | States a complete supported construction and names the relevant refused neighbors. It is prose guidance, not a machine-applicable repair. |

The assessment checked the current production messages in check/check.go and surface/refusals.go, together with source-span/unit/privacy and installed-surface tests. These messages satisfy the phase's locatability, specific-cause and supported-form guidance requirements. It does not establish how a measured sample of human developers perceives the wording. The agreed CONTEXT explicitly makes no human-readability claim, VALIDATION anticipates no subjective/manual acceptance for objective criteria, and the readability experiment seed remains dormant.

No new subjective human gate is introduced by this assessment. If future developer feedback names a concrete ambiguity, capture that observation and improve the specific message through the normal workflow; no broad readability result is inferred.

## Actual user feedback amendment — 2026-10-20

The actual reviewer found the generic projection and constructor wording
ambiguous. That observation supersedes the favorable assessment above for
those two cases. Unknown fields now name both the field and resolved record,
with bounded declared-field context. The constructor hint states the local
binding rule and gives a checked Count/value example. Raw spans were already
correct: installed Glow wrapped the long source and marker independently.
Fresh short multiline samples preserve alignment at width80. See40-UAT.md,
Plan40-05, and its source-hashed final receipt. Hidden import was understood;
missing-fields was not explicitly assessed. Test2 human acceptance is pending.

## Human acceptance amendment — 2026-10-20

The reviewer accepted the clarified staging limitation and approved with
“okay cool so yeah lgtm then”. 40-UAT.md records the actual response and
assisted review; its SDK completion predicate passes. This supersedes the
pending-human status in the earlier dated amendment. Literal construction
is future polish, not an inherent U64 rule or an implemented capability.
