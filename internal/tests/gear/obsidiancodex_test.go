package gear

import (
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The 2-piece bonus is a damage modifier with an on-field condition, so Mualani's burst loses it
// when she leaves the field before the missile lands.
func TestObsidianCodexChecksFieldOnHit(t *testing.T) {
	dmgP := func(set, script string) float64 {
		t.Helper()
		r := play(t, []member{
			{name: "mualani", weapon: "ringofyaxche", set: set, count: 2},
			{name: "bennett", weapon: "favoniussword"},
		}, script, opts{seconds: 10})
		hits := r.named("Boomsharka-laka")
		if len(hits) != 1 {
			t.Fatalf("%v: burst hits: %v, want 1", script, len(hits))
		}
		return hits[0].Snapshot.Stats[attributes.DmgP]
	}
	for _, tc := range []struct {
		script string
		want   float64
	}{
		{"mualani skill, burst; bennett swap; wait(200);", 0},
		{"mualani skill, burst, walk; wait(60);", 0.15},
	} {
		got := dmgP("obsidiancodex", tc.script) - dmgP("", tc.script)
		if d := got - tc.want; d > 1e-9 || d < -1e-9 {
			t.Errorf("%v: bonus %v, want %v", tc.script, got, tc.want)
		}
	}
}
