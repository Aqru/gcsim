package silkenmoonsserenade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.SilkenMoonsSerenade, newFlat, "a947e4bc285fffb6") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	return func() {
		if count >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key(setKey2), Dur: -1, Stat: attributes.ER, Val: 0.2})
		}
		if count < 4 {
			return
		}
		em := 120.0
		switch s.Moonsign() {
		case 0:
			return
		case 1:
			em = 60
		}
		m := flat.StatMod{Key: s.Key(gleamingMoonDevotionEMKey), Dur: 8 * 60, Stat: attributes.EM, Val: em}
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.Element == attributes.Physical || h.Element == attributes.NoElement || h.ActorIndex != c.Index {
				return
			}
			for _, x := range s.Chars {
				x.AddStatMod(m)
			}
		})
		k := s.Key(gleamingMoonDevotionReactKey)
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
