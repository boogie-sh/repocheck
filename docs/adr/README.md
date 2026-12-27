# Architecture decision records

Decisions, their context, and the alternatives rejected. Follow `template.md`; start
one with `repocheck adr new "The decision, as a sentence"`.

- Write one only when a plausible alternative was rejected for a reason a reader would
  not guess, or something was deferred with a condition for revisiting it (and an
  issue tracking it). Otherwise update DESIGN.md.
- Land it as Proposed before the work; changing it to Accepted is the decision.
- Amend it while nothing has shipped against it; supersede it after.
- ADRs are history. DESIGN.md is how things are now; issues are what comes next.

## Index

<!-- repocheck:adr-index -->
| ADR | Title | Status |
|---|---|---|
| [26-12-26-042](26-12-26-042-boogie-sh-has-a-standard-and-a-checker-of-its-own-after-repostd.md) | boogie-sh has a standard and a checker of its own, after repostd | Accepted |
| [26-12-26-079](26-12-26-079-a-sets-document-states-every-rule-under-a-heading-with-its-id.md) | A set's document states every rule under a heading with its ID | Proposed |
| [26-12-26-099](26-12-26-099-review-notes-are-part-of-the-standard.md) | Review notes are part of the standard | Accepted |
| [26-12-26-239](26-12-26-239-planning-and-tracking-are-github-issues-and-deferrals-and-to-dos-cite-them.md) | Planning and tracking are GitHub issues, and deferrals and to-dos cite them | Accepted |
| [26-12-26-323](26-12-26-323-agents-keep-memory-in-git-and-issues-never-in-their-own-memory.md) | Agents keep memory in git and issues, never in their own memory | Accepted |
| [26-12-26-382](26-12-26-382-a-rules-check-never-writes-and-its-fix-returns-edits.md) | A rule's check never writes, and its fix returns edits | Proposed |
| [26-12-26-560](26-12-26-560-a-repository-adds-its-own-rules-by-passing-sets-to-repocheck-main.md) | A repository adds its own rules by passing sets to repocheck.Main | Proposed |
| [26-12-26-591](26-12-26-591-a-waiver-needs-a-reason-and-may-end-on-a-date.md) | A waiver needs a reason and may end on a date | Proposed |
| [26-12-26-714](26-12-26-714-repocheck-init-starts-a-repository-or-brings-one-in-and-never-writes-over-a-file.md) | repocheck init starts a repository or brings one in, and never writes over a file | Proposed |
| [26-12-26-992](26-12-26-992-decisions-are-adrs-and-the-design-is-design-md-in-repostds-format.md) | Decisions are ADRs and the design is DESIGN.md, in repostd's format | Accepted |
| [26-12-26-993](26-12-26-993-a-repository-moves-to-a-new-standard-when-it-bumps-the-module.md) | A repository moves to a new standard when it bumps the module | Superseded by 26-12-27-342 |
| [26-12-27-115](26-12-27-115-the-ci-workflow-uses-the-boogie-sh-ci-action-and-names-each-secret.md) | The CI workflow uses the boogie-sh/ci action and names each secret | Proposed |
| [26-12-27-342](26-12-27-342-a-repository-fails-its-check-when-its-repocheck-is-not-the-latest.md) | A repository fails its check when its repocheck is not the latest | Proposed |
<!-- /repocheck:adr-index -->
