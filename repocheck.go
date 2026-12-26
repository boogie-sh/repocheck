// Package repocheck checks a repository against its conventions: rules with stable IDs,
// each a check over the files git sees, waived only with a reason.
//
// A program runs repocheck with the rule sets it wants: the shared set (package rules) and
// any of the repository's own. See Main.
package repocheck

import (
	"fmt"
	"io"
	"regexp"
	"runtime/debug"
	"strings"
)

// Severity is how a finding counts: an error fails the run, a warning does not. The
// zero value means "the rule's own".
type Severity int

const (
	Error Severity = iota + 1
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
	// Severity of the rule's findings, unless a finding sets its own; Error when zero.
	Severity Severity
	// Applies, when set, says whether the rule is for this repository at all
	// (a Go module, a recipe tree). A rule that does not apply reports nothing.
	Applies func(*Repo) bool
	// Check reports what does not conform. It reads the repository and changes
	// nothing. A rule with no Check is a judgment rule: stated in the document, for
	// whoever writes or reviews a change, and never run.
	Check func(*Repo) []Finding
	// Fix, when set, returns the edits that make the repository conform. repocheck fix
	// applies them and checks again. A rule with no Fix needs a person.
	Fix func(*Repo) ([]Edit, error)
}

// A Finding is one place that does not conform.
type Finding struct {
	Path    string // slash-separated, relative to the root; "" for the repository
	Line    int    // 1-based; 0 for the whole file
	Message string
	// Severity, when set, overrides the rule's for this finding (a length budget
	// that warns first and fails later).
	Severity Severity
}

// An Edit is one file change a Fix asks for: write Content (with Mode, 0644 when
// zero), or delete the file.
type Edit struct {
	Path    string
	Content []byte
	Mode    uint32
	Delete  bool
}

// A Command is a subcommand a set adds to repocheck, such as "adr new".
type Command struct {
	Summary string // one line, for usage
	// Run does the work in the repository r, with the arguments after the command's
	// name. It may write files under r.Root.
	Run func(r *Repo, args []string, stdout io.Writer) error
}

// A Set is a named group of rules, the document that states them, and any commands
// they need. Every rule in Rules has a heading "### <ID>" in Doc, and every such
// heading a rule (see repochecktest.CheckDoc), so the written standard and the checks
// cannot drift apart.
type Set struct {
	Name     string
	Doc      string
	Rules    []Rule
	Commands map[string]Command
	// Init, when set, returns the files the set starts a repository with, such as a
	// first DESIGN.md. repocheck init writes each one that is missing, and never one
	// that is there; the rules' fixes then write the rest.
	Init func(r *Repo) ([]Edit, error)
}

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*\.[a-z][a-z0-9-]*$`)

// ValidID says whether id has a rule ID's form.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// builtin are repocheck's own command names, which a set cannot take.
var builtin = map[string]bool{"check": true, "fix": true, "init": true, "rules": true, "doc": true}

// validate checks the sets together: well-formed, unique IDs and command names, and a
// summary for every rule. A set's mistakes are the program's, not the repository's.
func validate(sets []Set) error {
	seen := map[string]string{}
	cmds := map[string]string{}
	for _, s := range sets {
		for _, r := range s.Rules {
			if !ValidID(r.ID) {
				return fmt.Errorf("set %s: rule ID %q is not <area>.<name>", s.Name, r.ID)
			}
			if prev, ok := seen[r.ID]; ok {
				return fmt.Errorf("rule %s is in both set %s and set %s", r.ID, prev, s.Name)
			}
			if r.Summary == "" {
				return fmt.Errorf("set %s: rule %s has no Summary", s.Name, r.ID)
			}
			if r.Check == nil && r.Fix != nil {
				return fmt.Errorf("set %s: rule %s has a Fix but no Check", s.Name, r.ID)
			}
			seen[r.ID] = s.Name
		}
		for name, c := range s.Commands {
			if builtin[name] {
				return fmt.Errorf("set %s: command %q is repocheck's own", s.Name, name)
			}
			if prev, ok := cmds[name]; ok {
				return fmt.Errorf("command %s is in both set %s and set %s", name, prev, s.Name)
			}
			if c.Run == nil {
				return fmt.Errorf("set %s: command %s has no Run", s.Name, name)
			}
			cmds[name] = s.Name
		}
	}
	return nil
}

// Released is the version of module this program was built with, from the module
// proxy ("v1.2.0", or a pseudo-version) and so one a repository can pin; "" when the
// program was built from a work tree (go build, go run in a checkout), whose
// VCS-stamped version names a commit that may exist nowhere else.
func Released(module string) string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	if bi.Main.Path == module {
		for _, s := range bi.Settings {
			if strings.HasPrefix(s.Key, "vcs.") {
				return ""
			}
		}
		return released(bi.Main.Version)
	}
	for _, d := range bi.Deps {
		if d.Path == module {
			if d.Replace != nil {
				return ""
			}
			return released(d.Version)
		}
	}
	return ""
}

func released(v string) string {
	if v == "" || strings.HasPrefix(v, "(") || strings.Contains(v, "+") {
		return ""
	}
	return v
}
