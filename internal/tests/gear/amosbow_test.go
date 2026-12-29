package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// The windup of Yoimiya's C6 arrow is not flight: 15 frames in the air are 2 stacks, not 5.
func TestAmosBowYoimiyaC6Arrow(t *testing.T) {
	r := play(t, []member{{name: "yoimiya", cons: 6, weapon: "amosbow"}}, "yoimiya skill, attack:15;", opts{})
	for abil, want := range map[string]float64{"Normal": 0.12 + 0.08, "Kindling (C6)": 0.12 + 2*0.08} {
		hits := r.named(abil)
		if len(hits) == 0 {
			t.Fatalf("no hits of %v", abil)
		}
		for _, h := range hits {
			if got := h.Snapshot.Stats[attributes.DmgP]; math.Abs(got-want) > 1e-9 {
				t.Errorf("%v: DMG%% %v, want %v", h.Info.Abil, got, want)
			}
		}
	}
}
