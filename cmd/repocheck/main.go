// Command repocheck checks a repository against the shared boogie-sh standard. A
// repository with rules of its own runs its own program instead, passing its set to
// repocheck.Main beside rules.Set().
package main

import (
	"github.com/boogie-sh/repocheck"
	"github.com/boogie-sh/repocheck/rules"
)

func main() { repocheck.Main(rules.Set()) }
