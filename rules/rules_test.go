package rules

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/boogie-sh/repocheck"
	"github.com/boogie-sh/repocheck/adr"
	"github.com/boogie-sh/repocheck/repochecktest"
)

func TestDoc(t *testing.T) { repochecktest.CheckDoc(t, Set()) }

func check(t *testing.T, rule repocheck.Rule, files map[string]string, want ...string) {
	t.Helper()
	got := repochecktest.Findings(t, rule, files)
	if !slices.Equal(got, want) {
		t.Errorf("%s:\n got %q\nwant %q", rule.ID, got, want)
	}
}

func TestDocs(t *testing.T) {
	check(t, docsNoPlans, map[string]string{"README.md": "", "PLAN.md": "", "sub/roadmap.md": "", "docs/plans/a.md": "", "PLANNING.md": ""},
		"PLAN.md: plans and tracking belong in GitHub issues, not the repository",
		"sub/roadmap.md: plans and tracking belong in GitHub issues, not the repository",
		"docs/plans: plans and tracking belong in GitHub issues, not the repository")
	check(t, docsDesign, map[string]string{"DESIGN.md": "", "edge/DESIGN.md": ""})
	check(t, docsDesign, map[string]string{"docs/design.md": ""},
		"DESIGN.md: missing: how the repository works, as it is now", "docs/design.md: name it DESIGN.md")
	check(t, docsDesignLength, map[string]string{
		"DESIGN.md":   strings.Repeat("x\n", 300),
		"a/DESIGN.md": strings.Repeat("x\n", 301),
		"b/DESIGN.md": strings.Repeat("x\n", 601),
	}, "a/DESIGN.md: 301 lines, over 300", "b/DESIGN.md: 601 lines, over 600: move parts into DESIGN.md files beside the code they describe")
	r := repochecktest.Repo(map[string]string{"a/DESIGN.md": strings.Repeat("x\n", 301)})
	if f := docsDesignLength.Check(r); len(f) != 1 || f[0].Severity != repocheck.Warning {
		t.Errorf("past 300 lines is a warning: %+v", f)
	}
}

func record(id, status string, extra ...string) string {
	s := "# " + id + " — T\n\n- **Status**: " + status + "\n- **Date**: 2026-12-26\n"
	for _, e := range extra {
		s += e + "\n"
	}
	return s + "\n## Context\n## Decision\n## Alternatives rejected\n## Consequences\n"
}

func TestADRs(t *testing.T) {
	check(t, adrFormat, map[string]string{"docs/adr/0001-a.md": record("0001", "Accepted"), "docs/adr/README.md": "x", "docs/adr/template.md": "x"})
	check(t, adrFormat, map[string]string{"docs/adr/0001-a.md": record("0001", "Maybe")},
		`docs/adr/0001-a.md:3: the status "Maybe" is not Proposed, Accepted, Rejected or "Superseded by <ID>", with an optional note in parentheses`)
	check(t, adrUnique, map[string]string{"docs/adr/0001-a.md": record("0001", "Accepted"), "docs/adr/0001-b.md": record("0001", "Accepted")},
		"docs/adr/0001-b.md: ID 0001 is also docs/adr/0001-a.md's: draw a new suffix for the newer one")
	check(t, adrSupersede, map[string]string{
		"docs/adr/0001-a.md": record("0001", "Superseded by 0002"),
		"docs/adr/0002-b.md": record("0002", "Accepted", "- **Supersedes**: 0001"),
	})
	check(t, adrSupersede, map[string]string{
		"docs/adr/0001-a.md": record("0001", "Superseded by 0002"),
		"docs/adr/0002-b.md": record("0002", "Accepted"),
		"docs/adr/0003-c.md": record("0003", "Accepted", "- **Supersedes**: 0009"),
	}, `docs/adr/0002-b.md: 0001 says 0002 supersedes it: add "- **Supersedes**: 0001"`,
		"docs/adr/0003-c.md: supersedes 0009, which does not exist")
	deferred := record("0001", "Accepted") + "## Deferred\n\n- A line\n  that cites #4 later.\n- Another, with none.\n- One in owner/repo#7.\n"
	check(t, adrDeferredIssue, map[string]string{"docs/adr/0001-a.md": deferred},
		"docs/adr/0001-a.md:14: a deferral cites the issue that tracks it (#123, owner/repo#123 or its URL)")
	check(t, adrDeferredIssue, map[string]string{"docs/adr/0001-a.md": record("0001", "Accepted") + "## Deferred\n\nProse, https://github.com/boogie-sh/repocheck/issues/3.\n"})

	readme := strings.Replace(adr.Readme, adr.IndexEnd, "| stale |\n"+adr.IndexEnd, 1)
	check(t, adrIndex, map[string]string{"docs/adr/README.md": readme, "docs/adr/0001-a.md": record("0001", "Accepted")},
		"docs/adr/README.md: the generated block between <!-- repocheck:adr-index --> and <!-- /repocheck:adr-index --> is stale (repocheck fix regenerates it)")
	edits, err := adrIndex.Fix(repochecktest.Repo(map[string]string{"docs/adr/0001-a.md": record("0001", "Accepted")}))
	if err != nil || len(edits) != 1 || !strings.Contains(string(edits[0].Content), "| [0001](0001-a.md) | T | Accepted |\n"+adr.IndexEnd) {
		t.Errorf("fix: %v %+v", err, edits)
	}
	check(t, adrIndex, map[string]string{"docs/adr/README.md": "no markers"},
		"docs/adr/README.md: no <!-- repocheck:adr-index --> ... <!-- /repocheck:adr-index --> markers")
	check(t, adrTemplate, map[string]string{"docs/adr/template.md": adr.Template})
}

