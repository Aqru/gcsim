package prospectorsshovel

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ProspectorsShovel, newFlat, "3a9cd31e93fca5d5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	buff := 0.09 + 0.03*float64(c.Refine)
	lunar := buff
	if s.Moonsign() >= 2 {
		lunar *= 2
	}
	c.AddReactBonusMod(s.Key("prospectors-shovel"), -1, false, func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagECDamage {
			return buff * 4
		}
		if common.FlatLunarCharged(ai.AttackTag) {
			return lunar
		}
		return 0
	})
	return nil
}
