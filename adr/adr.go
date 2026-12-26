// Package adr reads and writes architecture decision records in the standard's
// format (the same as discobox-ai's repository standard): one file per decision under docs/adr,
// named by an ID that is the date it was written plus three random digits.
package adr

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Dir is where a repository's ADRs are.
const Dir = "docs/adr"

// The index in Dir/README.md is the lines between these markers.
const (
	IndexBegin = "<!-- repocheck:adr-index -->"
	IndexEnd   = "<!-- /repocheck:adr-index -->"
)

// Sections every ADR has, in this order, and the one it may add at the end.
var (
	Required = []string{"Context", "Decision", "Alternatives rejected", "Consequences"}
	Optional = []string{"Deferred"}
)

// An ID is YY-MM-DD-RRR, or NNNN for an ADR numbered before dated IDs.
const idRE = `\d{2}-\d{2}-\d{2}-\d{3}|\d{4}`

// A reference to an ADR is its ID, bare or as a Markdown link's text.
const refRE = `(?:(` + idRE + `)|\[(` + idRE + `)\]\([^)\s]+\))`

var (
	fileRx   = regexp.MustCompile(`^(` + idRE + `)-([a-z0-9]+(?:-[a-z0-9]+)*)\.md$`)
	titleRx  = regexp.MustCompile(`^# (` + idRE + `) — (\S.*)$`)
	fieldRx  = regexp.MustCompile(`^- \*\*([A-Za-z ]+)\*\*: ?(.*)$`)
	statusRx = regexp.MustCompile(`^(Proposed|Accepted|Rejected|Superseded by ` + refRE + `)(?: \((.+)\))?$`)
	refRx    = regexp.MustCompile(`^` + refRE + `$`)
	dateRx   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// An ADR is one parsed record.
type ADR struct {
	Path         string
	ID           string
	Title        string
	Status       string // whole, note included
	Date         string
	SupersededBy string   // when Status is "Superseded by <ID>"
	Supersedes   []string // the Supersedes header's IDs
	Sections     []Section
	Problems     []Problem // what does not follow the format
}

// A Section is one "## " section: its heading, the line it starts on and its lines.
type Section struct {
	Name  string
	Line  int
	Lines []string
}

// A Problem is a format violation at a line (0 for the file).
type Problem struct {
	Line    int
	Message string
}

// IsRecord says whether a repository path is an ADR, not the README or template.
func IsRecord(p string) bool {
	base := path.Base(p)
	return path.Dir(p) == Dir && path.Ext(p) == ".md" && base != "README.md" && base != "template.md"
}

// Parse reads the ADR at repository path p.
func Parse(p string, data []byte) *ADR {
	a := &ADR{Path: p}
	bad := func(line int, format string, args ...any) {
		a.Problems = append(a.Problems, Problem{line, fmt.Sprintf(format, args...)})
	}
	if m := fileRx.FindStringSubmatch(path.Base(p)); m != nil {
		a.ID = m[1]
	} else {
		bad(0, "the name is not <ID>-lowercase-hyphenated-slug.md, with <ID> YY-MM-DD-RRR or NNNN")
	}

	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i == len(lines) {
		bad(0, "the file is empty")
		return a
	}
	if t := titleRx.FindStringSubmatch(lines[i]); t == nil {
		bad(i+1, "the first line is not \"# <ID> — Title\"")
	} else {
		if a.ID != "" && t[1] != a.ID {
			bad(i+1, "the title's ID %s is not the file name's, %s", t[1], a.ID)
		}
		a.ID = cmp.Or(a.ID, t[1])
		a.Title = t[2]
	}
	i++
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	header := i + 1
	fields := map[string]string{}
	for i < len(lines) {
		f := fieldRx.FindStringSubmatch(lines[i])
		if f == nil {
			break
		}
		value := []string{strings.TrimSpace(f[2])}
		for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "" &&
			(strings.HasPrefix(lines[i], " ") || strings.HasPrefix(lines[i], "\t")); i++ {
			value = append(value, strings.TrimSpace(lines[i]))
		}
		fields[f[1]] = strings.TrimSpace(strings.Join(value, " "))
	}
	a.Status, a.Date = fields["Status"], fields["Date"]
	switch s := statusRx.FindStringSubmatch(a.Status); {
	case a.Status == "":
		bad(header, "no \"- **Status**:\" header line")
	case s == nil:
		bad(header, "the status %q is not Proposed, Accepted, Rejected or \"Superseded by <ID>\", with an optional note in parentheses", a.Status)
	case strings.HasPrefix(s[1], "Superseded by "):
		a.SupersededBy = cmp.Or(s[2], s[3])
	}
	if !dateRx.MatchString(a.Date) {
		bad(header, "no \"- **Date**: YYYY-MM-DD\" header line")
	}
	if v, ok := fields["Supersedes"]; ok {
		for n := range strings.SplitSeq(v, ",") {
			n = strings.TrimSpace(n)
			if m := refRx.FindStringSubmatch(n); m != nil {
				a.Supersedes = append(a.Supersedes, cmp.Or(m[1], m[2]))
			} else {
				bad(header, "the Supersedes entry %q is not an ADR ID or a link to one", n)
			}
		}
	}

	fence := false
	for ; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(l, "## ") {
			a.Sections = append(a.Sections, Section{Name: strings.TrimSpace(l[3:]), Line: i + 1})
			continue
		}
		if n := len(a.Sections); n > 0 {
			a.Sections[n-1].Lines = append(a.Sections[n-1].Lines, l)
		}
	}
	a.checkSections(bad)
	return a
}

