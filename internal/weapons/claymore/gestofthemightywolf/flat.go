package gestofthemightywolf

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.GestOfTheMightyWolf, newFlat, "38dc737e3074c193") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	if c.Base.Key == keys.Mavuika {
		flat.Refuse("gest of the mighty wolf on Mavuika: her charged attack has segments")
	}
	c.AddStatMod(flat.StatMod{Key: s.Key(gestAttackSpeedKey), Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return 0.1
		}
		return 0
	}})
	per, stacks := 0.055+0.02*float64(c.Refine), flat.Keep(s, new(int))
	k, icd := s.Key(gestStacksKey), s.Key(gestNormalICDKey)
	val := func(int) float64 { return per * float64(*stacks) }
	var give func(*flat.Char)
	add := func(n int) {
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		give(c)
		*stacks = min(4, *stacks+n)
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index && h.AttackTag == attacks.AttackTagNormal && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 0, false)
			add(1)
		}
	})
	s.OnStateChange(func(_, next action.AnimationState) {
		if s.Active() == c.Index && next == action.ChargeAttackState && !s.Segmented() {
			add(2)
		}
	})
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			add(2)
		}
	})
	return func() {
		stats := []attributes.Stat{attributes.DmgP}
		if s.Ref.Player.GetHexereiCount() >= 2 {
			stats = append(stats, attributes.CD)
		}
		give = s.StatModsFn(gestStacksKey, 4*60, false, stats, val)
	}
}
