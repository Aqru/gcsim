package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

func TestSacrificersStaffLastsSixSeconds(t *testing.T) {
	art := attacks.AttackTagElementalArt
	hit := scriptedHits(map[int]attacks.AttackTag{60: art, 390: art})
	atk := map[int]float64{}
	play(t, []member{{name: "xiangling", weapon: "sacrificersstaff"}}, "wait(900);", opts{seconds: 15, tick: func(c *core.Core) {
		hit(c)
		atk[c.F] = c.Player.Chars()[0].Stat(attributes.ATKP)
	}})
	// the second hit lands 5.5s after the first one: it adds a stack and restarts the 6s
	for f, want := range map[int]float64{50: 0, 100: 0.08, 385: 0.08, 400: 0.16, 740: 0.16, 760: 0} {
		if got := atk[f] - atk[50]; math.Abs(got-want) > 1e-6 {
			t.Errorf("frame %v: ATK bonus %v, want %v", f, got, want)
		}
	}
}
