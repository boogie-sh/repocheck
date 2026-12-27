package rules

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/boogie-sh/repocheck"
)

// CI is boogie ci's (README "CI" in github.com/boogie-sh/boogie): targets in
// .boogie/ci.yaml, their systems pinned by .boogie/ci.lock, and GitHub Actions only an
// adapter, the same workflow in every repository.
const (
	ciConfig   = ".boogie/ci.yaml"
	ciLock     = ".boogie/ci.lock"
	ciWorkflow = ".github/workflows/boogie-ci.yml"
)

// ciAdapter is the workflow, before the secrets: it uses the boogie-sh/ci action,
// which checks the repository out, readies the runner, gets boogie from the boogie
// package of the lock's index and runs boogie ci.
const ciAdapter = `# Managed by repocheck (ci.workflow), from .boogie/ci.yaml: change it there, or in the
# standard, not here. boogie ci on GitHub Actions: the host is only an adapter, the
# boogie-sh/ci action, which hands every event to boogie ci and the targets
# .boogie/ci.yaml maps it to. The step passes each secret a target's env names, and no
# other.
name: boogie ci
on: [push, pull_request, workflow_dispatch]
permissions:
  contents: read
jobs:
  ci:
    runs-on: ubuntu-24.04
    steps:
      - uses: boogie-sh/ci@v1
`

// envName is a variable a target can name: boogie ci's own rule.
var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ciSecrets are the names every target in .boogie/ci.yaml lists in its env, sorted and
// each once: the secrets the workflow passes. None when there is no config.
func ciSecrets(r *repocheck.Repo) ([]string, error) {
	b, err := r.Read(ciConfig)
	if !r.Has(ciConfig) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg struct {
		Targets map[string]struct {
			Env []string `yaml:"env"`
		} `yaml:"targets"`
	}
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("%s: %v (the workflow's secrets come from its targets' env)", ciConfig, err)
	}
	var names []string
	for t, target := range cfg.Targets {
		for _, e := range target.Env {
			if !envName.MatchString(e) {
				return nil, fmt.Errorf("%s: target %s: env %q is not a variable name", ciConfig, t, e)
			}
			names = append(names, e)
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

// ciWorkflowFile is the workflow for the repository: the adapter, and in the step's
// env each secret its targets name.
func ciWorkflowFile(r *repocheck.Repo) ([]byte, error) {
	names, err := ciSecrets(r)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(ciAdapter)
	if len(names) > 0 {
		b.WriteString("        env:\n")
		for _, n := range names {
			b.WriteString("          " + n + ": ${{ secrets." + n + " }}\n")
		}
	}
	return []byte(b.String()), nil
}

var ciWorkflowRule = repocheck.GeneratedFile("ci.workflow",
	"The GitHub Actions workflow is the standard's adapter, which hands every event to boogie ci with the secrets the targets name.",
	ciWorkflow, ciWorkflowFile, 0o644)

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
