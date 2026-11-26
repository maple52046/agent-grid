---
name: summarize-manuscript-plans
description: >-
  Consolidate the plan manuscripts under docs/plans/manuscripts/ into one
  long-term plan in docs/plans/, then delete the original drafts. Use when the
  user runs /summarize-manuscript-plans or asks to consolidate, summarize, or
  roll up the plan manuscripts. Do not use for writing or updating a single plan
  manuscript.
metadata:
  invocation: "manual"
---

# Summarize Manuscript Plans

Consolidate the AI plan manuscripts under `docs/plans/manuscripts/` into a single
long-term plan in `docs/plans/`, then delete the original draft manuscripts. This
skill only consolidates existing plans; it never designs anything the sources do
not support.

Run all commands from the repository root. Project paths below (`docs/plans/...`)
are relative to the repository root.

## Inputs and Outputs

| | Path |
| --- | --- |
| Source manuscripts | `docs/plans/manuscripts/*.md` (every file **except** `README.md`) |
| Consolidation spec | `docs/plans/manuscripts/README.md` |
| Consolidated output | `docs/plans/<yyyyMMDD_HHMM>_<title>.md` (the parent of `manuscripts/`) |

## Workflow

```
- [ ] 1. Read the consolidation spec
- [ ] 2. Collect the source manuscripts (stop if there are none)
- [ ] 3. Consolidate into the 13 sections
- [ ] 4. Name and write the output
- [ ] 5. Verify the output
- [ ] 6. Delete the original drafts
- [ ] 7. Report
```

1. **Read the spec.** Open `docs/plans/manuscripts/README.md` and treat it as the
   authoritative consolidation spec: the required sections, the filename rule, and
   the consolidation rules (do not concatenate; prefer the newer or more explicit
   decision on conflict; unresolved conflicts go under Open Questions; do not
   introduce large new designs the sources do not support).
2. **Collect the sources.** Read every `*.md` under `docs/plans/manuscripts/`
   **except** `README.md`. If there are no such files, stop and report that there
   is nothing to consolidate — do not write or delete anything.
3. **Consolidate.** Synthesize one coherent plan (not a concatenation) that
   preserves planning content, architectural decisions, constraints and rules,
   implementation boundaries, confirmed user preferences, and open questions. Use
   these sections, in order:
   1. Purpose
   2. Source Scope
   3. Consolidated Background
   4. Confirmed Decisions
   5. Architecture and Design Principles
   6. Functional Scope
   7. Constraints and Rules
   8. Data Model and Format Notes
   9. CLI / API / Config Notes
   10. Implementation Plan
   11. Non-goals
   12. Open Questions
   13. Future Work
4. **Name and write the output.** Write to `docs/plans/` (the parent of
   `manuscripts/`) using `yyyyMMDD_HHMM_<title>.md`, where `yyyyMMDD_HHMM` is the
   current execution time from `date +%Y%m%d_%H%M` and `<title>` is lowercase
   snake_case describing the dominant topic. If the topic is unclear, use
   `yyyyMMDD_HHMM_consolidated_ai_plans.md`.
5. **Verify the output.** Confirm the consolidated file exists and contains all 13
   sections built from the sources. Do not proceed to deletion until it is written
   and verified.
6. **Delete the originals.** Only after the consolidated file is verified, delete
   the source draft manuscripts — every `*.md` under `docs/plans/manuscripts/`
   **except** `README.md`. Never delete `README.md`, and never delete the
   consolidated output (it lives in `docs/plans/`, not in `manuscripts/`).
7. **Report**:
   - the generated file path
   - the source directory
   - the number of files processed
   - the main themes consolidated

## Gotchas

- The project's consolidation spec says "Do not modify, delete, or move the
  original draft files". That rule applies **during** consolidation, so the
  summary is built from intact sources. This skill deletes the drafts on purpose,
  and only in step 6, after the output is written and verified.
- `docs/plans/manuscripts/README.md` is the spec, not a draft: never read it as a
  source plan and never delete it.
- The output lives in `docs/plans/`, not in `manuscripts/`; a glob over
  `docs/plans/manuscripts/*.md` in step 6 can never match it, but a glob over
  `docs/plans/**/*.md` would.
