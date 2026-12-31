package vourukashasglow

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.VourukashasGlow, newFlat, "398f1f81cbab764a") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("vg-2pc"), Dur: -1, Stat: attributes.HPP, Val: 0.20})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ n int }{})
	var stacks [5]flat.Key
	for i := range stacks {
		stacks[i] = s.Key(fmt.Sprintf("vg-4pc-%v-stack", i+1))
	}
	bonus := func(v float64) func(*flat.Hit) {
		return func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
				h.Stats[attributes.DmgP] += v
			}
		}
	}
	stack := bonus(0.08)
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char != c.Index || d.Amount <= 0 || !d.External {
			return
		}
		c.AddAttackMod(stacks[st.n], 300, true, stack)
		st.n = (st.n + 1) % 5
	})
	c.AddAttackMod(s.Key("vg-4pc"), -1, false, bonus(0.1))
	return nil
}
