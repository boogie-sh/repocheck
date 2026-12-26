package repocheck

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
)

// Main is a repocheck command over the given rule sets: a repository's own program
// passes the shared set and its own, and calls nothing else.
//
//	repocheck [check]     report findings; exit 1 on an unwaived error
//	repocheck fix         apply the fixes rules have, then check again
//	repocheck init [dir]  start a repository in dir, or bring the one there in
//	repocheck rules       list every rule
//	repocheck doc         print the written standard of every set
//	repocheck <name>      a command a set adds, such as adr
func Main(sets ...Set) {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, sets))
}

func run(args []string, stdout, stderr io.Writer, sets []Set) int {
	fl := flag.NewFlagSet("repocheck", flag.ContinueOnError)
	fl.SetOutput(stderr)
	dir := fl.String("C", ".", "the repository: any directory in its work tree")
	asJSON := fl.Bool("json", false, "print the report as JSON")
	showWaived := fl.Bool("waived", false, "list waived findings too")
	only := fl.String("only", "", "run only these rules (comma-separated IDs)")
	fl.Usage = func() {
		fmt.Fprintln(stderr, "usage: repocheck [flags] [check | fix | rules | doc]")
		fmt.Fprintln(stderr, "       repocheck [flags] init [-no-tool] [dir]: start a repository in dir (-C's by default), or bring the one there in")
		for _, s := range sets {
			for name, c := range s.Commands {
				fmt.Fprintf(stderr, "       repocheck [flags] %s ...: %s\n", name, c.Summary)
			}
		}
		fl.PrintDefaults()
	}
	if err := fl.Parse(args); err != nil {
		return 2
	}
	cmd := "check"
	if fl.NArg() > 0 {
		cmd = fl.Arg(0)
	}
	if err := validate(sets); err != nil {
		fmt.Fprintln(stderr, "repocheck:", err)
		return 2
	}
	if !builtin[cmd] {
		for _, s := range sets {
			if c, ok := s.Commands[cmd]; ok {
				repo, err := Open(*dir)
				if err == nil {
					err = c.Run(repo, fl.Args()[1:], stdout)
				}
				if err != nil {
					fmt.Fprintf(stderr, "repocheck %s: %v\n", cmd, err)
					return 2
				}
				return 0
			}
		}
		fl.Usage()
		return 2
	}
	target, noTool := *dir, false
	if cmd == "init" {
		ifl := flag.NewFlagSet("repocheck init", flag.ContinueOnError)
		ifl.SetOutput(stderr)
		ifl.BoolVar(&noTool, "no-tool", false, "do not add repocheck to a Go module's tools")
		if err := ifl.Parse(fl.Args()[1:]); err != nil || ifl.NArg() > 1 {
			fl.Usage()
			return 2
		}
		if ifl.NArg() == 1 {
			target = ifl.Arg(0)
		}
	} else if fl.NArg() > 1 {
		fl.Usage()
		return 2
	}

	switch cmd {
	case "rules":
		for _, s := range sets {
			for _, r := range s.Rules {
				note := ""
				switch {
				case r.Check == nil:
					note = " (judgment)"
				case r.Severity == Warning:
					note = " (warning)"
				}
				fmt.Fprintf(stdout, "%-28s %s%s\n", r.ID, r.Summary, note)
			}
		}
		return 0
	case "doc":
		for i, s := range sets {
			if i > 0 {
				fmt.Fprintln(stdout)
			}
			if _, err := io.WriteString(stdout, strings.TrimSuffix(s.Doc, "\n")+"\n"); err != nil {
				fmt.Fprintln(stderr, "repocheck:", err)
				return 2
			}
		}
		return 0
	}

	opt := Options{}
	if *only != "" {
		opt.Only = strings.Split(*only, ",")
	}
	var rep *Report
	var err error
	if cmd == "init" {
		var changed []string
		rep, changed, err = Init(target, sets, opt, InitOptions{Tool: selfTool(noTool), Log: prefixed{stderr}})
		for _, p := range changed {
			fmt.Fprintln(stderr, "repocheck: wrote", p)
		}
	} else {
		var repo *Repo
		var cfg *Config
		if repo, err = Open(*dir); err == nil {
			cfg, err = LoadConfig(repo)
		}
		switch {
		case err != nil:
		case cmd == "fix":
			var changed []string
			rep, changed, err = Fix(repo, sets, cfg, opt)
			for _, p := range changed {
				fmt.Fprintln(stderr, "repocheck: wrote", p)
			}
		default:
			rep, err = Run(repo, sets, cfg, opt)
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "repocheck:", err)
		return 2
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(jsonReport(rep, *showWaived)); err != nil {
			fmt.Fprintln(stderr, "repocheck:", err)
			return 2
		}
	} else {
		for _, res := range rep.Results {
			if res.Waived != nil && !*showWaived {
				continue
			}
			fmt.Fprintln(stdout, format(res))
		}
		fmt.Fprintf(stderr, "repocheck: %d rules, %d errors, %d warnings, %d waived\n",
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

// prefixed writes init's progress lines as repocheck's.
type prefixed struct{ w io.Writer }

func (p prefixed) Write(b []byte) (int, error) {
	if _, err := io.WriteString(p.w, "repocheck: "+string(b)); err != nil {
		return 0, err
	}
	return len(b), nil
}

// selfTool is this program as a Go tool, "package@version", for init to add to a Go
// module; "" when it has no released version to pin (see Released).
func selfTool(none bool) string {
	bi, ok := debug.ReadBuildInfo()
	if none || !ok || bi.Path == "" {
		return ""
	}
	v := Released(bi.Main.Path)
	if v == "" {
		return ""
	}
	return bi.Path + "@" + v
}
