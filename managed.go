package groove

import (
	"bytes"
	"fmt"
)

// ManagedFile is a rule that a file holds exactly the standard's content. Fix writes
// it. The repository does not edit a managed file: a change belongs in the standard,
// where every repository gets it.
func ManagedFile(id, summary, name string, content []byte, mode uint32) Rule {
	return Rule{
		ID:      id,
		Summary: summary,
		Check: func(r *Repo) []Finding {
			b, err := r.Read(name)
			switch {
			case !r.Has(name):
				return []Finding{{Path: name, Message: "missing (groove fix writes it)"}}
			case err != nil:
				return []Finding{{Path: name, Message: fmt.Sprintf("cannot read: %v", err)}}
			case !bytes.Equal(b, content):
				return []Finding{{Path: name, Message: "differs from the standard (groove fix rewrites it; change it in the standard, not here)"}}
			}
			return nil
		},
		Fix: func(*Repo) ([]Edit, error) {
			return []Edit{{Path: name, Content: content, Mode: mode}}, nil
		},
	}
}
