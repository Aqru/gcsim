package tulaytullahsremembrance

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TulaytullahsRemembrance, newFlat, "618ce7c1cf4303e9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	speed, per := 0.075+r*0.025, 0.036+r*0.012
	c.AddStatMod(flat.StatMod{Key: s.Key(atkSpdKey), Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return speed
		}
		return 0
	}})
	st := flat.Keep(s, &struct{ stacks, src int }{})
	k, icd := s.Key(buffKey), s.Key(icdKey)
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += per * float64(st.stacks)
		}
	}
	var gain flat.Fn
	gain = func(src int) {
		if st.stacks > 9 || st.src != src {
			return
		}
		st.stacks++
		c.QueueTask(gain, src, 60)
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			st.stacks, st.src = 0, s.F
			c.QueueTask(gain, s.F, 60)
			c.AddAttackMod(k, 14*60, true, buff)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagNormal && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 0.3*60, true)
			st.stacks = min(st.stacks+2, 10)
		}
	})
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index && c.AttackModIsActive(k) {
			st.stacks, st.src = 0, -1
			c.DeleteAttackMod(k)
		}
	})
	return nil
}