// checkSections reports sections that are not the standard's, missing or out of order.
func (a *ADR) checkSections(bad func(int, string, ...any)) {
	order := append(slices.Clone(Required), Optional...)
	last := -1
	have := map[string]bool{}
	for _, s := range a.Sections {
		k := slices.Index(order, s.Name)
		switch {
		case k < 0:
			bad(s.Line, "the section %q is not one of %s", s.Name, strings.Join(order, ", "))
		case have[s.Name]:
			bad(s.Line, "the section %q is there twice", s.Name)
		case k < last:
			bad(s.Line, "the section %q is out of order: %s", s.Name, strings.Join(order, ", "))
		}
		have[s.Name] = true
		last = max(last, k)
	}
	for _, s := range Required {
		if !have[s] {
			bad(0, "no \"## %s\" section", s)
		}
	}
}

// Section returns the named section, or nil.
func (a *ADR) Section(name string) *Section {
	for i := range a.Sections {
		if a.Sections[i].Name == name {
			return &a.Sections[i]
		}
	}
	return nil
}

// Index is the index table of the ADRs, by ID: numbered ADRs first, then dated ones
// in date order.
func Index(adrs []*ADR) string {
	sorted := slices.Clone(adrs)
	slices.SortFunc(sorted, func(x, y *ADR) int {
		return cmp.Or(strings.Compare(x.ID, y.ID), strings.Compare(x.Path, y.Path))
	})
	cell := strings.NewReplacer("|", `\|`)
	var b strings.Builder
	b.WriteString("| ADR | Title | Status |\n|---|---|---|\n")
	for _, a := range sorted {
		fmt.Fprintf(&b, "| [%s](%s) | %s | %s |\n", a.ID, path.Base(a.Path), cell.Replace(a.Title), cell.Replace(a.Status))
	}
	return b.String()
}

// NewID is a fresh ID for an ADR written on day, not one of taken.
func NewID(day time.Time, taken []string) (string, error) {
	prefix := day.Format("06-01-02-")
	free := []string{}
	for n := range 1000 {
		id := fmt.Sprintf("%s%03d", prefix, n)
		if !slices.Contains(taken, id) {
			free = append(free, id)
		}
	}
	if len(free) == 0 {
		return "", fmt.Errorf("every ID for %s is taken", day.Format(time.DateOnly))
	}
	return free[rand.IntN(len(free))], nil //nolint:gosec // an ID, not a secret
}

// Slug is the file-name form of a title: lower case, words joined by hyphens.
func Slug(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if r == '\'' || r == '’' {
			continue // "rule's" is rules, not rule-s
		}
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		} else {
			dash = true
		}
	}
	return b.String()
}

// New is the text of a new ADR, from the template: Proposed, dated day.
func New(id, title string, day time.Time) string {
	return fmt.Sprintf("# %s — %s\n\n- **Status**: Proposed\n- **Date**: %s\n", id, title, day.Format(time.DateOnly)) +
		Template[len(templateHead):]
}
