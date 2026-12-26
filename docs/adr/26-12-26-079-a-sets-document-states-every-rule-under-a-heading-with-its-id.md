# 26-12-26-079 — A set's document states every rule under a heading with its ID

- **Status**: Proposed
- **Date**: 2026-12-26

## Context

A written standard and the checks that enforce it drift apart unless something holds
them together. repostd's rule text lives in an agent skill that cites each rule's ID, and
a test fails when the skill and the checks disagree.

## Decision

- Each set carries its document (`Set.Doc`; the shared set's is `rules/STANDARD.md`).
- Every rule has a `### <ID>` heading there, and every such heading a rule.
  `repochecktest.CheckDoc` fails a set's tests when they differ.
- A rule that needs judgment is still a rule, with no check: it has an ID and a heading,
  and `repocheck rules` marks it.
- `repocheck doc` prints the documents, for a person or an agent.

## Alternatives rejected

- **An agent skill as the document.** It is one more format to keep in step, and a copy
  in every repository; an agent can run `repocheck doc`.
- **IDs cited inline in prose.** Harder to find, and file names such as `go.mod` have an
  ID's form.

## Consequences

- Adding, removing or renaming a rule is one change to the code and its document.
