package gambler

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Gambler, newFlat, "e0b085bc4cda2eb0") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	// the effect of four needs a killed enemy, and here nobody dies
	if count >= 2 {
		c.AddAttackMod(s.Key("gambler-2pc"), -1, false, func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold:
				h.Stats[attributes.DmgP] += 0.2
			}
		})
	}
	return nil
}
