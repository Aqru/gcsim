package scarletsands

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.StaffOfTheScarletSands, newFlat, "f7c86928bed0237e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, k := float64(c.Refine), s.Key(skillBuff)
	base, per := 0.39+0.13*r, 0.21+0.07*r
	c.AddStatMod(flat.StatMod{Key: s.Key("scarletsands"), Dur: -1, Stat: attributes.ATK, Extra: true, Fn: func() float64 {
		return base * c.NonExtraStat(attributes.EM)
	}})
	st := flat.Keep(s, &struct{ stacks, recent int }{})
	m := flat.StatMod{Key: k, Dur: 10 * 60, Hitlag: true, Stat: attributes.ATK, Extra: true, Fn: func() float64 {
		return per * c.NonExtraStat(attributes.EM) * float64(st.stacks)
	}}
	forget := flat.Fn(func(int) { st.recent-- })
	common.FlatOnDamage(s, c, common.FlatIsSkill, func(*flat.Hit) {
		if st.recent >= 3 {
			return
		}
		st.recent++
		c.QueueTask(forget, 0, 0.3*60)
		if !c.StatModIsActive(k) {
			st.stacks = 0
		}
		st.stacks = min(st.stacks+1, 3)
		c.AddStatMod(m)
	})
	return nil
}
