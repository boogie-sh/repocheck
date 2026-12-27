package repocheck

import (
	"bytes"
	"fmt"
)

// ManagedFile is a rule that a file holds exactly the standard's content. Fix writes
// it. The repository does not edit a managed file: a change belongs in the standard,
// where every repository gets it.
func ManagedFile(id, summary, name string, content []byte, mode uint32) Rule {
	return generated(id, summary, name, func(*Repo) ([]byte, error) { return content, nil }, mode,
		"differs from the standard (repocheck fix rewrites it; change it in the standard, not here)")
}

// GeneratedFile is a rule that a file holds exactly what render returns for the
// repository, such as a workflow made from the repository's own configuration. Fix
// writes it. Like a managed file, the repository does not edit it: a change belongs in
// what render reads, or in the standard.
func GeneratedFile(id, summary, name string, render func(*Repo) ([]byte, error), mode uint32) Rule {
	return generated(id, summary, name, render, mode,
		"differs from what the standard makes of the repository (repocheck fix rewrites it; change what it is made from, or the standard, not this file)")
}

func generated(id, summary, name string, render func(*Repo) ([]byte, error), mode uint32, differs string) Rule {
	return Rule{
		ID:      id,
		Summary: summary,
		Check: func(r *Repo) []Finding {
			want, err := render(r)
			if err != nil {
				return []Finding{{Path: name, Message: err.Error()}}
			}
			b, err := r.Read(name)
			switch {
			case !r.Has(name):
				return []Finding{{Path: name, Message: "missing (repocheck fix writes it)"}}
			case err != nil:
				return []Finding{{Path: name, Message: fmt.Sprintf("cannot read: %v", err)}}
			case !bytes.Equal(b, want):
				return []Finding{{Path: name, Message: differs}}
			}
			return nil
		},
		Fix: func(r *Repo) ([]Edit, error) {
			want, err := render(r)
			if err != nil {
				return nil, err
			}
			return []Edit{{Path: name, Content: want, Mode: mode}}, nil
		},
	}
}

// ManagedBlock is a rule that the lines between two marker lines in a file the
// repository owns are what render returns, such as a generated index. Fix rewrites
// them, and writes initial (which must hold both markers) when the file is missing.
func ManagedBlock(id, summary, name, begin, end string, initial []byte, render func(*Repo) (string, error)) Rule {
	expected := func(r *Repo) ([]byte, []byte, error) {
		cur, err := r.Read(name)
		if !r.Has(name) {
			cur, err = initial, nil
		}
		if err != nil {
			return nil, nil, err
		}
		body, err := render(r)
		if err != nil {
			return nil, nil, err
		}
		want, err := ReplaceBlock(cur, begin, end, body)
		return cur, want, err
	}
	return Rule{
		ID:      id,
		Summary: summary,
		Check: func(r *Repo) []Finding {
			if !r.Has(name) {
				return []Finding{{Path: name, Message: "missing (repocheck fix writes it)"}}
			}
			cur, want, err := expected(r)
			if err != nil {
				return []Finding{{Path: name, Message: err.Error()}}
			}
			if !bytes.Equal(cur, want) {
				return []Finding{{Path: name, Message: "the generated block between " + begin + " and " + end + " is stale (repocheck fix regenerates it)"}}
			}
			return nil
		},
		Fix: func(r *Repo) ([]Edit, error) {
			_, want, err := expected(r)
			if err != nil {
				return nil, err
			}
			return []Edit{{Path: name, Content: want}}, nil
		},
	}
}

// ReplaceBlock returns content with the lines between the begin and end marker lines
// replaced by body.
func ReplaceBlock(content []byte, begin, end, body string) ([]byte, error) {
	b := bytes.Index(content, []byte(begin+"\n"))
	e := bytes.Index(content, []byte(end))
	if b < 0 || e < b {
		return nil, fmt.Errorf("no %s ... %s markers", begin, end)
	}
	var out bytes.Buffer
	out.Write(content[:b+len(begin)+1])
	out.WriteString(body)
	if body != "" && body[len(body)-1] != '\n' {
		out.WriteByte('\n')
	}
	out.Write(content[e:])
	return out.Bytes(), nil
}
