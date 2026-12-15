---
milestone: M008
milestone_name: Composable Byte Scans and File Utilities
audited: "2026-12-14"
source_sha: edb5109e03e4a61802e1e977b91160425060897a
codedigest: 4de8a983020827932a4e3fd6bdee074431b1131bda61381aacc3bdd4c6abb472
status: tech_debt
scores:
  requirements: 14/14
  phases: 4/4
  integration: 11/14
  flows: 4/4
gaps:
  requirements: []
  integration: []
  flows: []
tech_debt:
  - phase: 39-scalar-longest-line
    items:
      - "Native longest_line does not check its implicit output write and can exit 0 after stdout refused bytes (accepted)"
      - "lib/longest_line.schway has no program that uses it; only tests do"
  - phase: 40-shared-scanstats-and-product-types
    items:
      - "Test witnesses in check, originvalidate, pathoracle and cgen, and one reduce variable, are not synchronized; nothing calls them concurrently"
      - "A missing scan import is reported as a route restriction, not as a missing import"
  - phase: 41-explicit-file-output-and-wc
    items:
      - "Several refused file-route programs get a mislocated or weak message (accepted, DX-26 override)"
      - "A refused input under --evidence=events exits 125, not 65 (accepted)"
      - "The Unit capture validator accepts some forged documents"
      - "app verify refuses file and Unit entries with a message about U64 values"
      - "The interpreter's write-failure text differs between wc and longest_line"
      - "The wc and longest_line guide is not linked from the root README"
      - "format --check reports the longest_line, wc and scan sources as non-canonical"
  - phase: 42-final-source-evidence
    items:
      - "M008 receipt case rows copy manifest values after linked tests pass, though they are labelled actual and exact"
      - "The binder is run by hand and by tests, not by CI, and refuses after the artifacts expire on 2026-12-29"
      - "Pre-existing gofmt drift"
nyquist:
  compliant_phases: ["39", "40", "41", "42"]
  partial_phases: []
  not_validated_phases: []
  missing_phases: []
  overall: compliant
---

# M008 milestone audit (closeout)

All 14 requirements are met and all four phases pass verification. No
requirement, integration or flow gap blocks the close. What remains is the debt
listed above.

`M008-MILESTONE-AUDIT.md` is the pre-freeze audit. It is frozen as a preparation
record of the evidence, so it still says EVD-18 was unsatisfied. This report
supersedes its status.

Who checked: a `gsd-integration-checker` subagent ran the cross-phase check at
`7978a494`, whose source equals the freeze. `gsd-verifier` subagents verified
each phase. The orchestrating session wrote this record from their reports.

## Requirements

Each requirement is checked in REQUIREMENTS.md, listed in an owning summary's
`requirements-completed`, and covered by a `passed` phase verification.

| Requirement | Phase | Integration | Note |
|---|---|---|---|
| APP-15 | 39 | wired | one library module has no program consumer |
| APP-16 | 39 | wired | |
| REC-01 | 40 | wired | |
| REC-02 | 40 | wired | seen only as public refusals outside internal controls |
| MOD-08 | 40 | wired | |
| APP-17 | 40 | wired | |
| MOD-09 | 40 | wired | changing the shared scan changed both programs on both engines |
| DX-25 | 40 | wired | diagnostic wording debt |
| APP-18 | 41 | wired | |
| APP-19 | 41 | wired | |
| APP-20 | 41 | partial | lost output in native longest_line, evidence exit code, differing text |
| DX-26 | 41 | partial | app verify boundary and diagnostic wording |
| DX-27 | 41 | wired | guide not linked |
| EVD-18 | 42 | partial | receipt labels, and a check that expires |

## Flows

Interpreter run, native run, native build with app run, and the guide's four
input cases all completed for both programs. 472 runs against an independent
oracle had no mismatch. Refusals for directory, FIFO, unreadable, device,
missing and over-size inputs were the same on all routes. Eight native runs
showed no leak on macOS.

## Not checked

Ubuntu was not run locally; its evidence is the hosted log. No sanitizer run was
made for this audit. The 65536-byte output bound on the Unit route was not
exercised. No full or race suite ran locally.
