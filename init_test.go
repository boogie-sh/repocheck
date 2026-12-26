package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	sets := []Set{{Name: "test", Doc: "# test\n",
		Rules: []Rule{
			ManagedFile("git.attributes", "the standard .gitattributes", ".gitattributes", []byte("* text=auto eol=lf\n"), 0),
			{ID: "docs.notes", Summary: "NOTES exists", Check: func(r *Repo) []Finding {
				if !r.Has("NOTES") {
					return []Finding{{Path: "NOTES", Message: "missing"}}
				}
				return nil
			}},
		},
		Init: func(r *Repo) ([]Edit, error) {
			return []Edit{{Path: "NOTES", Content: []byte("notes of " + filepath.Base(r.Root) + "\n")}}, nil
		},
	}}
	read := func(name string) string {
		b, _ := os.ReadFile(name)
		return string(b)
	}

	// A directory that does not exist becomes a repository that conforms.
	dir := filepath.Join(t.TempDir(), "proj")
	rep, changed, err := Init(dir, sets, Options{}, InitOptions{Tool: "example.com/tool@v1.0.0"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(changed, []string{".gitattributes", "NOTES"}) || rep.Failed() {
		t.Errorf("new: changed %v, %d errors", changed, rep.Errors)
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		t.Errorf("no git repository: %v", err)
	}
	if got := read(filepath.Join(dir, "NOTES")); got != "notes of proj\n" {
		t.Errorf("NOTES: %q", got)
	}

	// An existing repository keeps its files; a Go module that lists the tool is left
	// alone (go get would fail here, with no such module).
	os.WriteFile(filepath.Join(dir, "NOTES"), []byte("mine\n"), 0o644)
	os.Remove(filepath.Join(dir, ".gitattributes"))
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/proj\n\ngo 1.26\n\ntool example.com/tool\n"), 0o644)
	rep, changed, err = Init(dir, sets, Options{}, InitOptions{Tool: "example.com/tool@v1.0.0"})
	if err != nil || !slices.Equal(changed, []string{".gitattributes"}) || rep.Failed() {
		t.Errorf("again: %v, changed %v", err, changed)
	}
	if got := read(filepath.Join(dir, "NOTES")); got != "mine\n" {
		t.Errorf("NOTES overwritten: %q", got)
	}

	// A directory inside a repository is not one.
	sub := filepath.Join(dir, "sub")
	if _, _, err := Init(sub, sets, Options{}, InitOptions{}); err == nil || !strings.Contains(err.Error(), "inside the repository") {
		t.Errorf("subdirectory: %v", err)
	}
	if out, err := exec.Command("git", "-C", dir, "status", "--porcelain").Output(); err != nil || strings.Contains(string(out), "sub") {
		t.Errorf("subdirectory touched: %v %q", err, out)
	}
}
