package festering

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FesteringDesire, newFlat, "d7e2561663f06e96") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	cr, dmg := .045+.015*r, .12+0.04*r
	c.AddAttackMod(s.Key("festering"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.CR] += cr
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
