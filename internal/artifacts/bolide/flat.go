package bolide

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.RetracingBolide, newFlat, "5fad3b28276324ed") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		s.AddShieldBonusMod(s.Key("bolide-2pc"), -1, func() float64 { return 0.35 })
	}
	if count < 4 {
		return nil
	}
	c.AddAttackMod(s.Key("bolide-4pc"), -1, false, func(h *flat.Hit) {
		if (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && s.IsShielded(c.Index) {
			h.Stats[attributes.DmgP] += 0.4
		}
	})
	return nil
}
