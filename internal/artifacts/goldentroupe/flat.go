package goldentroupe

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.GoldenTroupe, newFlat, "87e736dcc890d7f6") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddAttackMod(s.Key("troupe-2pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
				h.Stats[attributes.DmgP] += 0.2
			}
		})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct {
		swap int
		dmg  float64
	}{-1, 0.25})
	over := flat.Fn(func(src int) {
		if st.swap == src && s.Active() == c.Index {
			st.dmg = 0.25
		}
	})
	s.OnSwap(func(prev, next int) {
		if prev == c.Index {
			st.swap = -1
			st.dmg = 0.5
		} else if next == c.Index {
			st.swap = s.F
			s.After(over, s.F, 2*60)
		}
	})
	c.AddAttackMod(s.Key("troupe-4pc"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.DmgP] += st.dmg
		}
	})
	return func() {
		if s.Active() != c.Index {
			st.dmg = 0.5
		}
	}
}
