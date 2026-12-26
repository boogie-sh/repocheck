# 26-12-26-560 — A repository adds its own rules by passing sets to repocheck.Main

- **Status**: Proposed
- **Date**: 2026-12-26

## Context

The shared standard covers what every boogie-sh repository has in common. A repository
also has conventions only it has: boogie's recipes each source `lib.sh` and end with
`finish`, which no other repository has a reason to check.

## Decision

- A rule set is Go: a `repocheck.Set` of `repocheck.Rule`s and the document stating them.
- A repository with rules of its own builds a small program that calls
  `repocheck.Main(rules.Set(), its.Set())`, and runs that program instead of `repocheck`.
- repocheck checks the sets together when the program starts: IDs well formed and unique
  across sets, command names unique.

## Alternatives rejected

- **Rules loaded at run time** (Go plugins, scripts, a rule language). Each would be a
  second way to write and test a rule, beside Go's.
- **Rules declared in YAML.** YAML can say a file exists, but not that every recipe's
  `build.sh` ends with `finish`.
- **One standard with no repository rules**, as repostd has. A repository's own
  conventions would be left to prose again.

## Consequences

- A repository's own rules are tested like any Go code, with `repochecktest`.
- Running a repository's checks means building its program, a `go run` away.
