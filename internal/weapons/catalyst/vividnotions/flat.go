package vividnotions

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.VividNotions, newFlat, "4973494028cbce2b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	plunge, abil, plungeCD, abilCD := s.Key(plungeBuff), s.Key(skillBurstBuff), 0.21+r*0.07, 0.3+r*0.1
	c.AddStatMod(flat.StatMod{Key: s.Key("vividnotions-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.21 + r*0.07})
	c.AddAttackMod(s.Key("vividnotions-cd"), -1, false, func(h *flat.Hit) {
		if h.AttackTag != attacks.AttackTagPlunge {
			return
		}
		cd := 0.0
		if c.StatusIsActive(plunge) {
			cd += plungeCD
		}
		if c.StatusIsActive(abil) {
			cd += abilCD
		}
		h.Stats[attributes.CD] += cd
	})
	s.OnStateChange(func(_, next action.AnimationState) {
		if s.Active() == c.Index && next == action.PlungeAttackState {
			c.AddStatus(plunge, 15*60, true)
		}
	})
	use := func() {
		if s.Active() == c.Index {
			c.AddStatus(abil, 15*60, true)
		}
	}
	s.OnUse(action.ActionSkill, use)
	s.OnUse(action.ActionBurst, use)
	end := flat.Fn(func(x int) { // both, unless they have started again
		if x&0xffffffff == c.StatusExpiry(plunge) {
			c.DeleteStatus(plunge)
		}
		if x>>32 == c.StatusExpiry(abil) {
			c.DeleteStatus(abil)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagPlunge && h.Durability != 0 {
			c.QueueTask(end, c.StatusExpiry(plunge)|c.StatusExpiry(abil)<<32, 0.1*60)
		}
	})
	return nil
}
