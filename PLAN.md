# groove: plan

## Principles

- **A convention nobody checks drifts.** Every rule a program can check has an ID and a
  check; the ones that need judgment are written in the same document, under their own
  IDs, for whoever writes or reviews a change.
- **The repository is the authority on itself.** The shared set states what every
  boogie-sh repository has in common; a repository's own conventions live in its own
  set, in its own code, next to what they govern.
- **A departure is explicit and has an end.** Waivers carry reasons, and temporary ones
  a date.

## Decisions

- **A framework of our own, after discobox's repostd** (owner, 2026-12-26). repostd is
  discobox-ai's standard: a checker (`repocheck`) and an agent skill holding one fixed
  standard, synced into every repository from upstream. Run against boogie it found 44
  errors under 16 rules, about half of which boogie departs from on purpose (a Nix
  flake for tools, a fixed set of top-level directories, numbered ADRs and DESIGN.md
  in place of PLAN.md and README.md, Depot CI and Renovate). Kept from it: rule IDs as
  the contract, waivers with reasons, checks over the files git lists, managed files,
  and a test holding the document and the checks together. Rejected: adopting it
  (waiving half a standard is not following one) and its fixed rule list (a
  repository's own conventions need rules of their own).
- **Sets passed to Main, not a plugin system.** A repository with rules of its own
  builds a small program calling `groove.Main(rules.Set(), own.Set())`. Rejected:
  loading rules at run time (Go plugins, scripts, a rule language), which would need a
  second way to write and test a rule; rules in YAML, which can say "this file exists"
  but not "every recipe's build.sh ends with finish".
- **Check never writes; Fix returns edits.** groove applies them and checks again.
  Rejected: repostd's separate `sync` command (a managed file is a rule like any other,
  and its fix is the sync) and fixes that write directly (untestable without a disk,
  and free to write outside the repository).
- **Waivers expire** (`until`). The owner expects some of today's conventions to be
  temporary; a dated waiver records that, and fails the check once the day has passed,
  so the question comes back. A waiver of an unknown rule fails; one that excuses
  nothing warns.
- **The written standard is the set's own document**, a `### <ID>` heading per rule.
  Rejected: an agent skill as the document (it is one more format and copy to keep in
  step; an agent can run `groove doc`), and IDs cited inline in prose (harder to find,
  and `go.mod` looks like an ID).
- **No "latest version" check.** repostd fails CI when a repository's pinned repostd is
  behind main. A repository here moves to a new standard when it chooses, by bumping
  the module.

## Milestones

- [x] The framework: rules, sets, the repository model, waivers with expiry, check,
      fix, managed files, JSON output, test helpers.
- [ ] The shared set's rules (the owner is still deciding them).
- [ ] boogie's own set, and `task check` running it.
- [ ] Line-level waivers (`path:line`)? Only if a rule needs them.
- [ ] Publish at github.com/boogie-sh/groove; choose a license.
