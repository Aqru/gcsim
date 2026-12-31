package homa

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.StaffOfHoma, newFlat, "9650c2965c00dac8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("homa-hp"), Dur: -1, Stat: attributes.HPP, Val: 0.15 + r*0.05})
	atk, low := 0.006+r*0.002, 0.008+r*0.002
	c.AddStatMod(flat.StatMod{Key: s.Key("homa-atk-buff"), Dur: -1, Stat: attributes.ATK, Extra: true, Fn: func() float64 {
		per := atk
		if c.HPRatio() <= 0.5 {
			per += low
		}
		return per * c.MaxHP()
	}})
	return nil
}
