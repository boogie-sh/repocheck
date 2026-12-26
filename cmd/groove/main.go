// Command groove checks a repository against the shared boogie-sh standard. A
// repository with rules of its own runs its own program instead, passing its set to
// groove.Main beside rules.Set().
package main

import (
	"github.com/boogie-sh/groove"
	"github.com/boogie-sh/groove/rules"
)

func main() { groove.Main(rules.Set()) }
