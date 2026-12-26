package repocheck

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	os.WriteFile(filepath.Join(dir, ConfigFile), []byte("waivers:\n  - rule: docs.notes\n    paths: [NOTES]\n    reason: later\n"), 0o644)
	sets := []Set{{Name: "test", Doc: "# test\n", Rules: []Rule{
		ManagedFile("git.attributes", "the standard .gitattributes", ".gitattributes", []byte("* text=auto eol=lf\n"), 0),
		{ID: "docs.notes", Summary: "NOTES exists", Check: func(r *Repo) []Finding {
			if !r.Has("NOTES") {
				return []Finding{{Path: "NOTES", Message: "missing"}}
			}
			return nil
		}},
	}}}
	call := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := run(append([]string{"-C", dir}, args...), &out, &errb, sets)
		return code, out.String(), errb.String()
	}

	code, out, errs := call()
	if code != 1 || out != ".gitattributes: error [git.attributes] missing (repocheck fix writes it)\n" ||
		!strings.Contains(errs, "2 rules, 1 errors, 0 warnings, 1 waived") {
		t.Errorf("check: %d %q %q", code, out, errs)
	}
	if code, out, _ = call("-waived"); !strings.Contains(out, "NOTES: waived [docs.notes] missing (later)") {
		t.Errorf("-waived: %d %q", code, out)
	}
	code, out, _ = call("-json")
	var rep struct {
		Errors  int
		Results []struct{ Rule, Severity string }
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != 1 || rep.Errors != 1 || len(rep.Results) != 1 {
		t.Errorf("-json: %d %v %q", code, err, out)
	}
	if code, _, errs = call("fix"); code != 0 || !strings.Contains(errs, "wrote .gitattributes") {
		t.Errorf("fix: %d %q", code, errs)
	}
	if code, out, _ = call("rules"); code != 0 || !strings.Contains(out, "docs.notes") {
		t.Errorf("rules: %d %q", code, out)
	}
	if code, out, _ = call("doc"); code != 0 || out != "# test\n" {
		t.Errorf("doc: %d %q", code, out)
	}
	if code, _, _ = call("frobnicate"); code != 2 {
		t.Errorf("unknown command: %d", code)
	}
}
