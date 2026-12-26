package repocheck

import (
	"cmp"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"
)

// ConfigRule is the ID repocheck reports its own configuration's problems under:
// a waiver of no known rule, an expired waiver, one that excuses nothing.
const ConfigRule = "repocheck.config"

// A Result is one finding of one rule, and the waiver that excuses it, if any.
type Result struct {
	Rule     string
	Set      string
	Severity Severity
	Finding
	Waived *Waiver
}

// A Report is a run's results, sorted by path, line and rule.
type Report struct {
	Results  []Result
	Errors   int
	Warnings int
	Waived   int
	Rules    int // rules that applied
}

// Failed says whether the run should fail: an unwaived error.
func (rep *Report) Failed() bool { return rep.Errors > 0 }

// Options narrow a run.
type Options struct {
	// Only, when set, runs just these rule IDs.
	Only []string
	// Today decides which waivers have expired; the zero time means now.
	Today time.Time
}

// Run checks the repository with every rule of the sets, applying the config's
// waivers.
func Run(r *Repo, sets []Set, cfg *Config, opt Options) (*Report, error) {
	if err := validate(sets); err != nil {
		return nil, err
	}
	today := opt.Today
	if today.IsZero() {
		today = time.Now()
	}
	today = today.UTC().Truncate(24 * time.Hour)

	known := map[string]bool{ConfigRule: true}
	for _, s := range sets {
		for _, rule := range s.Rules {
			known[rule.ID] = true
		}
	}
	rep := &Report{}
	used := make([]bool, len(cfg.Waivers))
	add := func(res Result) {
		if res.Rule != ConfigRule {
			for i := range cfg.Waivers {
				w := &cfg.Waivers[i]
				if w.Rule == res.Rule && w.covers(res.Path) {
					used[i] = true
					if !w.expired(today) {
						res.Waived = w
						break
					}
				}
			}
		}
		switch {
		case res.Waived != nil:
			rep.Waived++
		case res.Severity == Warning:
			rep.Warnings++
		default:
			rep.Errors++
		}
		rep.Results = append(rep.Results, res)
	}

	for _, s := range sets {
		for _, rule := range s.Rules {
			if len(opt.Only) > 0 && !slices.Contains(opt.Only, rule.ID) {
				continue
			}
			if rule.Check == nil || (rule.Applies != nil && !rule.Applies(r)) {
				continue
			}
			rep.Rules++
			for _, f := range rule.Check(r) {
				f.Path = path.Clean(f.Path)
				if f.Path == "." {
					f.Path = ""
				}
				sev := cmp.Or(f.Severity, rule.Severity, Error)
				add(Result{Rule: rule.ID, Set: s.Name, Severity: sev, Finding: f})
			}
		}
	}

	// The configuration's own findings come last, once every waiver has had its chance.
	for i := range cfg.Waivers {
		w := &cfg.Waivers[i]
		if len(opt.Only) > 0 && !slices.Contains(opt.Only, w.Rule) {
			continue
		}
		cf := func(sev Severity, format string, args ...any) {
			add(Result{Rule: ConfigRule, Set: "repocheck", Severity: sev,
				Finding: Finding{Path: ConfigFile, Line: w.line, Message: fmt.Sprintf(format, args...)}})
		}
		switch {
		case !known[w.Rule]:
			cf(Error, "waiver of %s: no such rule", w.Rule)
		case w.expired(today):
			cf(Error, "waiver of %s expired on %s: conform, or renew it with a reason", w.Rule, w.Until)
		case !used[i]:
			cf(Warning, "waiver of %s excuses nothing: remove it", w.Rule)
		}
	}

	slices.SortStableFunc(rep.Results, func(a, b Result) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Line, b.Line), strings.Compare(a.Rule, b.Rule))
	})
	return rep, nil
}

// Fix runs the Fix of every rule with an unwaived finding, writes the edits under the
// repository's root, and checks again. It returns the new report and the paths it
// changed.
func Fix(r *Repo, sets []Set, cfg *Config, opt Options) (*Report, []string, error) {
	if r.Root == "" {
		return nil, nil, fmt.Errorf("fix needs a repository on disk")
	}
	rep, err := Run(r, sets, cfg, opt)
	if err != nil {
		return nil, nil, err
	}
	broken := map[string]bool{}
	for _, res := range rep.Results {
		if res.Waived == nil {
			broken[res.Rule] = true
		}
	}
	var changed []string
	for _, s := range sets {
		for _, rule := range s.Rules {
			if rule.Fix == nil || !broken[rule.ID] {
				continue
			}
			edits, err := rule.Fix(r)
			if err != nil {
				return nil, nil, fmt.Errorf("fix %s: %w", rule.ID, err)
			}
			for _, e := range edits {
				if err := writeEdit(r.Root, &e); err != nil {
					return nil, nil, fmt.Errorf("fix %s: %w", rule.ID, err)
				}
				changed = append(changed, e.Path)
			}
		}
	}
	slices.Sort(changed)
	changed = slices.Compact(changed)
	if len(changed) == 0 {
		return rep, nil, nil
	}
	r2, err := Open(r.Root)
	if err != nil {
		return nil, nil, err
	}
	cfg2, err := LoadConfig(r2)
	if err != nil {
		return nil, nil, err
	}
	rep, err = Run(r2, sets, cfg2, opt)
	return rep, changed, err
}

// writeEdit applies one edit under root, refusing a path outside it, and leaves
// e.Path clean.
func writeEdit(root string, e *Edit) error {
	p := path.Clean(e.Path)
	if p == "." || p == ".." || strings.HasPrefix(p, "../") || path.IsAbs(p) {
		return fmt.Errorf("edit outside the repository: %q", e.Path)
	}
	e.Path = p
	return writeFile(root, *e)
}
