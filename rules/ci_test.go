package rules

import (
	"strings"
	"testing"

	"github.com/boogie-sh/repocheck/repochecktest"
)

func TestCIWorkflow(t *testing.T) {
	cfg := "targets:\n  check:\n    run: go test ./...\n  release:\n    env: [NPM_TOKEN, GITHUB_TOKEN]\n    run: ./release.sh\n  docs:\n    env: [GITHUB_TOKEN]\n    run: ./docs.sh\n"
	got, err := ciWorkflowFile(repochecktest.Repo(map[string]string{ciConfig: cfg}))
	if err != nil {
		t.Fatal(err)
	}
	want := ciAdapter + "        env:\n" +
		"          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}\n" +
		"          NPM_TOKEN: ${{ secrets.NPM_TOKEN }}\n"
	if string(got) != want {
		t.Errorf("each secret a target names, once and sorted:\n got %s\nwant %s", got, want)
	}

	// No secrets named, or no config: the step passes none.
	for _, files := range []map[string]string{{ciConfig: "targets:\n  check:\n    run: true\n"}, {"README.md": ""}} {
		got, err := ciWorkflowFile(repochecktest.Repo(files))
		if err != nil || string(got) != ciAdapter {
			t.Errorf("%q: got %q, %v; want the adapter alone", files, got, err)
		}
	}

	check(t, ciWorkflowRule, map[string]string{ciConfig: "targets:\n  release:\n    env: [NPM_TOKEN]\n", ciWorkflow: ciAdapter},
		".github/workflows/boogie-ci.yml: differs from what the standard makes of the repository (repocheck fix rewrites it; change what it is made from, or the standard, not this file)")
	check(t, ciWorkflowRule, map[string]string{ciConfig: "targets:\n  release:\n    env: [\"a b\"]\n", ciWorkflow: ciAdapter},
		`.github/workflows/boogie-ci.yml: .boogie/ci.yaml: target release: env "a b" is not a variable name`)
	if !strings.Contains(ciAdapter, "uses: boogie-sh/ci@v1\n") || strings.Contains(ciAdapter, "toJSON") {
		t.Error("the adapter uses boogie-sh/ci and passes no secret wholesale")
	}
}
