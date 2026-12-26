package adr

// templateHead is the template's title and header, which New writes itself.
const templateHead = "# YY-MM-DD-RRR — The decision, stated as a sentence\n\n- **Status**: Proposed\n- **Date**: YYYY-MM-DD\n"

// Template is docs/adr/template.md, managed: every repository has exactly this.
const Template = templateHead + `
<!-- Optional header lines:
- **Supersedes**: YY-MM-DD-RRR
- **Superseded by**: set by changing Status to "Superseded by YY-MM-DD-RRR"
- Superseded in part: add a note to Status, "Accepted (§2 superseded by YY-MM-DD-RRR)"
-->

## Context

What forces the decision: the problem, the constraints, and what is true today.

## Decision

What we will do. Directive and specific.

## Alternatives rejected

Each plausible alternative, and the reason it lost that a reader would not guess.

## Consequences

What becomes easier, harder, or required as a result.

<!-- Only when something was deferred:
## Deferred

What was deferred, the condition for revisiting it, and the issue that tracks it.
-->
`

// Readme is a new docs/adr/README.md; the repository owns all of it but the index.
const Readme = `# Architecture decision records

Decisions, their context, and the alternatives rejected. Follow ` + "`template.md`" + `; start
one with ` + "`repocheck adr new \"The decision, as a sentence\"`" + `.

- Write one only when a plausible alternative was rejected for a reason a reader would
  not guess, or something was deferred with a condition for revisiting it (and an
  issue tracking it). Otherwise update DESIGN.md.
- Land it as Proposed before the work; changing it to Accepted is the decision.
- Amend it while nothing has shipped against it; supersede it after.
- ADRs are history. DESIGN.md is how things are now; issues are what comes next.

## Index

` + IndexBegin + "\n" + IndexEnd + "\n"
