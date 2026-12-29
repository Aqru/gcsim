package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// The foam lives 180 frames and the next one can start after 210. Healing in between has no foam to go to,
// and a heal of 0 HP starts none.
func TestOceanHuedClam(t *testing.T) {
	for name, tc := range map[string]struct {
		heals map[int]float64 // by frame
		want  []float64       // flat damage of each foam
	}{
		"gap heal is lost":       {map[int]float64{60: 1000, 100: 500, 250: 5000, 280: 2000}, []float64{1350, 1800}},
		"empty heal starts none": {map[int]float64{60: 0, 245: 1000}, []float64{900}},
	} {
		t.Run(name, func(t *testing.T) {
			r := play(t, []member{{name: "barbara", weapon: "prototypeamber", set: "oceanhuedclam", count: 4}},
				"wait(600);", opts{seconds: 10, tick: func(c *core.Core) {
					if amt, ok := tc.heals[c.F]; ok {
						c.Player.Heal(info.HealInfo{Caller: 0, Target: 0, Message: "test", Src: amt})
					}
				}})
			foams := r.named("Sea-Dyed Foam")
			if len(foams) != len(tc.want) {
				t.Fatalf("%v foams, want %v", len(foams), len(tc.want))
			}
			for i, f := range foams {
				if math.Abs(f.Info.FlatDmg-tc.want[i]) > 1e-6 {
					t.Errorf("foam %v: flat damage %v, want %v", i+1, f.Info.FlatDmg, tc.want[i])
				}
			}
		})
	}
}
