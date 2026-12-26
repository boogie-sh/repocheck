# 26-12-26-099 — Review notes are part of the standard

- **Status**: Accepted
- **Date**: 2026-12-26

## Context

A reviewer, person or agent, sees a change and not the history of the code it touches:
the constraint the code cannot show, the mistake already made twice. repostd records
these as review notes, in a `REVIEW.md` beside each `DESIGN.md`.

## Decision

- Review notes are part of the standard: the root has a `REVIEW.md` (`review.root`),
  every `REVIEW.md` has a `DESIGN.md` beside it (`review.design`), and the notes follow
  `review.notes`: directive, one bullet each, written by the author of the fix, naming
  what prompted it.

## Alternatives rejected

- **Leaving review notes until there is a review process.** The notes are what a
  process would read; they are worth writing from the first pitfall.
- **Notes in DESIGN.md.** DESIGN.md says how the code works; a note says what to check
  and why, and a reviewer reads all of them in one place.

## Consequences

- Every repository starts with a REVIEW.md, even a short one.
