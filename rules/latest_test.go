package rules

import (
	"errors"
	"testing"

	"github.com/boogie-sh/repocheck/repochecktest"
)

func TestLatest(t *testing.T) {
	old := latestVersion
	t.Cleanup(func() { latestVersion = old })
	latestVersion = func() (string, error) { return "v1.2.0", nil }

	tool := "module example.com/x\n\ngo 1.26\n\ntool github.com/boogie-sh/repocheck/cmd/repocheck\n\nrequire github.com/boogie-sh/repocheck v1.1.0\n"
	check(t, repocheckLatest, map[string]string{"go.mod": tool},
		"go.mod:7: repocheck v1.1.0 is not the latest, v1.2.0: run go get -tool github.com/boogie-sh/repocheck/cmd/repocheck@v1.2.0, then go tool repocheck fix, resolve what it still reports, and commit")
	check(t, repocheckLatest, map[string]string{"go.mod": "module example.com/x\n\nrequire (\n\tgithub.com/boogie-sh/repocheck v1.1.0\n)\n"},
		"go.mod:4: repocheck v1.1.0 is not the latest, v1.2.0: run go get github.com/boogie-sh/repocheck@v1.2.0, then the repository's repocheck program with fix, resolve what it still reports, and commit")
	check(t, repocheckLatest, map[string]string{".boogie/ci.yaml": "targets:\n  check:\n    run: |\n      go run github.com/boogie-sh/repocheck/cmd/repocheck@v1.0.0\n"},
		".boogie/ci.yaml:4: repocheck v1.0.0 is not the latest, v1.2.0: change it to @v1.2.0 here, run go run github.com/boogie-sh/repocheck/cmd/repocheck@v1.2.0 fix, resolve what it still reports, and commit")

	// Current, newer than the latest release (a commit past it), or not pinned.
	check(t, repocheckLatest, map[string]string{"go.mod": "module example.com/x\n\nrequire github.com/boogie-sh/repocheck v1.2.0\n"})
	check(t, repocheckLatest, map[string]string{"go.mod": "module example.com/x\n\nrequire github.com/boogie-sh/repocheck v1.2.1-0.20261227000000-abcdefabcdef\n"})
	check(t, repocheckLatest, map[string]string{".boogie/ci.yaml": "      go run github.com/boogie-sh/repocheck/cmd/repocheck@latest\n"})
	for _, files := range []map[string]string{
		{"go.mod": "module github.com/boogie-sh/repocheck\n"},
		{"go.mod": "module example.com/x\n\nrequire github.com/boogie-sh/repocheck v1.1.0\n\nreplace github.com/boogie-sh/repocheck => ../repocheck\n"},
		{"README.md": ""},
	} {
		if repocheckLatest.Applies(repochecktest.Repo(files)) {
			t.Errorf("applies to %q", files)
		}
	}

	latestVersion = func() (string, error) { return "", errors.New("offline") }
	check(t, repocheckLatest, map[string]string{"go.mod": tool},
		"go.mod:7: cannot tell whether repocheck v1.1.0 is the latest: offline (Go must reach github.com/boogie-sh/repocheck: check the network, GOPROXY, and for a private module GOPRIVATE and git's credentials)")
}
