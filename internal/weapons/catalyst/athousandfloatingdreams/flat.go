package athousandfloatingdreams

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AThousandFloatingDreams, newFlat, "fc674ad7416a2820") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	same, other := 0, 0
	for _, x := range s.Chars {
		switch {
		case x == c:
		case x.Base.Element == c.Base.Element:
			same++
		default:
			other++
		}
	}
	c.AddStatMod(flat.StatMod{Key: s.Key("a-thousand-floating-dreams"), Dur: -1, Stat: attributes.EM, Val: (24 + r*8) * float64(same)})
	c.AddStatMod(flat.StatMod{Key: s.Key("a-thousand-floating-dreams-dmg"), Dur: -1, Stat: attributes.EleToDmgP(c.Base.Element), Val: (0.06 + r*0.04) * float64(other)})
	return func() {
		party := flat.StatMod{Key: s.Key("a-thousand-floating-dreams-party-" + c.Base.Key.String()), Dur: -1, Stat: attributes.EM, Val: 38 + r*2}
		for _, x := range s.Chars {
			if x != c {
				x.AddStatMod(party)
			}
		}
	}
}
