package nightoftheskysunveiling

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.NightOfTheSkysUnveiling, newFlat, "be01f390e7a73587") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	return func() {
		if count >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key(setKey2), Dur: -1, Stat: attributes.EM, Val: 80})
		}
		// 4 pieces need a lunar reaction, which no accepted team has
	}
}
