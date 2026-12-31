package prospectorsshovel

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ProspectorsShovel, newFlat, "fcd9dc322ffc338e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	buff := 0.09 + 0.03*float64(c.Refine)
	// it raises Lunar-Charged too, which no accepted team has
	c.AddReactBonusMod(s.Key("prospectors-shovel"), -1, false, func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagECDamage {
			return buff * 4
		}
		return 0
	})
	return nil
}
