package earthshaker

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EarthShaker, newFlat, "81b61319c77dc8d9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	buff, amt := s.Key("earth-shaker"), 0.12+float64(c.Refine)*0.04
	dmg := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.DmgP] += amt
		}
	}
	s.OnReact(func(*flat.Hit) { c.AddAttackMod(buff, 480, true, dmg) },
		flat.Overload, flat.Vaporize, flat.Melt, flat.SwirlPyro, flat.CrystallizePyro, flat.Burning, flat.Burgeon)
	return nil
}
