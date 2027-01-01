package hakushin

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.HakushinRing, newFlat, "c890902ff2ae9dc4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	dmg := .075 + float64(c.Refine)*.025
	icd := map[attributes.Element]flat.Key{}
	buff := map[attributes.Element]flat.StatMod{}
	for _, x := range s.Chars {
		e := x.Base.Element
		icd[e] = s.Key(fmt.Sprintf(icdKey, e))
		buff[e] = flat.StatMod{Key: s.Key(fmt.Sprintf(buffKey, e)), Dur: 6 * 60, Hitlag: true, Stat: attributes.EleToDmgP(e), Val: dmg}
	}
	on := func(other attributes.Element, r ...flat.React) {
		s.OnReact(func(h *flat.Hit) {
			if s.Active() != c.Index || h.ActorIndex != c.Index {
				return
			}
			for _, e := range [...]attributes.Element{attributes.Electro, other} {
				k, ok := icd[e]
				if !ok || c.StatusIsActive(k) {
					continue
				}
				for _, x := range s.Chars {
					if x.Base.Element == e {
						x.AddStatMod(buff[e])
					}
				}
				c.AddStatus(k, 60, true)
			}
		}, r...)
	}
	on(attributes.Geo, flat.CrystallizeElectro)
	on(attributes.Anemo, flat.SwirlElectro)
	on(attributes.Hydro, flat.ElectroCharged, flat.LunarCharged)
	on(attributes.Pyro, flat.Overload)
	on(attributes.Cryo, flat.Superconduct, flat.StellarConduct)
	on(attributes.Dendro, flat.Quicken, flat.Aggravate, flat.Hyperbloom)
	return nil
}
