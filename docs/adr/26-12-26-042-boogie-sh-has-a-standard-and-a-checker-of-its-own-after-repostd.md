# 26-12-26-042 — boogie-sh has a standard and a checker of its own, after repostd

- **Status**: Accepted
- **Date**: 2026-12-26

## Context

boogie-sh's repositories need conventions that hold: a written standard alone drifts,
and nothing but a check keeps a rule in place. discobox-ai solved this with repostd: a
checker, `repocheck`, and an agent skill holding one fixed standard, synced into every
repository from upstream. Run against boogie on 2026-12-26 it found 44 errors under 16
rules. About half are departures boogie makes on purpose: a Nix flake for tools (boogie
builds its own toolchain from a seed), a fixed set of top-level directories (a
distribution's sources are its recipes and profiles), Depot CI runners and Renovate.

## Decision

- boogie-sh has its own framework and standard, repocheck, at github.com/boogie-sh/repocheck.
- It keeps repostd's shape: rule IDs as the contract, waivers with reasons, checks over
  the files git lists, managed files, a test holding the written standard and the
  checks together, and repostd's ADR and design conventions
  ([ADR 26-12-26-992](26-12-26-992-decisions-are-adrs-and-the-design-is-design-md-in-repostds-format.md)).
- The rules are boogie-sh's own, decided one at a time.

## Alternatives rejected

- **Adopting repostd.** boogie would waive about half of it, and waiving half a
  standard is not following one. Its rules also change on discobox's schedule, and its
  CI check fails a repository whenever repostd's main moves.
- **Contributing boogie's needs to repostd.** repostd is discobox-ai's standard for its
  service repositories; a distribution's needs would be exceptions in it.
- **No checker, conventions in CLAUDE.md.** That is where boogie's conventions were,
  and they were followed only as well as each session read them.

## Consequences

- A rule repostd has and boogie-sh wants is written again here, in repocheck's terms.
- repocheck holds itself to its own standard (`TestConforms`).
