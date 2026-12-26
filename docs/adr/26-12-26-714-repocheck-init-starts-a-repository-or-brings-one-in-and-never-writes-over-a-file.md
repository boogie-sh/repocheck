# 26-12-26-714 — repocheck init starts a repository or brings one in, and never writes over a file

- **Status**: Proposed
- **Date**: 2026-12-26

## Context

A new repository, or one that does not follow the standard yet, needs the documents
the standard asks for, CI's files and the managed files before `repocheck` passes.
`repocheck fix` writes only managed files: the rest it reports, and a person wrote each
by hand, from the standard and another repository.

## Decision

- `repocheck init [dir]` makes dir (the `-C` directory by default) a repository that
  follows the sets. A directory not in a work tree becomes one (`git init -b main`),
  created if it does not exist.
- A set starts a repository with files (`Set.Init`, edits like a fix's). init writes
  each one that is missing and never one that is there, ignored or not: init on a
  repository that has a `README.md` keeps it.
- Then it runs `fix`, and the report says what is left for a person.
- In a Go module, init adds repocheck as a tool (`go get -tool`) at the version it was
  built as, so `go tool repocheck` runs the same program. A program built from a work
  tree has no version to pin and adds nothing; `-no-tool` adds nothing either.
- The shared set starts a repository with `README.md`, `DESIGN.md`, `REVIEW.md`,
  `AGENTS.md`, `CLAUDE.md` (`@AGENTS.md`) and `.boogie/ci.yaml`, whose `check` target
  runs repocheck: with `go tool` where go.mod lists it, otherwise `go run` at this
  program's version (`latest` from a work tree).

## Alternatives rejected

- Installing into the repository that contains dir, when dir is below its root: run in
  a subdirectory by mistake, init would change a repository the person did not name.
  It refuses, and says where the root is.
- Overwriting, or merging into, files that exist: init would destroy what a repository
  wrote, and a merge of prose has no right answer. A file the standard owns is a
  managed file, and `fix` already rewrites those.
- Writing the files from `fix`, as rules' fixes: a fix makes a file conform, and a
  placeholder `DESIGN.md` conforms only in form. Kept to init, a stub is written once,
  where a person sees it as new, and `fix` never hides a missing document.
- Running `boogie ci lock` from init: it needs boogie and a store's URL, which init
  cannot assume; `ci.lock` reports the lock missing, with the command that writes it.

## Consequences

- Starting a repository is `repocheck init name`, then `boogie ci lock -repo <url>`.
- A starter file is a placeholder until a person writes it; nothing checks that it was.
- A set that adds documents of its own can start repositories with them (`Set.Init`).
