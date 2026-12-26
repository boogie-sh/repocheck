# 26-12-26-323 — Agents keep memory in git and issues, never in their own memory

- **Status**: Accepted
- **Date**: 2026-12-26

## Context

Agents working in these repositories have memory of their own: a harness's memory
files, a chat's history, notes a session keeps for itself. What lands there is lost
when the machine or the session goes, and nobody else, person or agent, can read it.
boogie's CLAUDE.md already said to record what is worth remembering in the repository,
never in agent memory; that held only where CLAUDE.md was read and remembered.

## Decision

- Every repository's `AGENTS.md` carries the standard's memory block: what is worth
  remembering is stored in git or the repository's GitHub issues, never an agent's own
  memory. Decisions go in ADRs, how things work in `DESIGN.md`, review pitfalls in
  `REVIEW.md`, what comes next in issues.
- The block is generated (`agents.memory`): `repocheck fix` writes it, and writes a new
  `AGENTS.md` around it for a new repository. The rest of `AGENTS.md` is the
  repository's.

## Alternatives rejected

- **The rule in each repository's own words.** It would drift, and differ between
  repositories, for a rule that is the same everywhere.
- **Allowing agent memory for small things.** Small things are how it starts; one
  place to look is the point.

## Consequences

- A repository's memory is reviewable, versioned and shared, like its code.
- An agent with nowhere to put something says so, which shows where the standard is
  missing a place.
