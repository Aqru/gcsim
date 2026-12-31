package vermillion

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.VermillionHereafter, newFlat, "f1f514180ee3a7d3") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("verm-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ n int }{})
	k, icd := s.Key(verm4pckey), s.Key("verm-4pc-icd")
	m := flat.StatMod{Key: k, Dur: 16 * 60, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 { return 0.08 + float64(st.n)*0.1 }}
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index {
			st.n = 0
			c.AddStatMod(m)
		}
	})
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char != c.Index || d.Amount <= 0 || !c.StatModIsActive(k) || c.StatusIsActive(icd) || st.n == 4 {
			return
		}
		st.n++
		c.AddStatus(icd, 48, true)
	})
	s.OnSwap(func(int, int) {
		c.DeleteStatMod(k)
		st.n = 0
	})
	return nil
}
