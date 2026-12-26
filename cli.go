package groove

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// Main is a groove command over the given rule sets: a repository's own program
// passes the shared set and its own, and calls nothing else.
//
//	groove [check]   report findings; exit 1 on an unwaived error
//	groove fix       apply the fixes rules have, then check again
//	groove rules     list every rule
//	groove doc       print the written standard of every set
func Main(sets ...Set) {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, sets))
}

func run(args []string, stdout, stderr io.Writer, sets []Set) int {
	fl := flag.NewFlagSet("groove", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir := fl.String("C", ".", "the repository: any directory in its work tree")
	asJSON := fl.Bool("json", false, "print the report as JSON")
	showWaived := fl.Bool("waived", false, "list waived findings too")
	only := fl.String("only", "", "run only these rules (comma-separated IDs)")
	fl.Usage = func() {
		fmt.Fprintln(stderr, "usage: groove [flags] [check | fix | rules | doc]")
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		return 2
	}
	cmd := "check"
	if fl.NArg() > 0 {
		cmd = fl.Arg(0)
	}
	if fl.NArg() > 1 {
		fl.Usage()
		return 2
	}
	if err := validate(sets); err != nil {
		fmt.Fprintln(stderr, "groove:", err)
		return 2
	}

	switch cmd {
	case "rules":
		for _, s := range sets {
			for _, r := range s.Rules {
				sev := ""
				if r.Severity == Warning {
					sev = " (warning)"
				}
				fmt.Fprintf(stdout, "%-28s %s%s\n", r.ID, r.Summary, sev)
			}
		}
		return 0
	case "doc":
		for i, s := range sets {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			if _, err := io.WriteString(stdout, strings.TrimSuffix(s.Doc, "\n")+"\n"); err != nil {
				fmt.Fprintln(stderr, "groove:", err)
				return 2
			}
		}
		return 0
	case "check", "fix":
	default:
		fl.Usage()
		return 2
	}

	opt := Options{}
	if *only != "" {
		opt.Only = strings.Split(*only, ",")
	}
	repo, err := Open(*dir)
	if err != nil {
		fmt.Fprintln(stderr, "groove:", err)
		return 2
	}
	cfg, err := LoadConfig(repo)
	if err != nil {
		fmt.Fprintln(stderr, "groove:", err)
		return 2
	}
	var rep *Report
	if cmd == "fix" {
		var changed []string
		rep, changed, err = Fix(repo, sets, cfg, opt)
		for _, p := range changed {
			fmt.Fprintln(stderr, "groove: wrote", p)
		}
	} else {
		rep, err = Run(repo, sets, cfg, opt)
	}
	if err != nil {
		fmt.Fprintln(stderr, "groove:", err)
		return 2
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(jsonReport(rep, *showWaived)); err != nil {
			fmt.Fprintln(stderr, "groove:", err)
			return 2
		}
	} else {
		for _, res := range rep.Results {
			if res.Waived != nil && !*showWaived {
				continue
			}
			fmt.Fprintln(stdout, format(res))
		}
		fmt.Fprintf(stderr, "groove: %d rules, %d errors, %d warnings, %d waived\n",
			rep.Rules, rep.Errors, rep.Warnings, rep.Waived)
	}
	if rep.Failed() {
		return 1
	}
	return 0
}

// format is one result as a line, "path:line: severity [rule] message".
func format(res Result) string {
	where := res.Path
	if where == "" {
		where = "."
	}
	if res.Line > 0 {
		where = fmt.Sprintf("%s:%d", where, res.Line)
	}
	sev := res.Severity.String()
	if res.Waived != nil {
		sev = "waived"
	}
	msg := res.Message
	if res.Waived != nil {
		msg += " (" + res.Waived.Reason + ")"
	}
	return fmt.Sprintf("%s: %s [%s] %s", where, sev, res.Rule, msg)
}

type jsonResult struct {
	Rule     string `json:"rule"`
	Set      string `json:"set"`
	Severity string `json:"severity"`
	Path     string `json:"path,omitempty"`
	Line     int    `json:"line,omitempty"`
	Message  string `json:"message"`
	Waived   string `json:"waived,omitempty"`
}

func jsonReport(rep *Report, showWaived bool) any {
	out := struct {
		Results  []jsonResult `json:"results"`
		Rules    int          `json:"rules"`
		Errors   int          `json:"errors"`
		Warnings int          `json:"warnings"`
		Waived   int          `json:"waived"`
	}{Results: []jsonResult{}, Rules: rep.Rules, Errors: rep.Errors, Warnings: rep.Warnings, Waived: rep.Waived}
	for _, res := range rep.Results {
		if res.Waived != nil && !showWaived {
			continue
		}
		out.Results = append(out.Results, jsonResult{
			Rule: res.Rule, Set: res.Set, Severity: res.Severity.String(),
			Path: res.Path, Line: res.Line, Message: res.Message, Waived: reason(res),
		})
	}
	return out
}

func reason(res Result) string {
	if res.Waived == nil {
		return ""
	}
	return res.Waived.Reason
}
