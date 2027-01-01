package blackmarrowlantern

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BlackmarrowLantern, newFlat, "465f367dee826cb3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	buff := 0.09 + 0.03*float64(c.Refine)
	lunar := buff
	if s.Moonsign() >= 2 {
		lunar *= 2
	}
	c.AddReactBonusMod(s.Key("blackmarrow-lantern"), -1, false, func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagBloom:
			return buff * 4
		case attacks.AttackTagDirectLunarBloom:
			return lunar
		}
		return 0
	})
	return nil
}
