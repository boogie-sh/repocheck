# repocheck design

repocheck checks a repository against rule sets. The shared set is the boogie-sh
standard; a repository adds its own. Why it is built this way is in the ADRs
([index](docs/adr/README.md)).

| | |
|---|---|
| `repocheck.go` | Rule, Finding, Edit, Set, Command, Severity |
| `repo.go` | Repo: the files git lists, read through an `fs.FS` |
| `config.go` | `.repocheck.yaml` and waivers |
| `run.go` | Run (check) and Fix |
| `managed.go` | ManagedFile, GeneratedFile, ManagedBlock |
| `init.go` | Init: start a repository, or bring one in |
| `cli.go` | Main: the command |
| `repochecktest/` | helpers for testing sets |
| `adr/` | ADRs: parse, index, IDs, the template |
| `rules/` | the shared set and STANDARD.md |
| `cmd/repocheck/` | the command with the shared set |

## Rules and sets

```go
repocheck.Rule{
	ID:      "recipe.finish",                      // <area>.<name>; never reused
	Summary: "build.sh ends with finish.",         // what conforming looks like
	Applies: func(r *repocheck.Repo) bool { ... },    // optional: is the rule for this repository
	Check:   func(r *repocheck.Repo) []repocheck.Finding { ... }, // reads, never writes
	Fix:     func(r *repocheck.Repo) ([]repocheck.Edit, error) { ... }, // optional
}
```

- A rule with no `Check` is a **judgment rule**: in the document, for whoever writes or
  reviews a change, and never run.
- A finding's severity is the rule's unless the finding sets its own, so one rule can
  warn first and fail later (`docs.design-length`). Errors fail the run.
- A `Set` is a name, its rules, its document and its commands (`repocheck adr`). Every rule
  has a `### <ID>` heading in the document and every such heading a rule;
  `repochecktest.CheckDoc` fails a set's tests when they differ.
- `Main` validates the sets before anything runs: IDs well formed and unique across
  sets, a summary for every rule, no fix without a check, command names unique and not
  repocheck's own.

## The repository

`Open` lists the files with `git ls-files --cached --others --exclude-standard`, so a
rule sees tracked files and untracked ones that are not ignored, and never build output.
A tracked file deleted from the work tree is left out. Contents are read through an
`fs.FS` (`os.DirFS` of the root), so `repochecktest.Repo` builds the same `Repo` from a
map for a rule's tests. `Stat` and `Readlink` see symbolic links through
`fs.ReadLinkFS`.

## Check and fix

`Run` calls every applicable rule's check, then matches each finding against the
waivers: same rule, and a path the waiver covers. A waived finding is counted and kept
(`-waived` lists it). After every rule has run, the waivers themselves are checked under
`repocheck.config`: one of an unknown rule or past its `until` is an error, one that
excused nothing a warning. Results are sorted by path, line and rule.

`Fix` runs `Run`, then the fix of every rule with an unwaived finding, writes the edits
(refusing a path outside the repository), opens the repository again and checks. A
managed file is a rule like any other:

- `ManagedFile`: the file is exactly the standard's bytes; the fix writes them.
- `GeneratedFile`: the file is exactly what a function makes of the repository (the CI
  workflow, from `.boogie/ci.yaml`'s secrets); the fix writes it.
- `ManagedBlock`: the lines between two marker lines are what a function renders (the
  ADR index, AGENTS.md's memory block); the fix rewrites them, or writes an initial
  file around the markers when there is none.

## The latest repocheck

`repocheck.latest` (`rules/latest.go`) is the one check that reaches outside the
repository. Its pins are go.mod's requirement of the module, parsed with
`golang.org/x/mod/modfile` (none in repocheck's own module, or one that replaces it),
and each `go run …/cmd/repocheck@<version>` line of `.boogie/ci.yaml` other than
`@latest`. The latest is `go list -m <module>@latest`, run in the temporary directory
with `GOWORK=off` so no module or workspace changes the answer, once a check. A pin
below it in semver order, or not a valid version, is a finding at its line, which names
the commands that move it: `go get -tool` when go.mod lists the tool. A pin past the
latest (a commit after the newest release) is current. Tests replace `latestVersion`.

## Waivers

`.repocheck.yaml` is parsed strictly (an unknown key is an error), each waiver checked for
a rule ID's form, a reason, valid patterns and a `YYYY-MM-DD` `until`, and errors name
the waiver's line. A waiver holds through the whole of its `until` day, in UTC.

## ADRs

`adr.Parse` reads one ADR into its ID, title, status, date, supersede links and
sections, with every format problem and its line; the shared set's `adr.*` rules report
those problems and check the records together (unique IDs, supersede pairs, deferrals
citing issues). `adr.Index` renders the index table, sorted by ID as a string, so
numbered ADRs come first and dated ones follow in date order. `adr.NewID` draws the
three digits at random among those free for the day. `repocheck adr new` writes the ADR
from the template, Proposed and dated today, and regenerates the index.

## Init

`Init` resolves dir and refuses one below a work tree's root (`git rev-parse
--show-toplevel`, both sides through `EvalSymlinks`); a directory in no work tree is
created and gets `git init -b main`. In a Go module it adds `InitOptions.Tool` with `go
get -tool`, unless go.mod already lists the package. It then opens the repository and
writes each set's `Init` edits whose path does not exist on disk (an ignored file counts
as there), through the same path check as `Fix`, and runs `Fix`. The tool comes first so
that a set's files can depend on it: the shared set's `.boogie/ci.yaml` runs `go tool
repocheck` only where go.mod lists it.

The command passes `selfTool`: the main package at `Released(module)`, the version the
program was built as from the module proxy. A program built in a work tree carries
`vcs.*` build settings and a stamped version (`+dirty`, or a commit that may be
nowhere else), and `Released` gives "" for it, so nothing is pinned to it.

## The command

`repocheck [flags] [check | fix | init [-no-tool] [dir] | rules | doc | <set command>
...]`. Text output is one line a finding, `path:line: severity [rule] message`, and a
summary on stderr; `-json` prints the report as one object. Exit status: 0 clean, 1 an
unwaived error, 2 repocheck could not run (bad flags, sets or configuration, not a git
work tree, or for init a directory inside another repository).
