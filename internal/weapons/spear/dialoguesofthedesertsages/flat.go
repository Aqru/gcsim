package dialoguesofthedesertsages

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DialoguesOfTheDesertSages, newFlat, "686a118c6b14f2af") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	k, energy := s.Key(icdKey), 6+float64(c.Refine)*2
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index || c.StatusIsActive(k) {
			return
		}
		c.AddStatus(k, icd, true)
		c.AddEnergy(energy)
	})
	return nil
}
