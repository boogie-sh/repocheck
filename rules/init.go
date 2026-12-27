package rules

import (
	"cmp"
	"path/filepath"
	"regexp"

	"github.com/boogie-sh/repocheck"
)

// module is repocheck's module path, which a repository's CI runs it from.
const module = "github.com/boogie-sh/repocheck"

// initFiles are the files the standard starts a repository with: the documents it asks
// for, each saying what goes in it, and CI's targets. The managed files (AGENTS.md's
// memory block, the ADR template and index, the workflow) are the rules' fixes'.
func initFiles(r *repocheck.Repo) ([]repocheck.Edit, error) {
	name := filepath.Base(r.Root)
	files := map[string]string{
		"README.md": "# " + name + "\n\nWhat " + name + " is, and how to use it.\n",
		"DESIGN.md": "# " + name + " design\n\nHow " + name + " works, as it is now. Why it is built this way is in the ADRs\n" +
			"([index](docs/adr/README.md)).\n",
		"REVIEW.md": "# Review notes\n\nWhat a reviewer of " + name + " must check, and the pitfalls already hit: each note\n" +
			"a directive, written by the author of the fix, naming what prompted it.\n",
		"AGENTS.md": "# Working on " + name + "\n\n" +
			"- Read README.md (what it is), DESIGN.md (how it works) and the ADRs in docs/adr/\n" +
			"  before changing it.\n" +
			"- The repository follows the boogie-sh standard: `repocheck doc` states it, and\n" +
			"  `repocheck` must pass.\n\n" +
			memoryBegin + "\n" + memoryEnd + "\n",
		// Claude Code reads CLAUDE.md, and imports AGENTS.md from it.
		"CLAUDE.md": "@AGENTS.md\n",
		ciConfig:    ciStarter(r.Has("go.mod"), hasTool(r)),
	}
	var out []repocheck.Edit
	for p, c := range files {
		out = append(out, repocheck.Edit{Path: p, Content: []byte(c)})
	}
	return out, nil
}

// ciStarter is a first .boogie/ci.yaml: a check target that runs repocheck, after a Go
// module's own vet and tests, mapped from the events every repository has. A module
// with repocheck as a tool runs that one; otherwise CI runs the version this program
// is.
func ciStarter(goModule, goTool bool) string {
	run := "    run: |\n"
	if goModule {
		run += "      go vet ./...\n      go test ./...\n"
	}
	if goTool {
		run += "      go tool repocheck\n"
	} else {
		run += "      go run " + module + "/cmd/repocheck@" + version() + "\n"
	}
	return `# CI (the standard's ci.* rules): boogie ci check runs it here as CI does.
packages: [git~user, golang~user]
cache: [/root/go, /root/.cache]   # Go's modules and build cache
targets:
  check:
` + run + `on:
  github:push:
    - branches: [main]
      targets: [check]
  github:pull_request: [check]
  github:workflow_dispatch: [check]
`
}

// version is the released version of repocheck this program was built with, or
// "latest" when it has none (built from a work tree).
func version() string {
	return cmp.Or(repocheck.Released(module), "latest")
}

// toolLine matches go.mod's tool directive for repocheck, alone or in a block.
var toolLine = regexp.MustCompile(`(?m)^\s*(tool\s+)?` + regexp.QuoteMeta(module+"/cmd/repocheck") + `\s*$`)

// hasTool says whether the repository is a Go module with repocheck as a tool.
func hasTool(r *repocheck.Repo) bool {
	b, err := r.Read("go.mod")
	return err == nil && toolLine.Match(b)
}
