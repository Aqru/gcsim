package celestialgift

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.CelestialGift, newFlat, "97c26d97f5761065") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("celestialgift-2pc"), Dur: -1, Stat: attributes.ER, Val: 0.2})
	}
	if count < 4 || !c.Ref.IsHexerei {
		return nil
	}
	return func() {
		holder, active, buff := s.Key(set4KeyHolder), s.Key(set4KeyActive), s.Key(set4KeyActiveBuff)
		held := func(e attributes.Element, but *flat.Char) bool {
			for _, x := range s.Chars {
				if x != but && x.StatusIsActive(holder) && x.Base.Element == e {
					return true
				}
			}
			return false
		}
		drop := func() {
			for _, x := range s.Chars {
				x.DeleteStatMod(buff)
			}
		}
		strength, rite := 0.2, s.Ref.Player.GetHexereiCount() >= 2
		if rite {
			strength = 0.4
		}
		ele := c.Base.Element
		own := flat.StatMod{Key: s.Key(set4KeyHolder + "-" + ele.String()), Dur: duration, Hitlag: true, Stat: attributes.EleToDmgP(ele), Val: strength}
		s.OnUse(action.ActionSkill, func() {
			if s.Active() != c.Index {
				return
			}
			c.AddStatus(active, duration, true)
			if held(ele, c) {
				return
			}
			c.AddStatus(holder, duration, true)
			for _, x := range s.Chars {
				x.AddStatMod(own)
			}
			drop()
		})
		// gcsim has one listener for all who wear the set
		heard := flat.Shared(s, set4KeyActive, func() *bool { return new(bool) })
		if !rite || *heard {
			return
		}
		*heard = true
		on := func() float64 {
			for _, x := range s.Chars {
				if x.StatusIsActive(active) {
					return strength
				}
			}
			return 0
		}
		s.OnSwap(func(int, int) {
			drop()
			left := 0
			for _, x := range s.Chars {
				left = max(left, x.StatusDuration(active))
			}
			e := s.ActiveChar().Base.Element
			if left == 0 || held(e, nil) {
				return
			}
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: buff, Dur: left, Hitlag: true, Stat: attributes.EleToDmgP(e), Fn: on})
			}
		})
	}
}
