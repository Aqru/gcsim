package main

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// A few of the random teams, so that go test already sees a broken port. The real check is thousands of new teams.
// A port that is off because gcsim has changed is no failure here: its teams run on gcsim. The command reports it.
func TestSameFights(t *testing.T) {
	cfgs, err := read("testdata/teams.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	played := 0
	for i, cfg := range cfgs {
		v := play(cfg, int64(i), false)
		switch {
		case v.err != nil:
			t.Errorf("team %d (%s): %v", i, names(cfg), v.err)
		case v.refused == "":
			played++
			if !v.same {
				t.Errorf("team %d (%s) differs", i, names(cfg))
			}
		}
	}
	t.Logf("%d of %d teams on the flat engine", played, len(cfgs))
}

// A param that nobody here knows gives the team back before the first fight: without its effect a fight would look like any other.
func TestUnknownParamIsRefused(t *testing.T) {
	cfgs, err := read("testdata/teams.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(cfgs, func(cfg string) bool { return charLine.MatchString(cfg) && play(cfg, 1, false).refused == "" })
	if at < 0 {
		t.Skip("the engine is off: gcsim has changed since the port")
	}
	for _, params := range []string{"abyss_shock_new=1", "hexerei=0", "react_new=20"} {
		loc := charLine.FindStringIndex(cfgs[at])
		cfg := cfgs[at][:loc[1]-1] + " +params=[" + params + "];" + cfgs[at][loc[1]:]
		if v := play(cfg, 1, false); v.err != nil || !strings.HasPrefix(v.refused, "flat: parameter ") {
			t.Errorf("%s: refused %q, error %v", params, v.refused, v.err)
		}
	}
}

// A line of a character without params.
var charLine = regexp.MustCompile(`(?m)^\w+ char lvl=[^;\[]*;`)

// A new port has to reach teams.py, or no random team would ever have it.
func TestPortsFile(t *testing.T) {
	b, err := os.ReadFile(portsFile)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(b), "\r\n", "\n") != string(portsJSON()) {
		t.Error("ports.json is old: go run ./cmd/flatcheck -ports > cmd/flatcheck/ports.json")
	}
}
