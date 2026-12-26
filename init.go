package repocheck

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// InitOptions are what Init does beyond the sets' files.
type InitOptions struct {
	// Tool, "package@version", is added to a Go module's tools (go get -tool), so
	// that go tool runs the same repocheck; "" adds nothing.
	Tool string
	// Log receives a line for each step Init takes beyond writing files.
	Log io.Writer
}

// Init makes dir a repository that follows the sets, creating the directory and the
// git repository when there is none. It adds the tool to a Go module, writes the files
// each set starts a repository with (Set.Init) that are missing, then fixes and checks
// like Fix. What is left is for a person: the report says what.
//
// dir must be a repository's root, or not in a work tree at all: Init never installs
// into a repository that only contains dir.
func Init(dir string, sets []Set, cfgOpt Options, opt InitOptions) (*Report, []string, error) {
	log := opt.Log
	if log == nil {
		log = io.Discard
	}
	root, err := initRepo(dir, log)
	if err != nil {
		return nil, nil, err
	}
	// The tool first, so a set's files can say whether go tool runs repocheck.
	var changed []string
	if opt.Tool != "" {
		added, err := addTool(root, opt.Tool, log)
		if err != nil {
			return nil, nil, err
		}
		changed = append(changed, added...)
	}
	r, err := Open(root)
	if err != nil {
		return nil, nil, err
	}
	for _, s := range sets {
		if s.Init == nil {
			continue
		}
		edits, err := s.Init(r)
		if err != nil {
			return nil, nil, fmt.Errorf("init %s: %w", s.Name, err)
		}
		for _, e := range edits {
			// Ignored files count as there too: init never writes over anything.
			if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(e.Path))); !errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err := writeEdit(root, &e); err != nil {
				return nil, nil, fmt.Errorf("init %s: %w", s.Name, err)
			}
			changed = append(changed, e.Path)
		}
	}
	if r, err = Open(root); err != nil {
		return nil, nil, err
	}
	cfg, err := LoadConfig(r)
	if err != nil {
		return nil, nil, err
	}
	rep, fixed, err := Fix(r, sets, cfg, cfgOpt)
	changed = append(changed, fixed...)
	slices.Sort(changed)
	return rep, slices.Compact(changed), err
}

// initRepo makes dir, and a git repository in it, as needed, and returns its root.
func initRepo(dir string, log io.Writer) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return "", err
	}
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		return "", err
	}
	out, err := exec.Command("git", "-C", abs, "rev-parse", "--show-toplevel").Output()
	if err == nil {
		top, err := filepath.EvalSymlinks(strings.TrimSpace(string(out)))
		if err != nil {
			return "", err
		}
		if top != abs {
			return "", fmt.Errorf("%s is inside the repository at %s: init it at its root, or in a directory of its own", abs, top)
		}
		return abs, nil
	}
	if out, err := exec.Command("git", "init", "-q", "-b", "main", abs).CombinedOutput(); err != nil {
		return "", fmt.Errorf("git init: %v: %s", err, strings.TrimSpace(string(out)))
	}
	fmt.Fprintf(log, "initialized a git repository in %s\n", abs)
	return abs, nil
}

// addTool adds tool ("package@version") to the Go module at root, unless the module
// has no go.mod or already lists the package. It returns the files it changed.
func addTool(root, tool string, log io.Writer) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	pkg, _, _ := strings.Cut(tool, "@")
	if regexp.MustCompile(`(?m)^\s*(tool\s+)?` + regexp.QuoteMeta(pkg) + `\s*$`).Match(b) {
		return nil, nil
	}
	cmd := exec.Command("go", "get", "-tool", tool)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("go get -tool %s: %v: %s", tool, err, strings.TrimSpace(string(out)))
	}
	fmt.Fprintf(log, "added %s to go.mod's tools\n", tool)
	return []string{"go.mod", "go.sum"}, nil
}
