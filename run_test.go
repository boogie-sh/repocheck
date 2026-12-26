package groove_test

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/boogie-sh/groove"
	"github.com/boogie-sh/groove/groovetest"
)

// needsFile is a rule that each named file exists.
func needsFile(id string, names ...string) groove.Rule {
	return groove.Rule{
		ID:      id,
		Summary: "the files exist",
		Check: func(r *groove.Repo) []groove.Finding {
			var out []groove.Finding
			for _, n := range names {
				if !r.Has(n) {
					out = append(out, groove.Finding{Path: n, Message: "missing"})
				}
			}
			return out
		},
	}
}

func set(rules ...groove.Rule) []groove.Set {
	return []groove.Set{{Name: "test", Rules: rules}}
}

func config(t *testing.T, yaml string) *groove.Config {
	t.Helper()
	c, err := groove.ParseConfig([]byte(yaml))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var day = time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)

func lines(rep *groove.Report) []string {
	var out []string
	for _, res := range rep.Results {
		state := res.Severity.String()
		if res.Waived != nil {
			state = "waived"
		}
		out = append(out, res.Path+" "+state+" "+res.Rule+" "+res.Message)
	}
	return out
}

func TestRunWaivers(t *testing.T) {
	r := groovetest.Repo(map[string]string{"README.md": "x"})
	rules := set(
		needsFile("docs.license", "LICENSE"),
		needsFile("docs.notes", "a/NOTES", "b/NOTES"),
	)
	cfg := config(t, `
waivers:
  - rule: docs.notes
    paths: [a/]
    reason: a is generated
  - rule: docs.license
    reason: not decided
    until: 2027-01-09
  - rule: docs.notes
    paths: ["c/*"]
    reason: c is gone now
  - rule: docs.gone
    reason: a rule since retired
`)
	rep, err := groove.Run(r, rules, cfg, groove.Options{Today: day})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		".groove.yaml error groove.config waiver of docs.license expired on 2027-01-09: conform, or renew it with a reason",
		".groove.yaml warning groove.config waiver of docs.notes excuses nothing: remove it",
		".groove.yaml error groove.config waiver of docs.gone: no such rule",
		"LICENSE error docs.license missing",
		"a/NOTES waived docs.notes missing",
		"b/NOTES error docs.notes missing",
	}
	if got := lines(rep); !slices.Equal(got, want) {
		t.Errorf("results:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if rep.Errors != 4 || rep.Warnings != 1 || rep.Waived != 1 || rep.Rules != 2 || !rep.Failed() {
		t.Errorf("counts: %+v", *rep)
	}

	// On its last day a waiver still holds.
	rep, _ = groove.Run(r, rules, cfg, groove.Options{Today: time.Date(2027, 1, 9, 23, 0, 0, 0, time.UTC), Only: []string{"docs.license"}})
	if got := lines(rep); !slices.Equal(got, []string{"LICENSE waived docs.license missing"}) {
		t.Errorf("on the last day: %q", got)
	}
}

func TestRunAppliesAndSeverity(t *testing.T) {
	r := groovetest.Repo(map[string]string{"go.mod": "module x"})
	goOnly := needsFile("go.sum", "go.sum")
	goOnly.Applies = func(r *groove.Repo) bool { return r.Has("go.mod") }
	nodeOnly := needsFile("node.lock", "pnpm-lock.yaml")
	nodeOnly.Applies = func(r *groove.Repo) bool { return r.Has("package.json") }
	warn := needsFile("docs.design", "DESIGN.md")
	warn.Severity = groove.Warning
	rep, err := groove.Run(r, set(goOnly, nodeOnly, warn), &groove.Config{}, groove.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"DESIGN.md warning docs.design missing", "go.sum error go.sum missing"}
	if got := lines(rep); !slices.Equal(got, want) || rep.Rules != 2 {
		t.Errorf("got %q (%d rules), want %q", got, rep.Rules, want)
	}
}

