# 26-12-26-993 — A repository moves to a new standard when it bumps the module

- **Status**: Superseded by 26-12-27-342
- **Date**: 2026-12-26

## Context

repostd's checker fails CI when a repository's pinned repostd is behind repostd's main,
so every change to the standard is a failure in every repository until it updates.

## Decision

- A repository pins repocheck in its `go.mod`, and moves to a new standard by bumping it,
  then running `repocheck fix` and dealing with what is left.
- repocheck does not check for a newer version of itself.

## Alternatives rejected

- **A "latest version" check.** It turns every change to the standard into a broken
  check everywhere at once, unrelated to what each repository's change did.

## Consequences

- Repositories can be on different versions of the standard; each says which in its
  `go.mod`.
