package tidalshadow

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TidalShadow, newFlat, "07974d7e50745b60") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("tidal-shadow-atk-boost"), Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.18 + float64(c.Refine)*0.06}
	s.OnHeal(func(h flat.Healed) {
		if h.Target == c.Index {
			c.AddStatMod(m)
		}
	})
	return nil
}
