// Package rules is the shared standard: the rules every boogie-sh repository follows,
// and STANDARD.md, which states them.
package rules

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/boogie-sh/repocheck"
	"github.com/boogie-sh/repocheck/adr"
)

//go:embed STANDARD.md
var doc string

// Set is the shared rule set.
func Set() repocheck.Set {
	return repocheck.Set{
		Name: "boogie-sh",
		Doc:  doc,
		Rules: []repocheck.Rule{
			// Documents
			docsNoPlans,
			docsDesign,
			docsDesignLength,
			{ID: "docs.design-current", Summary: "DESIGN.md describes the code as it is, never planned work or history."},
			// ADRs
			adrTemplate,
			adrIndex,
			adrFormat,
			adrUnique,
			adrSupersede,
			adrDeferredIssue,
			{ID: "adr.when", Summary: "An ADR is written for a decision with a rejected alternative or a deferral, lands Proposed, and is history once Accepted."},
			// Review notes
			reviewRoot,
			reviewDesign,
			{ID: "review.notes", Summary: "A REVIEW.md note is a directive pitfall for reviewers, written by the author of the fix, naming what prompted it."},
			// Agents
			agentsMemory,
			// CI
			ciConfigRule,
			ciLockRule,
			ciWorkflowRule,
			// Code
			codeTodoIssue,
			// repocheck
			repocheckLatest,
		},
		Init: initFiles,
		Commands: map[string]repocheck.Command{
			"adr": {Summary: `adr new "The decision, as a sentence": start an ADR`, Run: adrCommand},
		},
	}
}

// issueRef matches a reference to a GitHub issue: #123, owner/repo#123, or its URL.
var issueRef = regexp.MustCompile(`(?:^|[^\w&])(?:[\w.-]+/[\w.-]+)?#\d+\b|https://github\.com/[\w.-]+/[\w.-]+/issues/\d+`)

// planNames are documents that plan or track work, which belongs in issues.
var planNames = []string{"PLAN.md", "PLANS.md", "ROADMAP.md", "TO" + "DO.md", "TO" + "DOS.md", "BACKLOG.md", "MILESTONES.md"}

var docsNoPlans = repocheck.Rule{
	ID:      "docs.no-plans",
	Summary: "No plan, roadmap or to-do documents; planning and tracking are GitHub issues.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, f := range r.Files() {
			if slices.ContainsFunc(planNames, func(n string) bool { return strings.EqualFold(n, path.Base(f)) }) {
				out = append(out, repocheck.Finding{Path: f, Message: "plans and tracking belong in GitHub issues, not the repository"})
			}
		}
		for _, dir := range []string{"docs/plans", "docs/tasks", "docs/roadmap"} {
			if r.HasDir(dir) {
				out = append(out, repocheck.Finding{Path: dir, Message: "plans and tracking belong in GitHub issues, not the repository"})
			}
		}
		return out
	},
}

var docsDesign = repocheck.Rule{
	ID:      "docs.design",
	Summary: "The root has a DESIGN.md; design documents are named DESIGN.md.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		if !r.Has("DESIGN.md") {
			out = append(out, repocheck.Finding{Path: "DESIGN.md", Message: "missing: how the repository works, as it is now"})
		}
		for _, f := range r.Files() {
			if base := path.Base(f); strings.EqualFold(base, "design.md") && base != "DESIGN.md" {
				out = append(out, repocheck.Finding{Path: f, Message: "name it DESIGN.md"})
			}
		}
		return out
	},
}

// The length budget of a DESIGN.md: past the first it warns, past the second it fails.
const designWarn, designMax = 300, 600

var docsDesignLength = repocheck.Rule{
	ID:      "docs.design-length",
	Summary: fmt.Sprintf("A DESIGN.md is at most %d lines (a warning past %d); a longer one splits into the directories it describes.", designMax, designWarn),
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, f := range r.Files() {
			if path.Base(f) != "DESIGN.md" {
				continue
			}
			switch n := len(r.Lines(f)); {
			case n > designMax:
				out = append(out, repocheck.Finding{Path: f, Message: fmt.Sprintf("%d lines, over %d: move parts into DESIGN.md files beside the code they describe", n, designMax)})
			case n > designWarn:
				out = append(out, repocheck.Finding{Path: f, Severity: repocheck.Warning, Message: fmt.Sprintf("%d lines, over %d", n, designWarn)})
			}
		}
		return out
	},
}

