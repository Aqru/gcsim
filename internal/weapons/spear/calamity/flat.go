package calamity

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CalamityQueller, newFlat, "7d5a2546df2de78a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	s.StatMods("calamity-dmg", -1, false, common.AllElements, func(int) float64 { return .09 + r*.03 })(c)
	st := flat.Keep(s, &struct {
		stacks, gained int
		ticking        bool
	}{})
	var grow flat.Fn
	grow = func(int) {
		if st.stacks < 6 {
			st.stacks++
			if st.stacks != 6 {
				c.QueueTask(grow, 0, 60)
			}
		}
		st.ticking = st.stacks != 6
	}
	over := flat.Fn(func(src int) {
		if st.gained == src {
			st.stacks = 0
		}
	})
	per := .024 + r*.008
	m := flat.StatMod{Key: s.Key("calamity-consummation"), Dur: 1200, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 {
		atk := per * float64(st.stacks)
		if s.Active() != c.Index {
			atk *= 2
		}
		return atk
	}}
	common.FlatOnUse(s, c, action.ActionSkill, func() {
		st.gained = s.F
		c.QueueTask(over, s.F, 1200)
		if !st.ticking && st.stacks < 6 {
			st.ticking = true
			c.QueueTask(grow, 0, 60)
		}
		c.AddStatMod(m)
	})
	return nil
}
