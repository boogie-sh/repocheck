package repocheck

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"
)

// A Repo is what a rule sees: the files git lists (tracked, and untracked but not
// ignored) and their contents. Ignored build output never trips a rule.
type Repo struct {
	// Root is the repository's directory on disk; "" for one made by NewRepo.
	Root  string
	fsys  fs.FS
	files []string // sorted, slash-separated
	set   map[string]bool
}

// Open reads the repository whose work tree contains dir.
func Open(dir string) (*Repo, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("%s is not in a git work tree: %w", dir, err)
	}
	root := strings.TrimSpace(string(out))
	out, err = exec.Command("git", "-C", root, "ls-files", "-z", "--cached", "--others", "--exclude-standard").Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}
	var files []string
	for name := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		// A tracked file deleted from the work tree is not there to check.
		if _, err := os.Lstat(root + "/" + name); name != "" && err == nil {
			files = append(files, name)
		}
	}
	r := NewRepo(os.DirFS(root), files)
	r.Root = root
	return r, nil
}

// NewRepo makes a Repo of the given files in fsys, as a test builds one from an
// fstest.MapFS.
func NewRepo(fsys fs.FS, files []string) *Repo {
	files = slices.Clone(files)
	slices.Sort(files)
	files = slices.Compact(files)
	set := make(map[string]bool, len(files))
	for _, f := range files {
		set[f] = true
	}
	return &Repo{fsys: fsys, files: files, set: set}
}

// Files lists every file, sorted.
func (r *Repo) Files() []string { return r.files }

// Has says whether the file exists.
func (r *Repo) Has(name string) bool { return r.set[name] }

// HasDir says whether any file is under dir.
func (r *Repo) HasDir(dir string) bool { return len(r.Under(dir)) > 0 }

// Under lists the files under dir ("" for all).
func (r *Repo) Under(dir string) []string {
	if dir == "" || dir == "." {
		return r.files
	}
	prefix := strings.TrimSuffix(dir, "/") + "/"
	i, _ := slices.BinarySearch(r.files, prefix)
	j := i
	for j < len(r.files) && strings.HasPrefix(r.files[j], prefix) {
		j++
	}
	return r.files[i:j]
}

// Match lists the files matching a path.Match pattern, e.g. "recipes/*/*/recipe.yaml".
func (r *Repo) Match(pattern string) []string {
	var out []string
	for _, f := range r.files {
		if ok, _ := path.Match(pattern, f); ok {
			out = append(out, f)
		}
	}
	return out
}

// TopDirs lists the top-level directories that hold files, sorted.
func (r *Repo) TopDirs() []string {
	var out []string
	for _, f := range r.files {
		if dir, _, ok := strings.Cut(f, "/"); ok && (len(out) == 0 || out[len(out)-1] != dir) {
			out = append(out, dir)
		}
	}
	return out
}

// Read returns a file's contents.
func (r *Repo) Read(name string) ([]byte, error) {
	if !r.set[name] {
		return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	return fs.ReadFile(r.fsys, name)
}

// Lines returns a file's lines, without their newlines; nil if it cannot be read.
func (r *Repo) Lines(name string) []string {
	b, err := r.Read(name)
	if err != nil {
		return nil
	}
	b = bytes.TrimSuffix(b, []byte("\n"))
	if len(b) == 0 {
		return nil
	}
	return strings.Split(string(b), "\n")
}

// Stat describes a file without following a symbolic link.
func (r *Repo) Stat(name string) (fs.FileInfo, error) {
	if !r.set[name] {
		return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
	}
	if l, ok := r.fsys.(fs.ReadLinkFS); ok {
		return l.Lstat(name)
	}
	return fs.Stat(r.fsys, name)
}

// Readlink returns a symbolic link's target.
func (r *Repo) Readlink(name string) (string, error) {
	l, ok := r.fsys.(fs.ReadLinkFS)
	if !ok || !r.set[name] {
		return "", fmt.Errorf("%s: %w", name, errors.ErrUnsupported)
	}
	return l.ReadLink(name)
}
