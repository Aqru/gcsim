package prototype

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrototypeArchaic, newFlat, "6985804371c53571") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, ai := s.Key("prototype-archaic-icd"), common.FlatProc(s, c, "Prototype Archaic Proc", 1.8+float64(c.Refine)*0.6, 3)
	common.FlatOnDamage(s, c, common.FlatIsNormalOrExtra, func(*flat.Hit) {
		if !c.StatusIsActive(icd) && s.Rand.Float64() < 0.5 {
			c.AddStatus(icd, 15*60, true)
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
