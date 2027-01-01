package talkingstick

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TalkingStick, newFlat, "3346d972b7155af4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	atk := s.StatMods("talkingstick-atk", buffDur, true, []attributes.Stat{attributes.ATKP}, func(int) float64 { return 0.12 + 0.04*r })
	ele := s.StatMods("talkingstick-ele", buffDur, true, common.AllElements, func(int) float64 { return 0.09 + 0.03*r })
	buff := func(give func(*flat.Char), auras ...attributes.Element) func() {
		wait := flat.Keep(s, new(bool))
		var check func()
		again := flat.Fn(func(int) {
			*wait = false
			check()
		})
		check = func() {
			if *wait || s.Active() != c.Index {
				return
			}
			for _, e := range auras {
				if s.Wears(e) {
					*wait = true
					c.QueueTask(again, 0, buffCD)
					give(c)
					return
				}
			}
		}
		return check
	}
	pyro, rest := buff(atk, attributes.Pyro), buff(ele, attributes.Hydro, attributes.Cryo, attributes.Electro, attributes.Dendro)
	checks := func() {
		pyro()
		rest()
	}
	s.OnSelfInfusion(checks)
	s.OnSwap(func(int, int) { checks() })
	return nil
}
