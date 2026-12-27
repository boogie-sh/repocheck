# The boogie-sh standard

The conventions every boogie-sh repository follows. Each rule is a heading with its ID,
then what a conforming repository has and why. `repocheck` checks the rules a program can
check (`repocheck rules` marks the others as judgment); the judgment rules are for whoever
writes or reviews a change. Departing from a rule takes a waiver in `.repocheck.yaml`,
with a reason, and an end date (`until`) when the departure is temporary.

Each kind of document has one job:

| Where | What |
|---|---|
| `README.md` | What the project is, and how to use it |
| `DESIGN.md` | How it works, as it is now |
| `docs/adr/` | Why: each decision, and the alternatives that lost |
| `REVIEW.md` | What a reviewer must check, and the pitfalls already hit |
| `AGENTS.md` | How to work in the repository, for agents: where to remember things (`agents.memory`) |
| `.boogie/ci.yaml` | CI: the targets, the packages they run with, and the events that run them (`ci.*`) |
| GitHub issues | What comes next: plans, bugs, milestones, in the repository the code is in; tracked in boogie-sh's organization projects |

`repocheck init` starts a repository with a first version of each of these documents
and `.boogie/ci.yaml`, written only where missing, and the managed files.

## Documents

### docs.no-plans

No plan, roadmap, backlog or to-do documents (`PLAN.md`, `ROADMAP.md`, `TODO.md`, ...,
or a `docs/plans/` directory). Planning and tracking are GitHub issues in the repository
the code is in, gathered in boogie-sh's organization projects. A document of plans goes
stale the day the work moves; an issue is closed by the work that does it.

### docs.design

The root has a `DESIGN.md`: how the repository works, for whoever changes it. A
directory whose code needs its own explanation has its own `DESIGN.md`, beside the code.
Design documents are named `DESIGN.md`, so a reader and a reviewer find them the same
way everywhere.

### docs.design-length

A `DESIGN.md` is at most 600 lines, and past 300 it warns. A longer one is several
subjects: move each into a `DESIGN.md` beside the code it describes, and leave the
parent the overview and the links.

### docs.design-current

`DESIGN.md` describes the code as it is now. Not planned work (an issue), not why it
came to be this way or what was tried (an ADR), not how to use it (`README.md`). Update
it in the change that makes it wrong.

## Architecture decision records

ADRs live in `docs/adr/`, one file per decision, in the format of `template.md`.
`repocheck adr new "The decision, as a sentence"` starts one.

### adr.when

- Write an ADR only when a plausible alternative was rejected for a reason a reader
  would not guess, or something was deferred with a condition for revisiting it.
  Otherwise the change and `DESIGN.md` say enough.
- The title is the decision, stated as a sentence.
- Land it as Proposed before the work; changing it to Accepted is the decision, and
  the repository's owner makes it.
- Amend it while nothing has shipped against it. After that, supersede it with a new
  ADR. A changed status, or its note, is the one edit an accepted ADR takes.
- When a later ADR replaces part of an earlier one, the earlier one's status says so in
  a note: `Accepted (§2 superseded by [26-12-26-417](26-12-26-417-slug.md))`.
- Cite an ADR in prose as `ADR <ID>`. Never renumber one.

### adr.template

`docs/adr/template.md` is the standard's template, exactly. `repocheck fix` writes it;
change it here, not in a repository.

### adr.index

`docs/adr/README.md` holds the index of every ADR, between the
`<!-- repocheck:adr-index -->` markers: a table of ID, title and status, by ID. repocheck
generates it (`repocheck fix`, and `repocheck adr new`); the rest of the README is the
repository's.

### adr.format

- The file is `docs/adr/<ID>-<slug>.md`. The ID is `YY-MM-DD-RRR`: the day it was
  written and three random digits, never the next number in a sequence, so two
  branches cannot take the same one. ADRs numbered `NNNN` before this keep their
  numbers. The slug is the title, lower case and hyphenated.
- The first line is `# <ID> — <Title>`, with an em dash.
- Then the header: `- **Status**:` Proposed, Accepted, Rejected, or `Superseded by
  <ID>` (an ID, or a link whose text is one), with an optional note in parentheses;
  `- **Date**: YYYY-MM-DD`; and, for an ADR that replaces others, `- **Supersedes**:`
  their IDs, separated by commas. A value may wrap onto indented lines.
- Then the sections, in order: Context, Decision, Alternatives rejected,
  Consequences, and Deferred when something was.

### adr.unique

No two ADRs have the same ID. When two branches draw the same one, the one merged
second draws a new suffix before it merges.