func TestValidate(t *testing.T) {
	r := groovetest.Repo(nil)
	for name, sets := range map[string][]groove.Set{
		"bad id":          set(needsFile("License", "x")),
		"duplicate":       {{Name: "a", Rules: []groove.Rule{needsFile("a.b")}}, {Name: "b", Rules: []groove.Rule{needsFile("a.b")}}},
		"fix, no check":   set(groove.Rule{ID: "a.b", Summary: "s", Fix: func(*groove.Repo) ([]groove.Edit, error) { return nil, nil }}),
		"builtin command": {{Name: "a", Commands: map[string]groove.Command{"fix": {Summary: "s", Run: func(*groove.Repo, []string, io.Writer) error { return nil }}}}},
		"no summary":      set(groove.Rule{ID: "a.b", Check: func(*groove.Repo) []groove.Finding { return nil }}),
	} {
		if _, err := groove.Run(r, sets, &groove.Config{}, groove.Options{}); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestParseConfig(t *testing.T) {
	if c, err := groove.ParseConfig(nil); err != nil || len(c.Waivers) != 0 {
		t.Errorf("empty: %v %v", c, err)
	}
	for name, y := range map[string]string{
		"no reason":   "waivers:\n  - rule: a.b\n",
		"bad rule":    "waivers:\n  - rule: ab\n    reason: r\n",
		"bad date":    "waivers:\n  - rule: a.b\n    reason: r\n    until: soon\n",
		"bad pattern": "waivers:\n  - rule: a.b\n    reason: r\n    paths: ['[']\n",
		"unknown key": "waivers:\n  - rule: a.b\n    reason: r\n    because: x\n",
	} {
		if _, err := groove.ParseConfig([]byte(y)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	_, err := groove.ParseConfig([]byte("waivers:\n  - rule: a.b\n    reason: r\n  - rule: c.d\n"))
	if err == nil || !strings.Contains(err.Error(), ".groove.yaml:4:") {
		t.Errorf("error names the waiver's line: %v", err)
	}
}

// gitRepo makes a git work tree of the files in a temporary directory.
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	return dir
}

func TestOpen(t *testing.T) {
	dir := gitRepo(t, map[string]string{
		".gitignore":    "build/\n",
		"README.md":     "x",
		"cmd/a/main.go": "package main",
		"build/out":     "ignored",
	})
	r, err := groove.Open(filepath.Join(dir, "cmd"))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{".gitignore", "README.md", "cmd/a/main.go"}; !slices.Equal(r.Files(), want) {
		t.Errorf("files %q, want %q", r.Files(), want)
	}
	if !slices.Equal(r.TopDirs(), []string{"cmd"}) || !slices.Equal(r.Match("cmd/*/main.go"), []string{"cmd/a/main.go"}) {
		t.Errorf("top dirs %q, match %q", r.TopDirs(), r.Match("cmd/*/main.go"))
	}
	if _, err := r.Read("build/out"); err == nil {
		t.Error("read an ignored file")
	}
}

func TestFixManagedFile(t *testing.T) {
	dir := gitRepo(t, map[string]string{".gitattributes": "old\n"})
	rule := groove.ManagedFile("git.attributes", "the standard .gitattributes", ".gitattributes", []byte("* text=auto eol=lf\n"), 0)
	r, err := groove.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	rep, changed, err := groove.Fix(r, set(rule), &groove.Config{}, groove.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changed, []string{".gitattributes"}) || rep.Failed() {
		t.Errorf("changed %q, report %q", changed, lines(rep))
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".gitattributes")); string(b) != "* text=auto eol=lf\n" {
		t.Errorf("content %q", b)
	}

	escape := needsFile("a.b", "x")
	escape.Fix = func(*groove.Repo) ([]groove.Edit, error) { return []groove.Edit{{Path: "../x"}}, nil }
	if _, _, err := groove.Fix(r, set(escape), &groove.Config{}, groove.Options{}); err == nil {
		t.Error("an edit outside the repository was applied")
	}
}

func TestCheckDoc(t *testing.T) {
	s := groove.Set{Name: "test", Doc: "# x\n\n### a.b\n\ntext\n\n### Not an ID\n", Rules: []groove.Rule{needsFile("a.b")}}
	groovetest.CheckDoc(t, s)
}

func TestFindings(t *testing.T) {
	got := groovetest.Findings(t, needsFile("a.b", "LICENSE", "README.md"), map[string]string{"README.md": ""})
	if !slices.Equal(got, []string{"LICENSE: missing"}) {
		t.Errorf("%q", got)
	}
}
