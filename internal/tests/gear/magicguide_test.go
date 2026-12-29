package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/enemy"
)

// Magic Guide R5 gives 24% DMG against Hydro and Electro auras, not against Cryo ones.
func TestMagicGuideAuras(t *testing.T) {
	for _, tc := range []struct {
		aura info.ReactionModKey
		want float64
	}{
		{info.ReactionModKeyHydro, 0.24},
		{info.ReactionModKeyElectro, 0.24},
		{info.ReactionModKeyCryo, 0},
		{info.ReactionModKeyFrozen, 0},
		{info.ReactionModKeyPyro, 0},
	} {
		var c *core.Core
		r := play(t, []member{{name: "wriothesley", weapon: "magicguide", refine: 5}}, "wriothesley attack;", opts{
			seconds: 2,
			setup:   func(x *core.Core) { c = x },
			tick: func(*core.Core) {
				c.Combat.Enemy(0).(*enemy.Enemy).SetAuraDurability(tc.aura, 50, 0)
			},
		})
		hits := r.named("Normal")
		if len(hits) == 0 {
			t.Fatalf("%v: no hits", tc.aura)
		}
		if got := hits[0].Snapshot.Stats[attributes.DmgP]; math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%v: dmg bonus %v, want %v", tc.aura, got, tc.want)
		}
	}
}