func TestReview(t *testing.T) {
	check(t, reviewRoot, map[string]string{"REVIEW.md": ""})
	check(t, reviewRoot, map[string]string{}, "REVIEW.md: missing: what a reviewer of this repository must check")
	check(t, reviewDesign, map[string]string{"REVIEW.md": "", "DESIGN.md": "", "a/REVIEW.md": ""},
		"a/REVIEW.md: no DESIGN.md beside it: put the notes in the closest directory that has one")
}

func TestTodo(t *testing.T) {
	todo, fixme := "TO"+"DO", "FIX"+"ME"
	check(t, codeTodoIssue, map[string]string{
		"a.go":     "// " + todo + "(#12): fine\n// " + todo + ": not\nx := 1 // " + fixme + "(soon)\n",
		"b.sh":     "# " + todo + "(boogie-sh/repocheck#3) " + todo + "(https://github.com/boogie-sh/repocheck/issues/4)\n",
		"c.md":     todo + ": documents are not this rule's\n",
		"d.bin":    "\x00" + todo,
		"e.go":     "var " + todo + "s = 1 // an identifier\n",
		"f.go":     "// " + todo + "(&#123;)\n",
		"g/h.yaml": "# " + todo + "\n",
	}, "a.go:2: "+todo+" without an issue: write "+todo+"(#123), or open the issue",
		"a.go:3: "+fixme+" without an issue: write "+fixme+"(#123), or open the issue",
		"f.go:1: "+todo+" without an issue: write "+todo+"(#123), or open the issue",
		"g/h.yaml:1: "+todo+" without an issue: write "+todo+"(#123), or open the issue")
}

func TestADRCommand(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	r, err := repocheck.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := adrCommand(r, []string{"new", "Planning", "is", "in", "issues"}, &out); err != nil {
		t.Fatal(err)
	}
	name := strings.TrimSpace(out.String())
	if !strings.HasPrefix(name, "docs/adr/") || !strings.HasSuffix(name, "-planning-is-in-issues.md") {
		t.Fatalf("wrote %q", name)
	}
	r, _ = repocheck.Open(dir)
	for _, rule := range []repocheck.Rule{adrFormat, adrIndex} {
		if f := rule.Check(r); len(f) != 0 {
			t.Errorf("%s after adr new: %+v", rule.ID, f)
		}
	}
	readme, _ := os.ReadFile(filepath.Join(dir, "docs/adr/README.md"))
	if !strings.Contains(string(readme), "| Planning is in issues | Proposed |") {
		t.Errorf("index:\n%s", readme)
	}
	if err := adrCommand(r, []string{"old"}, &out); err == nil {
		t.Error("no usage error")
	}
}

// TestConforms holds this repository to its own standard.
func TestConforms(t *testing.T) {
	r, err := repocheck.Open(".")
	if err != nil {
		t.Skip("not in a git work tree:", err)
	}
	cfg, err := repocheck.LoadConfig(r)
	if err != nil {
		t.Fatal(err)
	}
	rep, err := repocheck.Run(r, []repocheck.Set{Set()}, cfg, repocheck.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, res := range rep.Results {
		if res.Waived == nil {
			t.Errorf("%s:%d: %s [%s] %s", res.Path, res.Line, res.Severity, res.Rule, res.Message)
		}
	}
}

func TestAgentsMemory(t *testing.T) {
	check(t, agentsMemory, map[string]string{}, "AGENTS.md: missing (repocheck fix writes it)")
	edits, err := agentsMemory.Fix(repochecktest.Repo(map[string]string{}))
	if err != nil || len(edits) != 1 || !strings.HasPrefix(string(edits[0].Content), "# Working in this repository\n\n"+memoryBegin+"\n## Memory\n") {
		t.Fatalf("a new AGENTS.md: %v %+v", err, edits)
	}
	own := "# Mine\n\nRules of my own.\n\n" + memoryBegin + "\n" + memory + memoryEnd + "\n\nMore.\n"
	check(t, agentsMemory, map[string]string{"AGENTS.md": own})
	check(t, agentsMemory, map[string]string{"AGENTS.md": strings.Replace(own, "never in", "or in", 1)},
		"AGENTS.md: the generated block between "+memoryBegin+" and "+memoryEnd+" is stale (repocheck fix regenerates it)")
}

// TestInit holds the files init starts a repository with to the standard: all that is
// left is the lock, which needs boogie and a store.
func TestInit(t *testing.T) {
	for _, tc := range []struct {
		name, gomod, run string
	}{
		{"plain", "", "go run github.com/boogie-sh/repocheck/cmd/repocheck@latest"},
		{"module", "module example.com/m\n\ngo 1.26\n", "go test ./...\n      go run github.com/boogie-sh/repocheck/cmd/repocheck@latest"},
		{"tool", "module example.com/m\n\ngo 1.26\n\ntool github.com/boogie-sh/repocheck/cmd/repocheck\n", "go test ./...\n      go tool repocheck\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if tc.gomod != "" {
				os.WriteFile(filepath.Join(dir, "go.mod"), []byte(tc.gomod), 0o644)
			}
			rep, _, err := repocheck.Init(dir, []repocheck.Set{Set()}, repocheck.Options{}, repocheck.InitOptions{})
			if err != nil {
				t.Fatal(err)
			}
			var left []string
			for _, res := range rep.Results {
				left = append(left, res.Rule)
			}
			if !slices.Equal(left, []string{"ci.lock"}) {
				t.Errorf("left: %v", left)
			}
			b, _ := os.ReadFile(filepath.Join(dir, ".boogie/ci.yaml"))
			if !strings.Contains(string(b), tc.run) {
				t.Errorf("ci.yaml runs:\n%s", b)
			}
		})
	}
}
