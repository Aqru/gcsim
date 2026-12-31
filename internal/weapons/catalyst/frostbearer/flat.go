package frostbearer

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Frostbearer, newFlat, "2b567092dba74eb4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	icd, prob, cryo := s.Key("frostbearer-icd"), 0.5+r*0.1, 1.6+r*0.4
	ai := common.FlatProc(s, c, icicleAbil, 0.65+r*0.15, 3)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
			return
		}
		if s.Rand.Float64() < prob {
			c.AddStatus(icd, 600, true)
			s.QueueAttack(ai, 0, icicleDelay)
		}
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagWeaponSkill && h.ActorIndex == c.Index && h.Abil == icicleAbil && s.AuraContains(attributes.Cryo, attributes.Frozen) {
			h.Mult = cryo
		}
	})
	return nil
}
