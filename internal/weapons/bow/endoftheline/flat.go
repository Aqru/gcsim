package endoftheline

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EndOfTheLine, newFlat, "16d5b5acb1f1fc0d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	effect, wait, icd := s.Key("endoftheline-effect"), s.Key("endoftheline-effect-icd"), s.Key("endoftheline-dmg-icd")
	n, ai := flat.Keep(s, new(int)), common.FlatProc(s, c, "End of the Line Proc", 0.60+float64(c.Refine)*0.20, 2.5)
	common.FlatOnUse(s, c, action.ActionSkill, func() {
		if c.StatusIsActive(wait) {
			return
		}
		c.AddStatus(effect, 15*60, true)
		c.AddStatus(wait, 12*60, true)
		c.DeleteStatus(icd)
		*n = 0
	})
	common.FlatOnDamage(s, c, nil, func(*flat.Hit) {
		if !c.StatusIsActive(effect) || c.StatusIsActive(icd) {
			return
		}
		s.QueueAttack(ai, 0, 1)
		*n++
		if *n == 3 {
			c.DeleteStatus(effect)
		} else {
			c.AddStatus(icd, 2*60, true)
		}
	})
	return nil
}
