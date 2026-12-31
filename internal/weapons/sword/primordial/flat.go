package primordial

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrimordialJadeCutter, newFlat, "c6a241f96e445552") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	hp := 0.009 + r*0.003
	c.AddStatMod(flat.StatMod{Key: s.Key("jadecutter-hp"), Dur: -1, Stat: attributes.HPP, Val: 0.15 + r*0.05})
	c.AddStatMod(flat.StatMod{Key: s.Key("jadecutter-atk-buff"), Dur: -1, Stat: attributes.ATK, Extra: true, Fn: func() float64 { return hp * c.MaxHP() }})
	return nil
}
