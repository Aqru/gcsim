package starsealed

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.StarsealedEdict, newFlat, "e7f13cadf250dfa7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	mult := 0.75 + (0.25 * float64(c.Refine))
	c.AddStatMod(flat.StatMod{Key: s.Key("starsealed-cd"), Dur: -1, Stat: attributes.CD, Val: 0.24 * mult})
	stacks := flat.Keep(s, new(int))
	skillEM, stackEM, stackCD := 48*mult, 24*mult, 0.12*mult
	k := s.Key(skillEMKey)
	em := flat.StatMod{Key: k, Dur: 20 * 60, Hitlag: true, Stat: attributes.EM, Fn: func() float64 { return skillEM + stackEM*float64(*stacks) }}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			*stacks = 0
			c.AddStatMod(em)
		}
	})
	s.OnReact(func(*flat.Hit) {
		if c.StatModIsActive(k) && *stacks < 3 {
			*stacks++
		}
	}, append([]flat.React{flat.Hyperbloom, flat.Burgeon}, flat.EnemyReaction...)...)
	field := s.PolestarField()
	c.AddAttackMod(s.Key("starsealed-ssc-cd"), -1, true, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagDirectStellarConduct && c.StatModIsActive(k) && c.StatusIsActive(field) {
			h.Stats[attributes.CD] += stackCD * float64(*stacks)
		}
	})
	return nil
}
