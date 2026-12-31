package blackmarrowlantern

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// It raises lunar bloom too, which no accepted team has.
func init() { flat.RegisterWeapon(keys.BlackmarrowLantern, newFlat, "465f367dee826cb3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	bloom := (0.09 + 0.03*float64(c.Refine)) * 4
	c.AddReactBonusMod(s.Key("blackmarrow-lantern"), -1, false, func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagBloom {
			return bloom
		}
		return 0
	})
	return nil
}
