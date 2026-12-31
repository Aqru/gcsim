package whitetassel

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WhiteTassel, newFlat, "a14a38188fad1481") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	dmg := 0.18 + 0.06*float64(c.Refine)
	c.AddAttackMod(s.Key("whitetassel"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
