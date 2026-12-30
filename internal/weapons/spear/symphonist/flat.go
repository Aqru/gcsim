package symphonist

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SymphonistOfScents, newFlat, "43fdff571ab5e90c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	self := 0.09 + r*0.03
	c.AddStatMod(flat.StatMod{Key: s.Key("symphonist-atkp"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
		if s.Active() != c.Index {
			return self + self
		}
		return self
	}})
	heal := flat.StatMod{Key: s.Key(buffKey), Dur: bufDur, Hitlag: true, Stat: attributes.ATKP, Val: 0.24 + r*0.08}
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index {
			return
		}
		c.AddStatMod(heal)
		if h.Target != c.Index {
			s.Chars[h.Target].AddStatMod(heal)
		}
	})
	return nil
}
