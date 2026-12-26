// Package groove checks a repository against its conventions: rules with stable IDs,
// each a check over the files git sees, waived only with a reason.
//
// A program runs groove with the rule sets it wants: the shared set (package rules) and
// any of the repository's own. See Main.
package groove

import (
	"fmt"
	"regexp"
)

// Severity is how a finding counts: an error fails the run, a warning does not.
type Severity int

const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "warning"
	}
	return "error"
}

// A Rule is one convention. Its ID is the contract: the written standard names the
// rule by it, waivers match it, and it never changes meaning. Retire an ID rather
// than reuse it.
type Rule struct {
	// ID is "<area>.<name>", lower case, e.g. "git.attributes".
	ID string
	// Summary is one line: what a conforming repository has, not what is wrong.
	Summary string
	// Severity of every finding; Error unless set.
	Severity Severity
	// Applies, when set, says whether the rule is for this repository at all
	// (a Go module, a recipe tree). A rule that does not apply reports nothing.
	Applies func(*Repo) bool
	// Check reports what does not conform. It reads the repository and changes
	// nothing.
	Check func(*Repo) []Finding
	// Fix, when set, returns the edits that make the repository conform. groove fix
	// applies them and checks again. A rule with no Fix needs a person.
	Fix func(*Repo) ([]Edit, error)
}

// A Finding is one place that does not conform.
type Finding struct {
	Path    string // slash-separated, relative to the root; "" for the repository
	Line    int    // 1-based; 0 for the whole file
	Message string
}

// An Edit is one file change a Fix asks for: write Content (with Mode, 0644 when
// zero), or delete the file.
type Edit struct {
	Path    string
	Content []byte
	Mode    uint32
	Delete  bool
}

// A Set is a named group of rules and the document that states them. Every rule in
// Rules has a heading "### <ID>" in Doc, and every such heading a rule (see
// groovetest.CheckDoc), so the written standard and the checks cannot drift apart.
type Set struct {
	Name  string
	Doc   string
	Rules []Rule
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*$`)

// ValidID says whether id has a rule ID's form.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// validate checks the sets together: well-formed, unique IDs and a Check for every
// rule. A set's mistakes are the program's, not the repository's.
func validate(sets []Set) error {
	seen := map[string]string{}
	for _, s := range sets {
		for _, r := range s.Rules {
			if !ValidID(r.ID) {
				return fmt.Errorf("set %s: rule ID %q is not <area>.<name>", s.Name, r.ID)
			}
			if prev, ok := seen[r.ID]; ok {
				return fmt.Errorf("rule %s is in both set %s and set %s", r.ID, prev, s.Name)
			}
			if r.Check == nil {
				return fmt.Errorf("set %s: rule %s has no Check", s.Name, r.ID)
			}
			if r.Summary == "" {
				return fmt.Errorf("set %s: rule %s has no Summary", s.Name, r.ID)
			}
			seen[r.ID] = s.Name
		}
	}
	return nil
}