var adrTemplate = repocheck.ManagedFile("adr.template", "docs/adr/template.md is the standard's ADR template.",
	adr.Dir+"/template.md", []byte(adr.Template), 0)

var adrIndex = repocheck.ManagedBlock("adr.index", "docs/adr/README.md holds the generated index of every ADR.",
	adr.Dir+"/README.md", adr.IndexBegin, adr.IndexEnd, []byte(adr.Readme),
	func(r *repocheck.Repo) (string, error) { return adr.Index(records(r)), nil })

// records parses every ADR in the repository.
func records(r *repocheck.Repo) []*adr.ADR {
	var out []*adr.ADR
	for _, f := range r.Under(adr.Dir) {
		if adr.IsRecord(f) {
			b, _ := r.Read(f)
			out = append(out, adr.Parse(f, b))
		}
	}
	return out
}

var adrFormat = repocheck.Rule{
	ID:      "adr.format",
	Summary: "Every ADR follows the template: <ID>-slug.md, title, Status, Date, and the standard sections in order.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, a := range records(r) {
			for _, p := range a.Problems {
				out = append(out, repocheck.Finding{Path: a.Path, Line: p.Line, Message: p.Message})
			}
		}
		return out
	},
}

var adrUnique = repocheck.Rule{
	ID:      "adr.unique",
	Summary: "ADR IDs are unique; on a collision, the later ADR draws a new suffix.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		first := map[string]string{}
		for _, a := range records(r) {
			if a.ID == "" {
				continue
			}
			if prev, ok := first[a.ID]; ok {
				out = append(out, repocheck.Finding{Path: a.Path, Message: fmt.Sprintf("ID %s is also %s's: draw a new suffix for the newer one", a.ID, prev)})
				continue
			}
			first[a.ID] = a.Path
		}
		return out
	},
}

var adrSupersede = repocheck.Rule{
	ID:      "adr.supersede",
	Summary: `"Superseded by B" on A and "Supersedes: A" on B always appear together.`,
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		all := records(r)
		byID := map[string]*adr.ADR{}
		for _, a := range all {
			byID[a.ID] = a
		}
		var out []repocheck.Finding
		for _, a := range all {
			if b := a.SupersededBy; b != "" {
				switch other := byID[b]; {
				case other == nil:
					out = append(out, repocheck.Finding{Path: a.Path, Message: fmt.Sprintf("superseded by %s, which does not exist", b)})
				case !slices.Contains(other.Supersedes, a.ID):
					out = append(out, repocheck.Finding{Path: other.Path, Message: fmt.Sprintf("%s says %s supersedes it: add \"- **Supersedes**: %s\"", a.ID, b, a.ID)})
				}
			}
			for _, s := range a.Supersedes {
				switch other := byID[s]; {
				case other == nil:
					out = append(out, repocheck.Finding{Path: a.Path, Message: fmt.Sprintf("supersedes %s, which does not exist", s)})
				case other.SupersededBy != a.ID:
					out = append(out, repocheck.Finding{Path: other.Path, Message: fmt.Sprintf("%s supersedes it: set its status to \"Superseded by %s\"", a.ID, a.ID)})
				}
			}
		}
		return out
	},
}

var adrDeferredIssue = repocheck.Rule{
	ID:      "adr.deferred-issue",
	Summary: "Each item of an ADR's Deferred section cites the GitHub issue that tracks it.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, a := range records(r) {
			s := a.Section("Deferred")
			if s == nil {
				continue
			}
			for _, it := range items(s) {
				if !issueRef.MatchString(it.text) {
					out = append(out, repocheck.Finding{Path: a.Path, Line: it.line, Message: "a deferral cites the issue that tracks it (#123, owner/repo#123 or its URL)"})
				}
			}
		}
		return out
	},
}

type item struct {
	line int
	text string
}

