package nightoftheskysunveiling

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.NightOfTheSkysUnveiling, newFlat, "b5ea40295faa2d8a") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	return func() {
		if count >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key(setKey2), Dur: -1, Stat: attributes.EM, Val: 80})
		}
		if count < 4 {
			return
		}
		m := flat.StatMod{Key: s.Key(gleamingMoonIntentCRKey), Dur: 4 * 60, Stat: attributes.CR, Val: 0.15 * float64(min(s.Moonsign(), 2))}
		s.OnReact(func(*flat.Hit) {
			if s.Active() == c.Index {
				c.AddStatMod(m)
			}
		}, flat.LunarCharged, flat.LunarBloom, flat.LunarCrystallize)
		k := s.Key(gleamingMoonIntentReactKey)
		for _, x := range s.Chars {
			x.AddReactBonusMod(k, -1, false, func(ai *flat.Info) float64 {
				if ai.AttackTag.IsLunar() {
					for _, y := range s.Chars {
						if y.StatModIsActive(m.Key) {
							return 0.1
						}
					}
				}
				return 0
			})
		}
	}
}
