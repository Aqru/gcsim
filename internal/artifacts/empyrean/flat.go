package empyrean

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.EmpyreanSojourn, newFlat, "e20d7b0e9b9e7dd3") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("empyrean-2pc"), Dur: -1, Stat: attributes.ER, Val: 0.20})
	}
	if count < 4 {
		return nil
	}
	c.AddAttackMod(s.Key("empyrean-4pc"), -1, false, func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += 0.25
		}
	})
	return nil
}
