package cloudforged

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Cloudforged, newFlat, "042ee55b9977e976") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	per, k, stacks := 30.0+10.0*float64(c.Refine), s.Key(buffKey), flat.Keep(s, new(int))
	m := flat.StatMod{Key: k, Dur: 18 * 60, Hitlag: true, Stat: attributes.EM, Fn: func() float64 { return per * float64(*stacks) }}
	spent := func(x *flat.Char, pre, _ float64) {
		if x != c || c.Energy >= pre {
			return
		}
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		c.AddStatMod(m)
	}
	s.OnEnergy(func(x *flat.Char, pre, amt float64, _ bool) { spent(x, pre, amt) })
	s.OnEnergyBurst(spent)
	return nil
}
