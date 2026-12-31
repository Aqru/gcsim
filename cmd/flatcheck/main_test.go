package main

import (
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

// The effects of the 7.3 Spiral Abyss are params of a character that this engine does not know. It has to give such a team back
// before the first fight: a fight without the effect would look like any other.
func TestAbyssEffectsAreRefused(t *testing.T) {
	cfgs, err := read("testdata/teams.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(cfgs, func(cfg string) bool { return charLine.MatchString(cfg) && play(cfg, 1, false).refused == "" })
	if at < 0 {
		t.Skip("the engine is off: gcsim has changed since the port")
	}
	for _, params := range []string{
		"abyss_shock=36171,abyss_shock_stacks=1,abyss_shock_cd=180,abyss_shock_gap=0,abyss_shock_on_shielded=1",
		"abyss_swirl=75,abyss_swirl_dur=240",
		"react_superconduct=200",
	} {
		loc := charLine.FindStringIndex(cfgs[at])
		cfg := cfgs[at][:loc[1]-1] + " +params=[" + params + "];" + cfgs[at][loc[1]:]
		if v := play(cfg, 1, false); v.err != nil || !strings.HasPrefix(v.refused, "flat: parameters of ") {
			t.Errorf("%s: refused %q, error %v", params, v.refused, v.err)
		}
	}
}

// A line of a character without params.
var charLine = regexp.MustCompile(`(?m)^\w+ char lvl=[^;\[]*;`)
