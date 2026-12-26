# 26-12-26-239 — Planning and tracking are GitHub issues, and deferrals and to-dos cite them

- **Status**: Accepted
- **Date**: 2026-12-26

## Context

boogie kept its milestones in PLAN.md, beside its decisions, in one file that several
sessions edited at once. A plan in a document goes stale as soon as the work moves, and
nothing closes it when the work is done.

## Decision

- Planning and tracking are GitHub issues, in the repository the code is in. boogie-sh's
  organization projects gather them for tracking.
- No plan, roadmap or to-do documents in a repository (`docs.no-plans`).
- Each item of an ADR's Deferred section cites the issue that tracks it
  (`adr.deferred-issue`).
- A to-do in code names its issue, `TODO(#123)` (`code.todo-issue`).

## Alternatives rejected

- **A ROADMAP.md per repository.** It is a plan in a document, with the same staleness.
- **One planning repository for the organization.** Issues belong beside the code they
  are about; projects already gather them across repositories.

## Consequences

- Every repository's documents are README.md, DESIGN.md, docs/adr and REVIEW.md; what
  comes next is never in them.
- Writing a deferral or a to-do means opening an issue first.
