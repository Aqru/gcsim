package astralvulturescrimsonplumage

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AstralVulturesCrimsonPlumage, newFlat, "f3adcb6a060068d7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	m := flat.StatMod{Key: s.Key("astralvulturescrimsonplumage-atkp"), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.06*r + 0.18}
	common.FlatOnReact(s, c, func() {
		if s.Active() == c.Index {
			c.AddStatMod(m)
		}
	}, flat.SwirlHydro, flat.SwirlCryo, flat.SwirlElectro, flat.SwirlPyro, flat.OtherSwirl, flat.StellarSwirl)
	return func() {
		others := 0
		for _, x := range s.Chars {
			if x.Base.Element != c.Base.Element {
				others++
			}
		}
		if others == 0 {
			return
		}
		dmg := 0.025*r + 0.075
		if others >= 2 {
			dmg *= 2.4
		}
		c.AddAttackMod(s.Key("astralvulturescrimsonplumage-dmg"), -1, false, func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagExtra:
				h.Stats[attributes.DmgP] += dmg * 2
			case attacks.AttackTagElementalBurst:
				h.Stats[attributes.DmgP] += dmg
			}
		})
	}
}
