package wintersheavyheart

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WintersHeavyHeart, newFlat, "4db8757cbb9f2949") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return func() {
		r := float64(c.Refine)
		cryo, electro := 0, 0
		for _, x := range s.Chars {
			switch x.Base.Element {
			case attributes.Cryo:
				cryo++
			case attributes.Electro:
				electro++
			}
		}
		cryo = min(cryo, 4)
		electro = min(electro, 4-cryo)
		em, atk := (18+6*r)*float64(cryo), (0.036+0.012*r)*float64(electro)
		radianceEM, dmg := (15+5*r)*float64(cryo+electro), (0.045+0.015*r)*float64(cryo+electro)
		radiance := func() bool { return c.StatusIsActive(s.PolestarField()) || c.StatusIsActive(s.RadianceSwirl()) }
		s.StatModsFn("wintersheavyheart", -1, false, []attributes.Stat{attributes.EM, attributes.ATKP}, func(i int) float64 {
			if radiance() {
				return [...]float64{radianceEM, 0}[i]
			}
			return [...]float64{em, atk}[i]
		})(c)
		c.AddReactBonusMod(s.Key("wintersheavyheart-react"), -1, false, func(ai *flat.Info) float64 {
			if radiance() && ai.AttackTag.IsStellar() {
				return dmg
			}
			return 0
		})
	}
}
