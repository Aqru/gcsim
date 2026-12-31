package ashgraven

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AshGravenDrinkingHorn, newFlat, "3c91365000ab7a5e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, hp := s.Key(icdKey), 0.3+float64(c.Refine)*0.1
	ai := *common.FlatProc(s, c, "Ash-Graven Drinking Horn Proc", 0, 3)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 15*60, true)
		x := ai
		x.FlatDmg = c.MaxHP() * hp
		s.QueueAttack(&x, 0, 1)
	})
	return nil
}
