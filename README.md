# repocheck

A repository's conventions, checked. repocheck is boogie-sh's standard (what every
boogie-sh repository has, stated in [`rules/STANDARD.md`](rules/STANDARD.md)) and the
framework that checks it, which a repository can extend with rules of its own.

## Use

```sh
go get -tool github.com/boogie-sh/repocheck/cmd/repocheck
go tool repocheck            # check: report findings; exit 1 on an unwaived error
go tool repocheck fix        # apply the fixes rules have (managed files, the ADR index), then check
go tool repocheck rules      # list every rule; judgment rules are marked
go tool repocheck doc        # print the standard
go tool repocheck adr new "The decision, as a sentence"   # start an ADR
```

Flags: `-C dir` (any directory in the work tree), `-json`, `-waived` (list waived
findings too), `-only a.b,c.d`. Exit 0 when nothing unwaived is an error, 1 when
something is, 2 when repocheck itself could not run.

A new repository gets its managed files (`AGENTS.md`'s memory block, the ADR template
and index) from `repocheck fix`; the rest of what the standard asks for it reports.

## Waivers

A repository departs from a rule only in `.repocheck.yaml`, at its root:

```yaml
waivers:
  - rule: docs.design-length
    paths: [DESIGN.md]                # path.Match patterns, or directory prefixes ending in /
    reason: being split into the directories it describes
    until: 2027-03-01                 # temporary: after this day it counts again
```

A waiver needs a reason; with no `paths` it covers every finding of its rule. A waiver
past its `until`, or of a rule that does not exist, is an error; one that excuses
nothing is a warning.

## Rules of a repository's own

A repository with conventions of its own writes them as a `repocheck.Set` and runs its own
program with both sets:

```go
// tools/repocheck/main.go
package main

import (
	"github.com/boogie-sh/repocheck"
	"github.com/boogie-sh/repocheck/rules"

	"example.com/repo/internal/conventions"
)

func main() { repocheck.Main(rules.Set(), conventions.Set()) }
```

[DESIGN.md](DESIGN.md) says how to write a rule.

## Build

```sh
go vet ./... && go test ./...
```
