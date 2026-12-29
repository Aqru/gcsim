package gear

import (
	"math"
	"slices"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// flowerStacks is the bonus of every hit in R1 stacks of 6%.
func flowerStacks(hits []info.AttackEvent) []int {
	var out []int
	for _, h := range hits {
		out = append(out, int(math.Round(h.Snapshot.Stats[attributes.DmgP]/0.06)))
	}
	return out
}

// A stack comes every 0.5s in Aiming Mode, not once per shot; they go 10s after leaving it.
func TestFlowerWreathedFeathersStacks(t *testing.T) {
	ganyu := []member{{name: "ganyu", weapon: "flowerwreathedfeathers"}}
	for _, tc := range []struct {
		name, script string
		want         []int
	}{
		// arrows leave 103 frames into a 113 frame shot
		{"back to back", "ganyu aim:3;", []int{3, 6, 6}},
		// 74 frames of aiming each, the 0.5s starts over after a dash
		{"dash cancel", "ganyu aim[hold=1], dash; ganyu aim[hold=1], dash;", []int{2, 4}},
		// the first shot is too short for a stack
		{"short shot", "ganyu aim[hold=0], dash; ganyu aim[hold=0], dash;", []int{0, 0}},
		{"kept for 10s", "ganyu aim, dash; wait(540); ganyu aim;", []int{3, 6}},
		{"gone after 10s", "ganyu aim, dash; wait(640); ganyu aim;", []int{3, 3}},
	} {
		var hits []info.AttackEvent
		for _, prefix := range []string{"Frostflake Arrow", "Fully-Charged", "Aimed"} {
			for _, h := range play(t, ganyu, tc.script, opts{}).named(prefix) {
				if h.Info.Abil != "Frostflake Arrow Bloom" {
					hits = append(hits, h)
				}
			}
		}
		got := flowerStacks(hits)
		if !slices.Equal(got, tc.want) {
			t.Errorf("%v: stacks %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A volley of Chasca is released at once: all its shells fly with the stacks of that moment.
func TestFlowerWreathedFeathersChascaVolley(t *testing.T) {
	r := play(t, []member{{name: "chasca", weapon: "flowerwreathedfeathers"}}, "chasca skill, aim[bullets=6]; wait(60);", opts{seconds: 12})
	var hits []info.AttackEvent
	for _, h := range r.named("Sh") {
		if h.Info.AttackTag == attacks.AttackTagExtra {
			hits = append(hits, h)
		}
	}
	if len(hits) != 6 {
		t.Fatalf("%v shells, want 6", len(hits))
	}
	if got := flowerStacks(hits); slices.Min(got) != slices.Max(got) || got[0] == 0 {
		t.Errorf("stacks of the shells: %v, want the same above 0", got)
	}
}
