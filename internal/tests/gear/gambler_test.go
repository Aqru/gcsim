package gear

import (
	"math"
	"testing"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
)

// Sayu's roll hits carry the hold skill tag and her kick the plain one: both are Elemental Skill DMG.
func TestGamblerHoldSkillHits(t *testing.T) {
	bonus := func(set string) map[attacks.AttackTag]float64 {
		r := play(t, []member{{name: "sayu", weapon: "wastergreatsword", set: set, count: 2}}, "sayu skill[hold=60], attack;", opts{seconds: 8})
		out := map[attacks.AttackTag]float64{}
		for _, h := range r.hits {
			out[h.Info.AttackTag] = h.Snapshot.Stats[attributes.DmgP]
		}
		return out
	}
	with, without := bonus("gambler"), bonus("")
	for tag, want := range map[attacks.AttackTag]float64{
		attacks.AttackTagElementalArt:     0.2,
		attacks.AttackTagElementalArtHold: 0.2,
		attacks.AttackTagNormal:           0,
	} {
		base, ok := without[tag]
		if !ok {
			t.Fatalf("no hits with tag %v", tag)
		}
		if got := with[tag] - base; math.Abs(got-want) > 1e-9 {
			t.Errorf("tag %v: bonus %v, want %v", tag, got, want)
		}
	}
}
