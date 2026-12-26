# 26-12-26-992 — Decisions are ADRs and the design is DESIGN.md, in repostd's format

- **Status**: Accepted
- **Date**: 2026-12-26

## Context

boogie recorded its decisions in PLAN.md, 42 of them in one file of more than a thousand
lines, edited by several sessions at once, and described how it works in a 900-line
README. Superseded decisions were rewritten in place, with "this was the first plan"
notes. repostd's conventions answer each of these: one file per decision, statuses that
record what superseded what, and design documents with a length budget.

## Decision

- Decisions are ADRs in `docs/adr/`, in repostd's format: IDs that are the date and
  three random digits, its template's sections, Proposed then Accepted, statuses with
  notes for a part superseded.
- `docs/adr/README.md` holds an index repocheck generates, as repostd's does.
- `DESIGN.md` describes the code as it is now, at the root and beside the code, at most
  600 lines each (a warning past 300).
- README.md is for users of the project.

## Alternatives rejected

- **Decisions in a PLAN.md.** One file for every decision collides when several people
  or sessions write at once, and a superseded decision is edited away instead of
  recorded.
- **Sequential ADR numbers.** Two branches take the same next number; repostd moved to
  dated IDs for this reason.
- **A different ADR format of our own.** repostd's works, and keeping it keeps ADRs
  readable the same way across discobox-ai's and boogie-sh's repositories.

## Consequences

- boogie's PLAN.md decisions become ADRs, and its README splits into a user-facing
  README and DESIGN.md files.
- The index markers are repocheck's (`repocheck:adr-index`), not repostd's.
