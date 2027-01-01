package nightweavers

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.NightweaversLookingGlass, newFlat, "7b4f74e74fada536") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	em := flat.StatMod{Key: s.Key(prayerKey), Dur: 4.5 * 60, Hitlag: true, Stat: attributes.EM, Val: 45 + float64(c.Refine)*15}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold) &&
			(h.Element == attributes.Hydro || h.Element == attributes.Dendro) {
			c.AddStatMod(em)
		}
	})
	moon := em
	moon.Key, moon.Dur = s.Key(newMoonKey), 10*60
	s.OnReact(func(*flat.Hit) { c.AddStatMod(moon) }, flat.LunarBloom)
	return func() {
		k := s.Key("nightweavers")
		for _, x := range s.Chars {
			x.AddReactBonusMod(k, -1, false, func(ai *flat.Info) float64 {
				var times float64
				switch ai.AttackTag {
				case attacks.AttackTagBloom, attacks.AttackTagBountifulCore:
					times = 3
				case attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
					times = 2
				case attacks.AttackTagDirectLunarBloom:
					times = 1
				default:
					return 0
				}
				buff := 0.0
				for _, h := range s.Chars {
					if h.StatModIsActive(em.Key) && h.StatModIsActive(moon.Key) {
						buff = max(buff, 0.3+float64(h.Refine)*0.1)
					}
				}
				return buff * times
			})
		}
	}
}
