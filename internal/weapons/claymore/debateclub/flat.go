package debateclub

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DebateClub, newFlat, "1a1c25516734e3b8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	effect, icd := s.Key("debate-club-effect"), s.Key("debate-club-icd")
	common.FlatOnUse(s, c, action.ActionSkill, func() {
		c.DeleteStatus(icd)
		c.AddStatus(effect, 900, true)
	})
	ai := common.FlatProc(s, c, "Debate Club Proc", 0.45+float64(c.Refine)*0.15, 3)
	common.FlatOnDamage(s, c, common.FlatIsNormalOrExtra, func(*flat.Hit) {
		if c.StatusIsActive(effect) && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 180, true)
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
