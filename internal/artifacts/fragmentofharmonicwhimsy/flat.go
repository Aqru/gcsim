package fragmentofharmonicwhimsy

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.FragmentOfHarmonicWhimsy, newFlat, "5729dd9bca778778") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key(fohw2pc), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	stacks := flat.Keep(s, new(int))
	m := flat.StatMod{Key: s.Key(fohw4pc), Dur: 6 * 60, Hitlag: true, Stat: attributes.DmgP, Fn: func() float64 { return 0.18 * float64(*stacks) }}
	s.OnDebt(func(char int, change float64) {
		if char != c.Index || change == 0 {
			return
		}
		if !c.StatModIsActive(m.Key) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatMod(m)
	})
	return nil
}
