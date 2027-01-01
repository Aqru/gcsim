package balladofthefjords

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BalladOfTheFjords, newFlat, "5b4e48cdd349c476") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	seen := map[attributes.Element]bool{}
	for _, x := range s.Ref.Player.Chars() {
		seen[x.Base.Element] = true
	}
	if len(seen) < 3 {
		return nil
	}
	return func() {
		c.AddStatMod(flat.StatMod{Key: s.Key("balladofthefjords"), Dur: -1, Stat: attributes.EM, Val: 90 + 30*float64(c.Refine)})
	}
}
