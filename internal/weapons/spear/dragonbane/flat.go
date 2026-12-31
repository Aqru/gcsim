package dragonbane

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DragonsBane, newFlat, "0adf1bad62f58115") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	dmg := 0.16 + float64(c.Refine)*0.04
	c.AddAttackMod(s.Key("dragonbane"), -1, false, func(h *flat.Hit) {
		if s.AuraContains(attributes.Hydro, attributes.Pyro) {
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
