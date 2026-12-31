package darkironsword

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DarkIronSword, newFlat, "1f942931a2e31979") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	atk := flat.StatMod{Key: s.Key("darkironsword"), Dur: 720, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + float64(c.Refine)*0.05}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			c.AddStatMod(atk)
		}
	}, flat.Overload, flat.Superconduct, flat.StellarConduct, flat.ElectroCharged, flat.LunarCharged, flat.Quicken, flat.Aggravate, flat.Hyperbloom, flat.SwirlElectro)
	return nil
}
