package alley

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AlleyHunter, newFlat, "b8f82da5d73503e8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	st := flat.Keep(s, &struct{ stacks, changed int }{stacks: min(c.WeaponParam("stacks"), 10)})
	dmg := 0.015 + float64(c.Refine)*0.005
	c.AddAttackMod(s.Key("alley-hunter"), -1, false, func(h *flat.Hit) { h.Stats[attributes.DmgP] += dmg * float64(st.stacks) })
	var up, down flat.Fn
	on := flat.Keep(s, new(bool))
	down = func(src int) {
		if *on && st.stacks > 0 && src == st.changed {
			st.stacks = max(st.stacks-2, 0)
			c.QueueTask(down, src, 60)
		}
	}
	up = func(src int) {
		if !*on && st.stacks < 10 && src == st.changed {
			st.stacks++
			s.After(up, src, 60)
		}
	}
	move := func(active bool) {
		*on, st.changed = active, s.F
		if active {
			c.QueueTask(down, s.F, decDelay)
		} else {
			s.After(up, s.F, 60)
		}
	}
	s.OnSwap(func(prev, next int) {
		if next == c.Index || prev == c.Index {
			move(next == c.Index)
		}
	})
	return func() { move(s.Active() == c.Index) }
}
