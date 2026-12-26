package rules

import "github.com/boogie-sh/repocheck"

// CI is boogie ci's (README "CI" in github.com/boogie-sh/boogie): targets in
// .boogie/ci.yaml, their systems pinned by .boogie/ci.lock, and GitHub Actions only an
// adapter, the same workflow in every repository.
const (
	ciConfig   = ".boogie/ci.yaml"
	ciLock     = ".boogie/ci.lock"
	ciWorkflow = ".github/workflows/boogie-ci.yml"
)

// ciAdapter is the workflow. It gets boogie, with boogie ci, from the boogie package of
// the lock's index, every download checked against its hash, so a commit's CI runs the
// boogie its lock names.
const ciAdapter = `# Managed by repocheck (ci.workflow): change it in the standard, not here.
# boogie ci on GitHub Actions: the host is only an adapter. It readies the runner for
# boogie's sandbox, gets boogie from the lock's index, then hands the event to boogie
# ci, which runs the targets .boogie/ci.yaml maps it to.
name: boogie ci
on: [push, pull_request, workflow_dispatch]
permissions:
  contents: read
jobs:
  ci:
    runs-on: ubuntu-24.04
    steps:
      - uses: actions/checkout@v4
      - name: Ready the runner for boogie's sandbox
        run: |
          # Ubuntu keeps unprivileged user namespaces behind AppArmor; boogie's sandbox
          # needs them, and newuidmap with a subordinate id range for this user.
          sudo sysctl -qw kernel.apparmor_restrict_unprivileged_userns=0
          command -v newuidmap >/dev/null || sudo apt-get install -qy uidmap
          grep -q "^$USER:" /etc/subuid || sudo usermod --add-subuids 1000000-1065535 "$USER"
          grep -q "^$USER:" /etc/subgid || sudo usermod --add-subgids 1000000-1065535 "$USER"
      - name: Get boogie from the lock's index
        run: |
          get() { # get <hash> <file>: the store's object, checked
            curl -fsSL --retry 3 "$repo/obj/${1:0:2}/$1-0644" -o "$2"
            echo "$1  $2" | sha256sum -c --quiet
          }
          repo=$(jq -er .repo .boogie/ci.lock)
          index=$(jq -er --arg a "$(uname -m)" '.arch[$a].index' .boogie/ci.lock)
          get "$index" "$RUNNER_TEMP/index.json"
          get "$(jq -er .packages.boogie.sha256 "$RUNNER_TEMP/index.json")" "$RUNNER_TEMP/boogie.pkg.tar.zst"
          mkdir -p "$RUNNER_TEMP/boogie"
          tar --zstd -xf "$RUNNER_TEMP/boogie.pkg.tar.zst" -C "$RUNNER_TEMP/boogie" \
            usr/bin/boogie usr/libexec/boogie/boogie-ci
          echo "$RUNNER_TEMP/boogie/usr/bin" >> "$GITHUB_PATH"
      - uses: actions/cache@v4
        with:
          path: ~/.cache/boogie
          key: boogie-ci-${{ hashFiles('.boogie/ci.lock') }}-${{ github.run_id }}
          restore-keys: |
            boogie-ci-${{ hashFiles('.boogie/ci.lock') }}-
            boogie-ci-
      - name: boogie ci
        run: boogie ci event "github:${{ github.event_name }}"
        env:
          BOOGIE_CI_SECRETS: ${{ toJSON(secrets) }}
`

var ciWorkflowRule = repocheck.ManagedFile("ci.workflow",
	"The GitHub Actions workflow is the standard's adapter, which hands every event to boogie ci.",
	ciWorkflow, []byte(ciAdapter), 0o644)

var ciConfigRule = repocheck.Rule{
	ID:      "ci.config",
	Summary: "CI targets, and the events that run them, are in .boogie/ci.yaml.",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		if !r.Has(ciConfig) {
			return []repocheck.Finding{{Path: ciConfig, Message: "missing: CI's targets go here (README \"CI\" in boogie-sh/boogie)"}}
		}
		return nil
	},
}

var ciLockRule = repocheck.Rule{
	ID:      "ci.lock",
	Summary: "CI's systems are pinned by .boogie/ci.lock, committed (boogie ci lock).",
	Check: func(r *repocheck.Repo) []repocheck.Finding {
		if r.Has(ciConfig) && !r.Has(ciLock) {
			return []repocheck.Finding{{Path: ciLock, Message: "missing: boogie ci lock -repo <url> writes it"}}
		}
		return nil
	},
}
