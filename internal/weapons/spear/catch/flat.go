package catch

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheCatch, newFlat, "5b539239461780e5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddAttackMod(s.Key("the-catch"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalBurst {
			h.Stats[attributes.DmgP] += 0.12 + 0.04*r
			h.Stats[attributes.CR] += 0.045 + 0.015*r
		}
	})
	return nil
}
