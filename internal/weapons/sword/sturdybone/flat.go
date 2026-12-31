package sturdybone

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SturdyBone, newFlat, "206484efdbb03aad") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	k, v, hits := s.Key(buffKey), 0.12+0.04*float64(c.Refine), flat.Keep(s, new(int))
	s.AddStamPercentMod(func(a action.Action) float64 {
		if a != action.ActionDash || s.Active() != c.Index {
			return 0
		}
		return -0.15
	})
	s.OnUse(action.ActionDash, func() {
		if s.Active() == c.Index {
			*hits = 18
			c.AddStatus(k, 7*60, true)
		}
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal || !c.StatusIsActive(k) || *hits == 0 {
			return
		}
		add := c.TotalAtk() * v
		h.FlatDmg += add
		*hits--
	})
	return nil
}
