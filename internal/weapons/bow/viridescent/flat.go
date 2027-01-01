package viridescent

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheViridescentHunt, newFlat, "31210cce4dfe87c2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, cd, ai := s.Key("viridescent-hunt-icd"), 900-c.Refine*60, common.FlatProc(s, c, "Viridescent", 0.3+float64(c.Refine)*0.1, 3)
	common.FlatOnDamage(s, c, common.FlatIsNormalOrExtra, func(*flat.Hit) {
		if c.StatusIsActive(icd) || s.Rand.Float64() > 0.5 {
			return
		}
		for i := 30; i <= 240; i += 30 {
			s.QueueAttack(ai, 0, i)
		}
		c.AddStatus(icd, cd, true)
	})
	return nil
}
