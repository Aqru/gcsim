package jadefallssplendor

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.JadefallsSplendor, newFlat, "4c06cf73f23ee607") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct {
		src int
		dmg float64
	}{})
	energy, mult, most := 4+r*0.5, 0.001+r*0.002, 0.04+r*0.08
	m := flat.StatMod{Key: s.Key("jadefall-buff"), Dur: 3 * 60, Hitlag: true, Stat: attributes.EleToDmgP(c.Base.Element), Fn: func() float64 { return st.dmg }}
	give := flat.Fn(func(src int) {
		if st.src == src {
			c.AddEnergy(energy)
		}
	})
	buff := func() {
		st.src = s.F
		c.QueueTask(give, s.F, 142)
		st.dmg = min(c.MaxHP()*0.001*mult, most)
		c.AddStatMod(m)
	}
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index {
			buff()
		}
	})
	s.OnShielded(func(x *flat.Shield) {
		if x.Owner == c.Index {
			buff()
		}
	})
	return nil
}
