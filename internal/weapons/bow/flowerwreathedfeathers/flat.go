package flowerwreathedfeathers

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FlowerWreathedFeathers, newFlat, "25868a3fb6a132bc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	if c.Base.Key == keys.Chasca {
		flat.Refuse("flower-wreathed feathers on Chasca: her volley flies in the aim animation")
	}
	st := flat.Keep(s, &struct {
		stacks, aim, leave int
		aiming             bool
	}{leave: -1})
	per := 0.045 + 0.015*float64(c.Refine)
	c.AddAttackMod(s.Key(buffStatus), -1, false, func(h *flat.Hit) {
		if common.FlatIsExtra(h) {
			h.Stats[attributes.DmgP] += per * float64(st.stacks)
		}
	})
	var add flat.Fn
	add = func(src int) {
		if st.aim != src || !st.aiming && st.leave != s.F {
			return
		}
		st.stacks = min(st.stacks+1, maxStacks)
		c.QueueTask(add, src, stackInterval)
	}
	clean := flat.Fn(func(src int) {
		if !st.aiming && st.leave == src {
			st.stacks = 0
		}
	})
	s.OnStateChange(func(_, next action.AnimationState) {
		aiming := next == action.AimState
		if s.Active() != c.Index || aiming == st.aiming {
			return
		}
		st.aiming = aiming
		if !aiming {
			st.leave = s.F
			c.QueueTask(clean, s.F, 10*60)
			return
		}
		if st.leave != s.F || st.aim < 0 {
			st.aim = s.F
			c.QueueTask(add, s.F, stackInterval)
		}
	})
	return nil
}
