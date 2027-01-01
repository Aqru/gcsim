package surfsup

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SurfsUp, newFlat, "af5a9cc3e19a11ef") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("surfs-up-hp%"), Dur: -1, Stat: attributes.HPP, Val: 0.15 + r*0.05})
	k, icd, lose, gain, stacks, per := s.Key(buffKey), s.Key(icdKey), s.Key(loseStackIcd), s.Key(gainStackIcd), flat.Keep(s, new(int)), 0.09+r*0.03
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += per * float64(min(*stacks, 4))
		}
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 15*60, true)
			*stacks = 4
			c.AddAttackMod(k, 14*60, true, buff)
		}
	})
	four := flat.Fn(func(int) { *stacks = 4 }) // the fifth is there only for the normal attack of the same moment
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || !c.AttackModIsActive(k) || c.StatusIsActive(gain) {
			return
		}
		*stacks = min(*stacks+1, 5)
		if *stacks == 5 {
			c.QueueTask(four, 0, .5*60)
		}
		c.AddStatus(gain, 1.5*60, true)
	}, flat.Vaporize)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal || s.Active() != c.Index || !c.AttackModIsActive(k) || c.StatusIsActive(lose) {
			return
		}
		*stacks = max(*stacks-1, 0)
		c.AddStatus(lose, 1.5*60, true)
	})
	return nil
}