### adr.supersede

`Superseded by B` on ADR A and `Supersedes: A` on ADR B always appear together, and
both name ADRs that exist. A note about a part superseded is not checked.

### adr.deferred-issue

Each item of a Deferred section cites the GitHub issue that tracks it: `#123`,
`owner/repo#123`, or the issue's URL. A deferral with no issue is forgotten; with one,
it is on the organization's projects with everything else that is next.

## Review notes

### review.root

The root has a `REVIEW.md`.

### review.design

A `REVIEW.md` has a `DESIGN.md` beside it: notes are about code that is explained, and
a reviewer reads them from the root down to every directory a change touches.

### review.notes

- A `REVIEW.md` is notes for any reviewer, person or agent: what to check in the code
  beneath it, and the pitfalls already hit there. It is not the reviewer.
- A reviewer reads every `REVIEW.md` from the root down to each directory the change
  touches. A change that breaks a note is a finding, and the finding cites the note.
- Add a note when a review or a fix turns up something a future reviewer should check
  and would not think to (a constraint the code cannot show, an invariant that is easy
  to break from elsewhere), when the same mistake is made a second time, or when a
  regression is fixed.
- The author writes the note, in the change that fixes what prompted it. A reviewer
  who thinks a note is due says so; it edits nothing.
- A note is one bullet: the rule, stated directively, then why, naming the incident,
  commit or issue behind it.
- Where a test or a check can catch the mistake, add that as well: the note is for
  what only a reader will see. Delete a note once the code makes the mistake
  impossible.
- Put a note in the `REVIEW.md` of the closest directory that holds the code and has a
  `DESIGN.md`. When one grows past a sitting, move its notes down.

## Agents

### agents.memory

The root `AGENTS.md` carries the standard's memory block, between the
`<!-- repocheck:agents-memory -->` markers, which `repocheck fix` writes (and writes a new
`AGENTS.md` around, for a new repository). It tells every agent that what is worth
remembering is stored in git or the repository's GitHub issues, never in the agent's
own memory: harness memory files and chat histories are lost with the machine or the
session, and nobody else can read them. Decisions go in ADRs, how things work in
`DESIGN.md`, review pitfalls in `REVIEW.md`, and what comes next in issues.

## Code

### code.todo-issue

A to-do in code names the GitHub issue that tracks it, `TODO(#123)`, and the same for
`FIXME`. A to-do with no issue is a plan nobody tracks: open the issue, or do the work.
Documents are `docs.no-plans`'s concern, not this rule's.

## CI

CI is boogie ci (README "CI" in boogie-sh/boogie): each target runs in a system of
boogie packages, the same on a laptop (`boogie ci <target>`) as in CI, and the CI
service is only an adapter that hands it the event.

### ci.config

The CI targets, and the events that run them, are in `.boogie/ci.yaml`. A target names
the packages its system has, the variables it gets (secrets among them: from the
environment, else from the secrets the adapter passes as JSON), and a bash script.

### ci.lock

`.boogie/ci.lock` pins the indexes the targets' packages come from, and is committed, so
a commit always gets the same systems. `boogie ci lock` moves it: an upgrade is a commit
like any other.

### ci.workflow

`.github/workflows/boogie-ci.yml` is the standard's adapter, which `repocheck fix` writes
from `.boogie/ci.yaml`: one step, `uses: boogie-sh/ci@v1`, with in its `env` each
secret the targets name (`NAME: ${{ secrets.NAME }}`) and no other. The action checks
the repository out, readies the runner for boogie's sandbox, gets boogie from the boogie
package of the lock's index, restores the cache, and runs `boogie ci event
github:<event>`, which gives each target only the variables its `env` lists. A secret is
named once, in `.boogie/ci.yaml`; what CI runs is changed there, never in the workflow,
and how the runner is readied, in boogie-sh/ci.

## repocheck

### repocheck.latest

A repository runs the latest repocheck: the version its `go.mod` requires, and any
`go run github.com/boogie-sh/repocheck/cmd/repocheck@<version>` in `.boogie/ci.yaml`,
is the newest Go finds for the module (`go list -m github.com/boogie-sh/repocheck@latest`).
A repository on an older one fails, so every repository is held to the standard as it
is now, and the failure says what to run. Nothing upgrades on its own: moving to the
new version (`go get -tool github.com/boogie-sh/repocheck/cmd/repocheck@<latest>`, then
`go tool repocheck fix`) and resolving what the new standard reports is a commit, by
whoever watches the repository's CI. A `go run …@latest` is current by definition. When
Go cannot reach the module, the check fails and says so.
