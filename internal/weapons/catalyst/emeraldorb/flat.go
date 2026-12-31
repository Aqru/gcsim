package emeraldorb

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EmeraldOrb, newFlat, "21ac99a6a924c687") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	atk := flat.StatMod{Key: s.Key("emeraldorb"), Dur: 720, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + float64(c.Refine)*0.05}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			c.AddStatMod(atk)
		}
	}, flat.Vaporize, flat.ElectroCharged, flat.Freeze, flat.SwirlHydro, flat.Bloom, flat.LunarCharged, flat.LunarBloom)
	return nil
}
