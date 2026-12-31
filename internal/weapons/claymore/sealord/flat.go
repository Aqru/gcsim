package sealord

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LuxuriousSeaLord, newFlat, "e568e9c5472f32f4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("sealord-icd")
	common.FlatBonus(s, c, "luxurious-sea-lord", .09+r*0.03, common.FlatIsBurst)
	ai := common.FlatProc(s, c, "Luxurious Sea-Lord Proc", .75+r*0.25, 3)
	common.FlatOnDamage(s, c, common.FlatIsBurst, func(*flat.Hit) {
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 900, true)
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
