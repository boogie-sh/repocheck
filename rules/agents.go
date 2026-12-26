package rules

import "github.com/boogie-sh/repocheck"

// The memory block in AGENTS.md is the lines between these markers.
const (
	memoryBegin = "<!-- repocheck:agents-memory -->"
	memoryEnd   = "<!-- /repocheck:agents-memory -->"
)

// memory is what every repository's AGENTS.md says about where to remember things.
const memory = `## Memory

Everything worth remembering is stored in git, or in this repository's GitHub issues,
never in an agent's own memory (a harness's memory files, a chat's history). Those are
lost with the machine or the session, and no one else can read them.

- Why something was decided, and what lost: an ADR in ` + "`docs/adr/`" + ` (` + "`repocheck adr new`" + `).
- How the code works now: ` + "`DESIGN.md`" + `, beside the code.
- What a reviewer must check, and the pitfalls already hit: ` + "`REVIEW.md`" + `.
- What comes next, and bugs: a GitHub issue.

When something worth keeping fits none of these, say so rather than keep it elsewhere.
`

// agentsReadme is a new repository's AGENTS.md; the repository owns all of it but the
// memory block.
const agentsReadme = "# Working in this repository\n\n" + memoryBegin + "\n" + memoryEnd + "\n"

var agentsMemory = repocheck.ManagedBlock("agents.memory",
	"AGENTS.md says that memory is kept in git (ADRs, DESIGN.md, REVIEW.md) and GitHub issues, never an agent's own memory.",
	"AGENTS.md", memoryBegin, memoryEnd, []byte(agentsReadme),
	func(*repocheck.Repo) (string, error) { return memory, nil })
