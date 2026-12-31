package scionoftheblazingsun

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ScionOfTheBlazingSun, newFlat, "3c04396cb812068e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd, mark := float64(c.Refine), s.Key(icdKey), s.Key(debuffKey)
	common.FlatBonus(s, c, "scion", 0.21+0.07*r, func(h *flat.Hit) bool { return common.FlatIsExtra(h) && s.EnemyStatusIsActive(mark) })
	ai := common.FlatProc(s, c, "Sunfire Arrow", 0.45+r*0.15, 3.5)
	ai.StrikeType = attacks.StrikeTypePierce
	landed := func(*flat.Hit) { s.EnemyStatus(mark, 10*60, true) }
	common.FlatOnDamage(s, c, common.FlatIsExtra, func(*flat.Hit) {
		if !c.StatusIsActive(icd) {
			s.QueueAttack(ai, 0.25*60, 0.25*60, landed)
			c.AddStatus(icd, 10*60, true)
		}
	})
	return nil
}
