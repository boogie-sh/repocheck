package adr

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

const good = `# 26-12-26-417 — ADRs live in the repository

- **Status**: Accepted (§2 superseded by
  [27-01-02-001](27-01-02-001-x.md))
- **Date**: 2026-12-26
- **Supersedes**: 0001, [26-01-01-111](26-01-01-111-y.md)

## Context

c

` + "```md\n## Not a section\n```" + `

## Decision

d

## Alternatives rejected

a

## Consequences

c

## Deferred

- one, #12
`

func problems(a *ADR) []string {
	var out []string
	for _, p := range a.Problems {
		out = append(out, p.Message)
	}
	return out
}

func TestParse(t *testing.T) {
	a := Parse("docs/adr/26-12-26-417-adrs-live-in-the-repository.md", []byte(good))
	if len(a.Problems) != 0 {
		t.Fatalf("problems: %q", problems(a))
	}
	if a.ID != "26-12-26-417" || a.Title != "ADRs live in the repository" || a.Date != "2026-12-26" ||
		a.Status != "Accepted (§2 superseded by [27-01-02-001](27-01-02-001-x.md))" ||
		!slices.Equal(a.Supersedes, []string{"0001", "26-01-01-111"}) || a.SupersededBy != "" {
		t.Errorf("parsed %+v", a)
	}
	if d := a.Section("Deferred"); d == nil || d.Line != 28 || !slices.Contains(d.Lines, "- one, #12") {
		t.Errorf("deferred %+v", d)
	}
	sup := Parse("docs/adr/0001-a.md", []byte("# 0001 — A\n\n- **Status**: Superseded by [26-12-26-417](x.md)\n- **Date**: 2026-01-01\n\n## Context\n## Decision\n## Alternatives rejected\n## Consequences\n"))
	if sup.SupersededBy != "26-12-26-417" || len(sup.Problems) != 0 {
		t.Errorf("superseded: %q %q", sup.SupersededBy, problems(sup))
	}
}

func TestParseProblems(t *testing.T) {
	for name, c := range map[string]struct{ file, text, want string }{
		"file name":  {"docs/adr/12-a.md", good, "the name is not"},
		"title id":   {"docs/adr/26-12-26-418-a.md", good, "the title's ID 26-12-26-417 is not the file name's"},
		"no title":   {"docs/adr/0001-a.md", "Title\n", "the first line is not"},
		"empty":      {"docs/adr/0001-a.md", "\n\n", "the file is empty"},
		"status":     {"docs/adr/26-12-26-417-a.md", strings.Replace(good, "Accepted (", "Done (", 1), "the status"},
		"no status":  {"docs/adr/26-12-26-417-a.md", strings.Replace(good, "- **Status**:", "- **State**:", 1), "no \"- **Status**:\""},
		"date":       {"docs/adr/26-12-26-417-a.md", strings.Replace(good, "2026-12-26", "Dec 26", 1), "no \"- **Date**: YYYY-MM-DD\""},
		"supersedes": {"docs/adr/26-12-26-417-a.md", strings.Replace(good, "0001,", "ADR 1,", 1), "the Supersedes entry \"ADR 1\""},
		"extra":      {"docs/adr/26-12-26-417-a.md", good + "\n## Notes\n", "the section \"Notes\" is not one of"},
		"twice":      {"docs/adr/26-12-26-417-a.md", good + "\n## Decision\n", "the section \"Decision\" is there twice"},
		"order":      {"docs/adr/26-12-26-417-a.md", strings.Replace(good, "## Context\n", "## Zz\n", 1) + "\n", "no \"## Context\" section"},
		"late":       {"docs/adr/0001-a.md", "# 0001 — A\n\n- **Status**: Proposed\n- **Date**: 2026-01-01\n\n## Decision\n## Context\n## Alternatives rejected\n## Consequences\n", "the section \"Context\" is out of order"},
	} {
		got := strings.Join(problems(Parse(c.file, []byte(c.text))), "\n")
		if !strings.Contains(got, c.want) {
			t.Errorf("%s: problems %q, want one with %q", name, got, c.want)
		}
	}
}

func TestIndex(t *testing.T) {
	got := Index([]*ADR{
		{Path: "docs/adr/26-12-26-417-b.md", ID: "26-12-26-417", Title: "B | b", Status: "Proposed"},
		{Path: "docs/adr/0002-a.md", ID: "0002", Title: "A", Status: "Accepted"},
	})
	want := "| ADR | Title | Status |\n|---|---|---|\n" +
		"| [0002](0002-a.md) | A | Accepted |\n" +
		"| [26-12-26-417](26-12-26-417-b.md) | B \\| b | Proposed |\n"
	if got != want {
		t.Errorf("index:\n%s\nwant:\n%s", got, want)
	}
}

func TestNew(t *testing.T) {
	day := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	id, err := NewID(day, []string{"26-12-26-000"})
	if err != nil || !strings.HasPrefix(id, "26-12-26-") || len(id) != 12 || id == "26-12-26-000" {
		t.Fatalf("NewID %q %v", id, err)
	}
	if s := Slug("A rule’s check isn't PLAN.md!"); s != "a-rules-check-isnt-plan-md" {
		t.Errorf("slug %q", s)
	}
	a := Parse("docs/adr/"+id+"-x.md", []byte(New(id, "X", day)))
	if len(a.Problems) != 0 || a.Status != "Proposed" || a.Date != "2026-12-26" {
		t.Errorf("a new ADR: %q %+v", problems(a), a)
	}
	var all []string
	for n := range 1000 {
		all = append(all, day.Format("06-01-02-")+strings.Repeat("0", 3-len(itoa(n)))+itoa(n))
	}
	if _, err := NewID(day, all); err == nil {
		t.Error("no error with every ID taken")
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

func TestTemplateParses(t *testing.T) {
	a := Parse("docs/adr/0001-x.md", []byte(strings.Replace(strings.Replace(Template, "YY-MM-DD-RRR", "0001", 1), "YYYY-MM-DD", "2026-01-01", 1)))
	if len(a.Problems) != 0 {
		t.Errorf("the template, filled in: %q", problems(a))
	}
}
