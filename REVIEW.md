# Review notes

- A rule's source must not spell a to-do marker whole outside test data: write
  `"TO" + "DO"`. `code.todo-issue` reads repocheck's own files, and `TestConforms` failed
  on `rules/rules.go`'s list of plan file names when it held `TODO.md`.
- Compare file names to the standard's lists case-insensitively (`strings.EqualFold`).
  `docs.no-plans` first upper-cased only one side and missed every `PLAN.md`.
- A check reads and never writes; a fix returns edits. A rule that writes from its
  check, or a fix that writes files itself, breaks `repocheck fix`'s re-check and the
  repository boundary it enforces.
- A rule ID is never reused or renamed: waivers and the documents cite it. Retire it
  and add a new one.
- A change to a rule changes its `### <ID>` section in `rules/STANDARD.md` in the same
  commit (`TestDoc`).
