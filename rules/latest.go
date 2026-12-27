package rules

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/semver"

	"github.com/boogie-sh/repocheck"
)

// latestVersion asks Go for the newest version of repocheck's module: its highest
// release, or the pseudo-version of its default branch when it has none. It goes
// through the go command, so the module proxy, GOPRIVATE and git's credentials are the
// same ones that fetch the pinned version. Tests replace it.
var latestVersion = func() (string, error) {
	cmd := exec.Command("go", "list", "-m", "-f", "{{.Version}}", module+"@latest")
	// Outside any module, so neither the repository's go.mod nor a go.work changes the
	// answer.
	cmd.Dir = os.TempDir()
	cmd.Env = append(os.Environ(), "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list -m %s@latest: %v: %s", module, err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

// A pin is where a repository fixes the repocheck it runs.
type pin struct {
	path    string // go.mod or .boogie/ci.yaml
	line    int
	version string
	tool    bool // go.mod lists repocheck as a tool
}

// ciRun matches a go run of repocheck at a version in .boogie/ci.yaml.
var ciRun = regexp.MustCompile(regexp.QuoteMeta(module+"/cmd/repocheck@") + `(\S+)`)

// pins are the repository's pins of repocheck: go.mod's requirement, and every go run
// of it at a version in CI's config. One at "latest" is current by definition;
// repocheck's own module, and a go.mod that replaces repocheck with another copy, pin
// nothing.
func pins(r *repocheck.Repo) []pin {
	var out []pin
	if b, err := r.Read("go.mod"); err == nil {
		if f, err := modfile.Parse("go.mod", b, nil); err == nil && (f.Module == nil || f.Module.Mod.Path != module) && !replaced(f) {
			tool := false
			for _, t := range f.Tool {
				tool = tool || t.Path == module+"/cmd/repocheck"
			}
			for _, req := range f.Require {
				if req.Mod.Path == module {
					out = append(out, pin{path: "go.mod", line: req.Syntax.Start.Line, version: req.Mod.Version, tool: tool})
				}
			}
		}
	}
	if b, err := r.Read(ciConfig); err == nil {
		for i, l := range strings.Split(string(b), "\n") {
			if m := ciRun.FindStringSubmatch(l); m != nil && m[1] != "latest" {
				out = append(out, pin{path: ciConfig, line: i + 1, version: m[1]})
			}
		}
	}
	return out
}

var repocheckLatest = repocheck.Rule{
	ID:      "repocheck.latest",
	Summary: "The repository runs the latest repocheck, so it is held to the standard as it is now.",
	Applies: func(r *repocheck.Repo) bool { return len(pins(r)) > 0 },
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		ps := pins(r)
		latest, err := latestVersion()
		if err != nil {
			return []repocheck.Finding{{Path: ps[0].path, Line: ps[0].line, Message: "cannot tell whether repocheck " + ps[0].version +
				" is the latest: " + err.Error() + " (Go must reach " + module + ": check the network, GOPROXY, and for a private module GOPRIVATE and git's credentials)"}}
		}
		var out []repocheck.Finding
		for _, p := range ps {
			if !semver.IsValid(p.version) || semver.Compare(p.version, latest) < 0 {
				out = append(out, repocheck.Finding{Path: p.path, Line: p.line, Message: behind(p, latest)})
			}
		}
		return out
	},
}

// behind says that p is not the latest repocheck, and what moves the repository to it.
func behind(p pin, latest string) string {
	msg := "repocheck " + p.version + " is not the latest, " + latest + ": "
	switch {
	case p.path == ciConfig:
		msg += "change it to @" + latest + " here, run go run " + module + "/cmd/repocheck@" + latest + " fix"
	case p.tool:
		msg += "run go get -tool " + module + "/cmd/repocheck@" + latest + ", then go tool repocheck fix"
	default:
		msg += "run go get " + module + "@" + latest + ", then the repository's repocheck program with fix"
	}
	return msg + ", resolve what it still reports, and commit"
}

// replaced says whether go.mod replaces repocheck, so it runs a copy at no version.
func replaced(f *modfile.File) bool {
	for _, r := range f.Replace {
		if r.Old.Path == module {
			return true
		}
	}
	return false
}
