package frostbreath

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Frostbreath, newFlat, "76329ca9016b6587") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return func() {
		m := flat.StatMod{Key: s.Key(buffKey), Dur: 15 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + float64(c.Refine)*0.05}
		energy := 4.5 + float64(c.Refine)*1.5
		icd, energyICD := s.Key(buffICDKey), s.Key(energyICDKey)
		react := func(h *flat.Hit) {
			if c.StatusIsActive(icd) || h.ActorIndex != c.Index {
				return
			}
			c.AddStatus(icd, 16*60, true)
			c.AddStatMod(m)
			for _, x := range s.Chars {
				if x != c && !x.StatusIsActive(energyICD) {
					x.AddStatus(energyICD, 0.3*60, true)
					x.AddEnergy(energy)
				}
			}
		}
		s.OnReact(react, flat.Melt, flat.Freeze, flat.Shatter, flat.Superconduct, flat.SwirlCryo, flat.SwirlHydro, flat.CrystallizeCryo,
			flat.CrystallizeHydro, flat.Vaporize, flat.ElectroCharged, flat.Bloom, flat.StellarConduct, flat.StellarSwirl,
			flat.LunarCharged, flat.LunarBloom, flat.OtherBloom, flat.OtherLunarBloom, flat.LunarCrystallize)
		s.OnReact(func(h *flat.Hit) {
			if e := s.OtherSwirled(); e == attributes.Hydro || e == attributes.Cryo {
				react(h)
			}
		}, flat.OtherSwirl)
	}
}
