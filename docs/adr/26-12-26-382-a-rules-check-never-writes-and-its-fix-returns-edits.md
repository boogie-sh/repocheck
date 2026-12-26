# 26-12-26-382 — A rule's check never writes, and its fix returns edits

- **Status**: Proposed
- **Date**: 2026-12-26

## Context

Some findings have a mechanical fix: a managed file to rewrite, an index to regenerate.
repostd has a `sync` command, separate from its checks, that rewrites managed files and
the ADR index.

## Decision

- A rule's `Check` only reads. Its optional `Fix` returns edits (write or delete a
  file) instead of writing.
- `repocheck fix` runs the fix of every rule with an unwaived finding, writes the edits,
  refusing any outside the repository, and checks again.
- A managed file is a rule like any other (`repocheck.ManagedFile`, `repocheck.ManagedBlock`),
  and its fix is the sync.

## Alternatives rejected

- **A separate sync command.** It would be a second list of what the standard owns,
  beside the rules that check it.
- **Fixes that write files themselves.** They could not be tested without a disk, and
  nothing would stop one writing outside the repository.

## Consequences

- A fix is held to its own check: `repocheck fix` checks again after writing.
- A rule's fix is tested by calling it and reading the edits.
