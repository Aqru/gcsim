package filletblade

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FilletBlade, newFlat, "f3a09d29a39c8593") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, cd := s.Key(icdKey), 960-60*c.Refine
	ai := common.FlatProc(s, c, "Fillet Blade Proc", 2.0+0.4*float64(c.Refine), 0)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) || s.Rand.Float64() > 0.5 || h.Dmg == 0 {
			return
		}
		s.QueueAttack(ai, 0, 1)
		c.AddStatus(icd, cd, true)
	})
	return nil
}
