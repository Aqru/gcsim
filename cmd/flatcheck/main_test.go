package main

import "testing"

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
