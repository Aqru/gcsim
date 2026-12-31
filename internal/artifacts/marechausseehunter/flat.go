package marechausseehunter

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.MarechausseeHunter, newFlat, "85c59be3fa93fd1e") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddAttackMod(s.Key("mh-2pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
				h.Stats[attributes.DmgP] += 0.15
			}
		})
	}
	if count < 4 {
		return nil
	}
	k, stacks := s.Key("mh-4pc"), flat.Keep(s, new(int))
	m := flat.StatMod{Key: k, Dur: 5 * 60, Hitlag: true, Stat: attributes.CR, Fn: func() float64 { return 0.12 * float64(*stacks) }}
	changed := func() {
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatMod(m)
	}
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char == c.Index && s.Active() == c.Index && d.Amount > 0 {
			changed()
		}
	})
	s.OnHeal(func(h flat.Healed) {
		if s.Active() == c.Index && h.Target == c.Index && h.Amount > 0 && math.Abs(h.Amount-h.Over) > 1e-9 {
			changed()
		}
	})
	return nil
}
