// Package repochecktest helps test rule sets: run a rule over files given in a map, and
// hold a set's written standard and its rules to each other.
package repochecktest

import (
	"bufio"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/boogie-sh/repocheck"
)

// Repo makes a repository of the given files: path to content. A content of the form
// "-> target" makes a symbolic link.
func Repo(files map[string]string) *repocheck.Repo {
	m := fstest.MapFS{}
	for name, content := range files {
		if target, ok := strings.CutPrefix(content, "-> "); ok {
			m[name] = &fstest.MapFile{Data: []byte(target), Mode: fs.ModeSymlink}
			continue
		}
		m[name] = &fstest.MapFile{Data: []byte(content), Mode: 0o644}
	}
	return repocheck.NewRepo(m, slices.Sorted(maps.Keys(files)))
}

// Findings runs one rule over the files and returns its findings' messages, each
// prefixed "path: " (or "path:line: "), or nil when the rule does not apply.
func Findings(t testing.TB, rule repocheck.Rule, files map[string]string) []string {
	t.Helper()
	r := Repo(files)
	if rule.Applies != nil && !rule.Applies(r) {
		return nil
	}
	var out []string
	for _, f := range rule.Check(r) {
		where := f.Path
		if f.Line > 0 {
			where += ":" + strconv.Itoa(f.Line)
		}
		out = append(out, where+": "+f.Message)
	}
	return out
}

// CheckDoc fails the test unless the set's document has a heading "### <ID>" for
// every rule and a rule for every such heading, so neither can change alone.
func CheckDoc(t testing.TB, s repocheck.Set) {
	t.Helper()
	documented := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(s.Doc))
	for sc.Scan() {
		if id, ok := strings.CutPrefix(sc.Text(), "### "); ok && repocheck.ValidID(strings.TrimSpace(id)) {
			documented[strings.TrimSpace(id)] = true
		}
	}
	for _, r := range s.Rules {
		if !documented[r.ID] {
			t.Errorf("set %s: rule %s has no \"### %s\" in its document", s.Name, r.ID, r.ID)
		}
		delete(documented, r.ID)
	}
	for _, id := range slices.Sorted(maps.Keys(documented)) {
		t.Errorf("set %s: the document states %s, but the set has no such rule", s.Name, id)
	}
}
