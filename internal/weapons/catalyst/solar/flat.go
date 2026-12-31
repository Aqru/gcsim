package solar

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SolarPearl, newFlat, "bb782bc3612dfb6b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	normal, abil, dmg := s.Key("solar-na-buff"), s.Key("solar-skill-burst-buff"), 0.15+float64(c.Refine)*0.05
	forNormal := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += dmg
		}
	}
	forAbil := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += dmg
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			c.AddAttackMod(normal, 6*60, true, forNormal)
		case attacks.AttackTagNormal:
			c.AddAttackMod(abil, 6*60, true, forAbil)
		}
	})
	return nil
}
