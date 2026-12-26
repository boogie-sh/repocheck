// Package rules is the shared standard: the rules every boogie-sh repository follows,
// and STANDARD.md, which states them. It has none yet; see the README.
package rules

import (
	_ "embed"

	"github.com/boogie-sh/groove"
)

//go:embed STANDARD.md
var doc string

// Set is the shared rule set.
func Set() groove.Set {
	return groove.Set{Name: "boogie-sh", Doc: doc, Rules: nil}
}
