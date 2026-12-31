package coolsteel

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CoolSteel, newFlat, "6b61bef2833a8597") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	v := 0.09 + float64(c.Refine)*0.03
	c.AddAttackMod(s.Key("coolsteel"), -1, false, func(h *flat.Hit) {
		if s.AuraContains(attributes.Hydro, attributes.Cryo) {
			h.Stats[attributes.DmgP] += v
		}
	})
	return nil
}
