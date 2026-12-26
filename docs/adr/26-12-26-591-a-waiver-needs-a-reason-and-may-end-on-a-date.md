# 26-12-26-591 — A waiver needs a reason and may end on a date

- **Status**: Proposed
- **Date**: 2026-12-26

## Context

A repository sometimes departs from a rule on purpose, and sometimes for now: the owner
expects some of boogie's current conventions to be temporary. repostd's waivers have a
reason but no end, so a temporary departure looks the same as a permanent one, and
stays.

## Decision

- A waiver, in `.repocheck.yaml`, names a rule, optionally paths (patterns or directory
  prefixes), and a reason, which is required.
- A temporary departure adds `until: YYYY-MM-DD`. After that day the rule's findings
  count again, and the waiver is itself an error under `repocheck.config`.
- A waiver of a rule that does not exist is an error; one that excuses nothing is a
  warning.

## Alternatives rejected

- **Waivers with no end.** A temporary one is never revisited.
- **Inline waivers in the files** (comments beside the code). Not every file has
  comments, and the list of a repository's departures would be scattered.

## Consequences

- An expired waiver fails the check until someone conforms or renews it with a reason,
  so the question comes back to a person.
