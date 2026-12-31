package moonweaversdawn

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MoonweaversDawn, newFlat, "dc02f40a4a4ed7b9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	dmg := 0.15 + 0.05*r
	if c.EnergyMax <= 40 {
		dmg += 0.21 + 0.07*r
	} else if c.EnergyMax <= 60 {
		dmg += 0.12 + 0.04*r
	}
	c.AddAttackMod(s.Key("moonweavers-dawn"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalBurst {
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
