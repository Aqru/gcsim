package halberd

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Halberd, newFlat, "0e2f09140687e115") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, window := s.Key("halberd-icd"), s.Key("halberd-window")
	ai := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Halberd Proc",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       1.20 + float64(c.Refine)*0.40,
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal {
			return
		}
		if !c.StatusIsActive(window) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(window, 3, true)
			c.AddStatus(icd, 4+600, true)
		}
		s.QueueAttack(&ai, 0, 1)
	})
	return nil
}
