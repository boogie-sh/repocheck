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
| `managed.go` | ManagedFile, ManagedBlock |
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
- `ManagedBlock`: the lines between two marker lines are what a function renders (the
  ADR index, AGENTS.md's memory block); the fix rewrites them, or writes an initial
  file around the markers when there is none.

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

## The command

`repocheck [flags] [check | fix | rules | doc | <set command> ...]`. Text output is one
line a finding, `path:line: severity [rule] message`, and a summary on stderr; `-json`
prints the report as one object. Exit status: 0 clean, 1 an unwaived error, 2 repocheck
could not run (bad flags, sets or configuration, not a git work tree).
