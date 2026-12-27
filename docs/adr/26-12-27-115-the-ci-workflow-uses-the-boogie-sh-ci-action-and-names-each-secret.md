# 26-12-27-115 — The CI workflow uses the boogie-sh/ci action and names each secret

- **Status**: Proposed
- **Date**: 2026-12-27

## Context

`ci.workflow` wrote the whole GitHub adapter into every repository: readying the
runner, getting boogie from the lock's index, the cache, and the `boogie ci` step, with
every secret as one JSON object (`toJSON(secrets)`) on that step. A change to any of it
was a new repocheck and a rewrite in every repository, and GitHub held the first run of
a new public repository's copy as possibly malicious: a step that takes every secret,
beside downloads and a `sudo sysctl`, is what a workflow that steals secrets looks like.

## Decision

- The adapter is a composite action in its own public repository, github.com/boogie-sh/ci
  (`action.yml`): it checks the repository out, readies the runner, gets boogie (`boogie:
  lock`, or `build` for boogie's own repository), restores the cache and runs `boogie ci
  event`. A repository uses it as `uses: boogie-sh/ci@v1`, which moves with compatible
  releases; a change callers must follow is `v2`, and a new repocheck.
- No secret is passed wholesale. The step's `env` sets each secret a target names in
  `.boogie/ci.yaml` (`NAME: ${{ secrets.NAME }}`), and boogie ci gives a target only the
  names its `env` lists. `ci.workflow` makes the workflow from `.boogie/ci.yaml`
  (`GeneratedFile`), so a secret is named once, and `repocheck fix` keeps the two in step.

## Alternatives rejected

- **A reusable workflow** (`uses: boogie-sh/boogie-ci/.github/workflows/boogie-ci.yml@v1`
  with `secrets: inherit`). The full path is the only way to call one, and `secrets:
  inherit` hands it every secret, which it passes on as `toJSON(secrets)`.
- **Secrets as an input** (`with: {secrets: …}`). An input is a string: a map has to be
  written as JSON, or as lines that break on a secret with a newline in it. A step's
  `env` is GitHub's own way to pass a variable, one by one, of any value.
- **The secrets named by hand in a workflow the repository owns.** Every name is
  written twice, in `.boogie/ci.yaml` and the workflow, and the two drift.
- **A TypeScript action.** Everything it does is shell, and a TypeScript action is a
  build and a committed bundle to keep current.
- **The action in boogie-sh/boogie.** That repository is private, and a public
  repository cannot use a private one's action.

## Consequences

- Every repository's CI follows boogie-sh/ci's `v1` without a repocheck release; what
  `v1` points at is trusted by all of them.
- A target that needs GitHub's token names `GITHUB_TOKEN`; none gets it otherwise.
- `.boogie/ci.yaml`'s `env` names come from secrets: a variable a target needs that is
  not a secret has no way in through the workflow yet.
- boogie's own repository uses the action with `boogie: build`, so its workflow is no
  longer the one adapter written out by hand.
