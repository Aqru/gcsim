package dragonspine

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DragonspineSpear, newFlat, "a5ed075dff9ba3ab") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("dragonspine-spear-icd")
	atkc, prob := 1.6+r*0.4, 0.5+r*0.1
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       icicleAbil,
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       0.65 + r*0.15,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)),
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
			return
		}
		if s.Rand.Float64() < prob {
			c.AddStatus(icd, 600, true)
			s.QueueAttack(&ai, 0, icicleDelay)
		}
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.Abil == icicleAbil && s.AuraContains(attributes.Cryo, attributes.Frozen) {
			h.Mult = atkc
		}
	})
	return nil
}
