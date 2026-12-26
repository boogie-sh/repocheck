# groove

A repository's conventions, checked. A convention is a **rule** with a stable ID, a
one-line summary and a check over the files git sees. The rules are grouped in
**sets**, each with the document that states them. A repository departs from a rule
only by a **waiver** that says why and, for a temporary departure, until when.

groove is the framework and the boogie-sh shared set (package `rules`, stated in
[`rules/STANDARD.md`](rules/STANDARD.md)). The shared set has no rules yet.

## Use

The shared set alone:

```sh
go get -tool github.com/boogie-sh/groove/cmd/groove
go tool groove            # check: report findings; exit 1 on an unwaived error
go tool groove fix        # apply the fixes rules have, then check again
go tool groove rules      # list every rule
go tool groove doc        # print the written standard
```

Flags: `-C dir` (any directory in the work tree), `-json`, `-waived` (list waived
findings too), `-only a.b,c.d`. Exit 0 when nothing unwaived is an error, 1 when
something is, 2 when groove itself could not run.

A repository with conventions of its own writes its own small program and runs that
instead, with both sets:

```go
// tools/groove/main.go
package main

import (
	"github.com/boogie-sh/groove"
	"github.com/boogie-sh/groove/rules"

	"example.com/repo/internal/conventions"
)

func main() { groove.Main(rules.Set(), conventions.Set()) }
```

## Rules

```go
groove.Rule{
	ID:      "recipe.finish",                       // <area>.<name>; never reused
	Summary: "build.sh ends with finish.",          // what conforming looks like
	Applies: func(r *groove.Repo) bool { return r.HasDir("recipes") }, // optional
	Check: func(r *groove.Repo) []groove.Finding {  // reads, never writes
		...
	},
	Fix: nil,                                       // optional: edits that conform
}
```

- **A rule sees what git sees**: tracked files and untracked ones that are not ignored,
  through `groove.Repo` (`Files`, `Has`, `Under`, `Match`, `TopDirs`, `Read`, `Lines`,
  `Stat`, `Readlink`). Build output never trips a rule.
- **Check and Fix are separate.** Check only reports. Fix returns edits (write or
  delete, inside the repository) and `groove fix` writes them, then checks again, so a
  rule's fix is held to its own check.
- **Severity** is an error (fails the run) unless the rule says `groove.Warning`.
- **Managed files**: `groove.ManagedFile(id, summary, path, content, mode)` is a rule
  that a file holds exactly the standard's bytes; its Fix writes them. A change to a
  managed file is made in the standard, and every repository gets it with `groove fix`.
- **The document and the set agree**: every rule has a `### <ID>` heading in its set's
  `Doc`, and every such heading a rule. `groovetest.CheckDoc` fails a test when they
  differ; each set's tests call it.
- **Testing a rule**: `groovetest.Findings(t, rule, map[string]string{...})` runs it
  over files given as a map (`"-> target"` makes a symbolic link) and returns
  `path[:line]: message` strings.
- A program's sets are checked when it starts: IDs well-formed and unique across sets,
  each rule with a summary and a check.

## Waivers

`.groove.yaml`, at the repository's root:

```yaml
waivers:
  - rule: layout.root-dirs
    paths: [recipes/, profiles/]      # path.Match patterns, or directory prefixes ending in /
    reason: a distribution's sources are its recipes and profiles
  - rule: docs.license
    reason: the license is not chosen yet
    until: 2027-03-01                 # temporary: after this day it counts again
```

A waiver needs a reason; with no `paths` it covers every finding of its rule. groove
reports its own configuration under `groove.config`: a waiver of a rule that does not
exist and one past its `until` are errors, and one that excuses nothing is a warning,
so waivers do not outlive what they were for.

## Layout

| | |
|---|---|
| `groove.go` | Rule, Finding, Edit, Set, Severity |
| `repo.go` | Repo: the files git lists, read through an `fs.FS` |
| `config.go` | `.groove.yaml` and waivers |
| `run.go` | Run (check) and Fix |
| `managed.go` | ManagedFile |
| `cli.go` | Main: the command |
| `groovetest/` | helpers for testing sets |
| `rules/` | the shared set and STANDARD.md |
| `cmd/groove/` | the command with the shared set |

## Build

```sh
go vet ./... && go test ./...
```
