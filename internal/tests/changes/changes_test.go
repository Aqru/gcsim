// Package changes checks that README.md lists every change this version has on top of the original gcsim.
package changes

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// forkPoint is the commit of the original gcsim that lab started from.
const forkPoint = "f9fe5f2da083fcf4f6af957a79c309483349f3ca"

var (
	// "Title (#12)" of a squash and "Merge pull request #12 from ..." of a merge
	mergedPR = regexp.MustCompile(`(?m)^(?:Merge pull request #(\d+) |.*\(#(\d+)\)$)`)
	listedPR = regexp.MustCompile(`https://github\.com/Aqru/gcsim/pull/(\d+)`)
	skipped  = regexp.MustCompile(`<!-- Merged, but nothing to list: ([\d, ]+) -->`)
)

// The check reads git history, so a pull request is missed until it is merged: whoever runs the
// tests next sees it. Add the line to the README in the pull request itself.
func TestReadmeListsEveryMergedPullRequest(t *testing.T) {
	if err := exec.Command("git", "merge-base", "--is-ancestor", forkPoint, "HEAD").Run(); err != nil {
		t.Skip("no full git history here")
	}
	// first parent only: commits of the original have numbers of its own pull requests
	log, err := exec.Command("git", "log", "--first-parent", "--format=%s", forkPoint+"..HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../../README.md")
	if err != nil {
		t.Fatal(err)
	}

	known := map[string]bool{}
	for _, m := range listedPR.FindAllStringSubmatch(string(readme), -1) {
		known[m[1]] = true
	}
	if m := skipped.FindStringSubmatch(string(readme)); m != nil {
		for _, n := range strings.Split(m[1], ",") {
			known[strings.TrimSpace(n)] = true
		}
	}

	merged := mergedPR.FindAllStringSubmatch(string(log), -1)
	if len(merged) == 0 {
		t.Fatal("found no pull requests in the history of lab")
	}
	for _, m := range merged {
		if n := m[1] + m[2]; !known[n] {
			t.Errorf("README.md does not list pull request %v: add a line to \"What this version adds\","+
				" or its number to the comment at the end of that section", n)
		}
	}
}
