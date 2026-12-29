package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// TestMoonpiercerLeafPickedUpByDefault: without pickup_delay the Leaf is picked up by whoever is active 2s after the proc,
// an explicit pickup_delay=0 still leaves it on the ground.
func TestMoonpiercerLeafPickedUpByDefault(t *testing.T) {
	const buff = "stillwood-moonshadow"
	for _, tc := range []struct {
		params string
		refine int
		delay  int // frames from the proc to the buff, 0 = no buff
		want   float64
	}{
		{"", 1, 120, 0.16},
		{"", 5, 120, 0.32},
		{"pickup_delay=180", 5, 180, 0.32},
		{"pickup_delay=0", 5, 0, 0},
	} {
		proc, picked, gain, onHolder := -1, -1, 0.0, false
		prev := 0.0
		play(t, []member{
			{name: "thoma", weapon: "moonpiercer", refine: tc.refine, params: tc.params},
			{name: "nahida", weapon: "apprenticesnotes"},
		}, "nahida skill; thoma skill; nahida attack:12;", opts{seconds: 15, tick: func(c *core.Core) {
			holder, active := c.Player.Chars()[0], c.Player.Chars()[1]
			if proc < 0 && holder.StatusIsActive("moonpiercer-icd") {
				proc = c.F
			}
			now := active.Stat(attributes.ATKP)
			if picked < 0 && active.StatModIsActive(buff) {
				picked, gain = c.F, now-prev
			}
			prev = now
			if holder.StatModIsActive(buff) {
				onHolder = true
			}
		}})
		if proc < 0 {
			t.Fatalf("%q: no proc", tc.params)
		}
		if onHolder {
			t.Errorf("%q: the off-field holder has the buff", tc.params)
		}
		if tc.delay == 0 {
			if picked >= 0 {
				t.Errorf("%q: buff at frame %v, want none", tc.params, picked)
			}
			continue
		}
		if picked < 0 {
			t.Errorf("%q: nobody picked up the Leaf", tc.params)
			continue
		}
		if d := picked - proc; d < tc.delay-1 || d > tc.delay+1 {
			t.Errorf("%q: picked up %v frames after the proc, want %v", tc.params, d, tc.delay)
		}
		if math.Abs(gain-tc.want) > 1e-6 {
			t.Errorf("%q r%v: buff %v, want %v", tc.params, tc.refine, gain, tc.want)
		}
	}
}
