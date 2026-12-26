# Working on groove

- Read README.md (what groove is), DESIGN.md (how it works) and the ADRs in
  docs/adr/ before changing it.
- `go vet ./... && go test ./...` must pass. `TestConforms` holds this repository to
  its own standard, so a change to a rule may need a change here too.
- groove's own source must not spell a to-do marker whole outside a test's data:
  `code.todo-issue` reads it too (see REVIEW.md).

<!-- groove:agents-memory -->
## Memory

Everything worth remembering is stored in git, or in this repository's GitHub issues,
never in an agent's own memory (a harness's memory files, a chat's history). Those are
lost with the machine or the session, and no one else can read them.

- Why something was decided, and what lost: an ADR in `docs/adr/` (`groove adr new`).
- How the code works now: `DESIGN.md`, beside the code.
- What a reviewer must check, and the pitfalls already hit: `REVIEW.md`.
- What comes next, and bugs: a GitHub issue.

When something worth keeping fits none of these, say so rather than keep it elsewhere.
<!-- /groove:agents-memory -->
