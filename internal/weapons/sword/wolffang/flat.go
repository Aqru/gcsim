package wolffang

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WolfFang, newFlat, "4ccb63233d113280") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	dmg := 0.12 + 0.04*float64(c.Refine)
	c.AddAttackMod(s.Key("wolf-fang"), -1, false, func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += dmg
		}
	})
	flatEvent(s, c, "wolf-fang-skill", attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold)
	flatEvent(s, c, "wolf-fang-burst", attacks.AttackTagElementalBurst)
	return nil
}

func flatEvent(s *flat.Sim, c *flat.Char, name string, tags ...attacks.AttackTag) {
	stacks := flat.Keep(s, new(int))
	cr := 0.015 + 0.005*float64(c.Refine)
	k, icd := s.Key(name), s.Key(name+"-icd")
	buff := func(h *flat.Hit) {
		if requiredTag(h.AttackTag, tags...) {
			h.Stats[attributes.CR] += cr * float64(*stacks)
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || !requiredTag(h.AttackTag, tags...) || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 0.1*60, true)
		if !c.AttackModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 4)
		c.AddAttackMod(k, 10*60, true, buff)
	})
}
