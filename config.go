package repocheck

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// ConfigFile is the repository's own repocheck configuration, at its root.
const ConfigFile = ".repocheck.yaml"

// Config is what a repository says about the rules: only where it departs from them.
type Config struct {
	Waivers []Waiver `yaml:"waivers"`
}

// A Waiver excuses a rule's findings, on some paths or all, for a stated reason and,
// for a temporary departure, until a date.
type Waiver struct {
	Rule string `yaml:"rule"`
	// Paths are path.Match patterns or directory prefixes ending in "/"; none means
	// every finding of the rule.
	Paths []string `yaml:"paths,omitempty"`
	// Reason is required: why conforming is wrong here, or what is in the way.
	Reason string `yaml:"reason"`
	// Until, "YYYY-MM-DD", ends the waiver: after that day its findings count again,
	// and the waiver itself is reported as expired.
	Until string `yaml:"until,omitempty"`

	until time.Time
	line  int
}

// LoadConfig reads ConfigFile from the repository; a missing file is an empty Config.
func LoadConfig(r *Repo) (*Config, error) {
	b, err := r.Read(ConfigFile)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	return ParseConfig(b)
}

// ParseConfig parses a configuration and checks each waiver's form.
func ParseConfig(b []byte) (*Config, error) {
	var doc yaml.Node
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	var c Config
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	// An empty file decodes as an empty Config.
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	lines := waiverLines(&doc)
	for i := range c.Waivers {
		w := &c.Waivers[i]
		if i < len(lines) {
			w.line = lines[i]
		}
		where := fmt.Sprintf("%s:%d", ConfigFile, w.line)
		if !ValidID(w.Rule) {
			return nil, fmt.Errorf("%s: waiver rule %q is not a rule ID", where, w.Rule)
		}
		if strings.TrimSpace(w.Reason) == "" {
			return nil, fmt.Errorf("%s: waiver of %s has no reason", where, w.Rule)
		}
		for _, p := range w.Paths {
			if _, err := path.Match(p, ""); err != nil {
				return nil, fmt.Errorf("%s: waiver of %s: bad path %q", where, w.Rule, p)
			}
		}
		if w.Until != "" {
			t, err := time.Parse(time.DateOnly, w.Until)
			if err != nil {
				return nil, fmt.Errorf("%s: waiver of %s: until %q is not YYYY-MM-DD", where, w.Rule, w.Until)
			}
			w.until = t
		}
	}
	return &c, nil
}

// waiverLines finds the line of each waiver in the parsed document.
func waiverLines(doc *yaml.Node) []int {
	if len(doc.Content) == 0 {
		return nil
	}
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == "waivers" {
			var out []int
			for _, n := range m.Content[i+1].Content {
				out = append(out, n.Line)
			}
			return out
		}
	}
	return nil
}

// expired says whether the waiver has ended by today.
func (w *Waiver) expired(today time.Time) bool {
	return !w.until.IsZero() && today.After(w.until)
}

// covers says whether the waiver excuses a finding of its rule at p.
func (w *Waiver) covers(p string) bool {
	if len(w.Paths) == 0 {
		return true
	}
	for _, pat := range w.Paths {
		if strings.HasSuffix(pat, "/") && strings.HasPrefix(p, pat) {
			return true
		}
		if ok, _ := path.Match(pat, p); ok {
			return true
		}
	}
	return false
}

// writeFile applies one edit under root.
func writeFile(root string, e Edit) error {
	name := root + "/" + e.Path
	if e.Delete {
		if err := os.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	mode := fs.FileMode(e.Mode)
	if mode == 0 {
		mode = 0o644
	}
	if err := os.MkdirAll(path.Dir(name), 0o755); err != nil {
		return err
	}
	return os.WriteFile(name, e.Content, mode)
}
