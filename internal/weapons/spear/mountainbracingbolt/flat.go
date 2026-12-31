package mountainbracingbolt

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MountainBracingBolt, newFlat, "41250f1f3e54030d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	val, k := 0.09+float64(c.Refine)*0.03, s.Key(otherBuffKey)
	common.FlatBonus(s, c, baseBuffKey, val, common.FlatIsSkill)
	bonus := common.FlatAdd(attributes.DmgP, val, common.FlatIsSkill)
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index {
			c.AddAttackMod(k, 8*60, true, bonus)
		}
	})
	return nil
}
