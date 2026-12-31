package crescent

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CrescentPike, newFlat, "8fefa0fd7c91b6c7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	buff, ai := s.Key("crescent-pike-buff"), common.FlatProc(s, c, "Crescent Pike Proc", .15+float64(c.Refine)*.05, 1)
	ai.At = nil
	s.OnParticle(func() {
		if s.Active() == c.Index {
			c.AddStatus(buff, 300, true)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && common.FlatIsNormalOrExtra(h) && h.Dmg != 0 && c.StatusIsActive(buff) {
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