// items splits a section into its top-level list items, or one item for prose.
func items(s *adr.Section) []item {
	var out []item
	for i, l := range s.Lines {
		switch {
		case strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* "):
			out = append(out, item{line: s.Line + 1 + i, text: l})
		case strings.TrimSpace(l) == "" || strings.HasPrefix(strings.TrimSpace(l), "<!--"):
		case len(out) > 0:
			out[len(out)-1].text += "\n" + l
		default:
			out = append(out, item{line: s.Line + 1 + i, text: l})
		}
	}
	return out
}

var reviewRoot = repocheck.Rule{
	ID:      "review.root",
	Summary: "The root has a REVIEW.md.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		if r.Has("REVIEW.md") {
			return nil
		}
		return []repocheck.Finding{{Path: "REVIEW.md", Message: "missing: what a reviewer of this repository must check"}}
	},
}

var reviewDesign = repocheck.Rule{
	ID:      "review.design",
	Summary: "A REVIEW.md has a DESIGN.md beside it.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, f := range r.Files() {
			if path.Base(f) == "REVIEW.md" && !r.Has(path.Join(path.Dir(f), "DESIGN.md")) {
				out = append(out, repocheck.Finding{Path: f, Message: "no DESIGN.md beside it: put the notes in the closest directory that has one"})
			}
		}
		return out
	},
}

// todoRx finds a to-do marker and what follows it in parentheses. The words are
// split here so this file has none of its own.
var todoRx = regexp.MustCompile(`\b(` + "TO" + "DO" + `|` + "FIX" + "ME" + `)\b(\(([^)]*)\))?`)

var codeTodoIssue = repocheck.Rule{
	ID:      "code.todo-issue",
	Summary: "A to-do in code names its GitHub issue: TODO(#123).",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		var out []repocheck.Finding
		for _, f := range r.Files() {
			if path.Ext(f) == ".md" {
				continue // documents are docs.no-plans's
			}
			b, err := r.Read(f)
			if err != nil || len(b) > 1<<20 || slices.Contains(b[:min(len(b), 8000)], 0) {
				continue
			}
			for i, l := range strings.Split(string(b), "\n") {
				for _, m := range todoRx.FindAllStringSubmatch(l, -1) {
					if m[2] == "" || !issueRef.MatchString(m[3]) {
						out = append(out, repocheck.Finding{Path: f, Line: i + 1, Message: m[1] + " without an issue: write " + m[1] + "(#123), or open the issue"})
					}
				}
			}
		}
		return out
	},
}

// adrCommand is "repocheck adr new <title>".
func adrCommand(r *repocheck.Repo, args []string, stdout io.Writer) error {
	if len(args) < 2 || args[0] != "new" {
		return fmt.Errorf(`usage: repocheck adr new "The decision, as a sentence"`)
	}
	if r.Root == "" {
		return fmt.Errorf("needs a repository on disk")
	}
	title := strings.TrimSpace(strings.Join(args[1:], " "))
	all := records(r)
	var taken []string
	for _, a := range all {
		taken = append(taken, a.ID)
	}
	now := time.Now()
	id, err := adr.NewID(now, taken)
	if err != nil {
		return err
	}
	slug := adr.Slug(title)
	if title == "" || slug == "" {
		return fmt.Errorf("the title needs words")
	}
	name := path.Join(adr.Dir, id+"-"+slug+".md")
	text := adr.New(id, title, now)
	if err := os.MkdirAll(filepath.Join(r.Root, adr.Dir), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(r.Root, name), []byte(text), 0o644); err != nil { //nolint:gosec // a document
		return err
	}

	readme := filepath.Join(r.Root, adr.Dir, "README.md")
	cur, err := os.ReadFile(readme) //nolint:gosec // the repository's own file
	if os.IsNotExist(err) {
		cur, err = []byte(adr.Readme), nil
	}
	if err != nil {
		return err
	}
	updated, err := repocheck.ReplaceBlock(cur, adr.IndexBegin, adr.IndexEnd, adr.Index(append(all, adr.Parse(name, []byte(text)))))
	if err != nil {
		return fmt.Errorf("%s/README.md: %w", adr.Dir, err)
	}
	if err := os.WriteFile(readme, updated, 0o644); err != nil { //nolint:gosec // a document
		return err
	}
	_, err = fmt.Fprintln(stdout, name)
	return err
}
