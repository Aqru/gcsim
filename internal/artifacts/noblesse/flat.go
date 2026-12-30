package noblesse

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/hacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.NoblesseOblige, newFlat, "f338b28972ed1a3e") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddAttackMod(s.Key("nob-2pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalBurst {
				h.Stats[attributes.DmgP] += 0.20
			}
		})
	}
	if count < 4 {
		return nil
	}
	m := flat.StatMod{Key: s.Key("nob-4pc"), Dur: 720, Hitlag: true, Stat: attributes.ATKP, Val: 0.2}
	give := flat.Fn(func(i int) { s.Chars[i].AddStatMod(m) })
	special := hacks.NOCharIsSpecial(c.Base.Key)
	s.OnUse(action.ActionBurst, func() {
		if s.Active() != c.Index {
			return
		}
		for i, x := range s.Chars {
			delay := 0
			if i == c.Index && special {
				delay = 1
			}
			x.QueueTask(give, i, delay)
		}
	})
	return nil
}
