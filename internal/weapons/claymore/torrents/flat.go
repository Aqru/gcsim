package torrents

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TorrentsOfSpring, newFlat, "a46a3ed522444c2d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	atk, bonus := 0.12+0.04*r, 0.15+0.05*r
	measure, enhanced := s.Key(measureKey), s.Key(enhancedKey)
	owner := flat.Shared(s, ownerKey, func() *int { return new(int) })
	c.AddStatMod(flat.StatMod{Key: s.Key("torrents-atk"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
		if c.StatusIsActive(measure) && c.StatusIsActive(enhanced) {
			return 2 * atk
		}
		return atk
	}})
	enhance := func() {
		if c.StatusIsActive(measure) {
			if !c.StatusIsActive(enhanced) {
				*owner = c.Index
			}
			c.AddStatus(enhanced, c.StatusDuration(measure), true)
		}
	}
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		if h.Element == attributes.Electro {
			c.AddStatus(measure, measureDur, true)
			*owner = c.Index
			if c.StatusIsActive(enhanced) {
				enhance()
			}
		}
		if h.AttackTag == attacks.AttackTagDirectStellarConduct {
			enhance()
		}
	})
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			enhance()
		}
	}, flat.StellarConduct)
	return func() {
		k := s.Key("torrents-" + c.Base.Key.String() + "-bonus")
		for i, x := range s.Chars {
			x.AddReactBonusMod(k, -1, false, func(ai *flat.Info) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct || s.Active() != i || !c.StatusIsActive(measure) || *owner != c.Index {
					return 0
				}
				if c.StatusIsActive(enhanced) {
					return 2 * bonus
				}
				return bonus
			})
		}
	}
}
