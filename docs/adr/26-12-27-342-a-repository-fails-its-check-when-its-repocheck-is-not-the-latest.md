# 26-12-27-342 — A repository fails its check when its repocheck is not the latest

- **Status**: Proposed
- **Date**: 2026-12-27
- **Supersedes**: 26-12-26-993

## Context

26-12-26-993 let repositories stay on the standard they pinned, moving when someone
chose to bump it. Nothing made anyone choose: a repository could stay on an old
standard indefinitely, and the boogie-sh repositories drift apart, each held to a
different set of rules. CI is watched (by people and agents), so a failure there is
acted on; a version that silently lags is not.

## Decision

- `repocheck.latest`, an error: the repocheck a repository pins (its `go.mod`
  requirement, a `go run …/cmd/repocheck@<version>` in `.boogie/ci.yaml`) is the newest
  Go finds for the module, `go list -m github.com/boogie-sh/repocheck@latest`.
- Nothing upgrades on its own, and the rule has no fix. The finding says what to run:
  the `go get` that moves the pin, then `repocheck fix`, then resolve what the new
  standard still reports and commit. Whoever watches the repository's CI does it.
- When Go cannot reach the module, the check fails and says so, rather than pass on a
  version it could not compare.
- The latest is asked of the go command, so the proxy, `GOPRIVATE` and git's
  credentials are the ones that fetch the pinned version anyway.

## Alternatives rejected

- **Pinned versions, moved by choice (26-12-26-993).** Its worry, that a new standard
  breaks every repository at once, is what this decision wants: each repository's CI
  says, on its next run, that it must move.
- **`repocheck fix` upgrading.** A fix edits files and checks again in the same
  repocheck; a new standard needs the new program to run, and the move is a change a
  person or agent reviews.
- **A bot opening bump pull requests.** It needs a service per repository, and a
  repository that ignores the pull request is still on an old standard with CI green.
- **Comparing with the running program's version.** A repository is moved by changing
  its pin, so the pin is what is checked, at the line the finding names.

## Consequences

- Every release of repocheck, and while it has no tagged release every commit to its
  main, fails the check of every repository behind it until that repository moves.
- The check needs the network, or a module cache that answers `@latest`; offline, it
  fails. A waiver with an `until` covers a repository that must wait.
- A `go run …@latest` in CI is always current, and so not reproducible: pinning is how
  a repository makes its check repeatable.
