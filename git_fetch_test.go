package resource_test

import (
	"io"
	"os/exec"
	"strings"
	"testing"

	resource "github.com/telia-oss/github-pr-resource"
)

// A remote without the pull request's head ref says so, not only git's exit status.
func TestFetchSaysThePullRequestsHeadRefIsMissing(t *testing.T) {
	remote := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", "--bare", remote).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}

	dir := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", dir).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}

	g, err := resource.NewGitClient(&resource.Source{}, dir, io.Discard)
	if err != nil {
		t.Fatal(err)
	}

	err = g.Fetch("file://"+remote, 7, 0, false)
	if err == nil || !strings.Contains(err.Error(), "the remote has no pull/7/head") {
		t.Fatalf("fetch of a missing head ref: %v", err)
	}
}
