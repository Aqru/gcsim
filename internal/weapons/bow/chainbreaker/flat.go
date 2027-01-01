package chainbreaker

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ChainBreaker, newFlat, "98fd583816617781") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return func() {
		n, r := 0.0, float64(c.Refine)
		for _, x := range s.Chars {
			if x.Base.Element != c.Base.Element || x.Ref.CharZone == info.ZoneNatlan {
				n++
			}
		}
		c.AddStatMod(flat.StatMod{Key: s.Key("chain-breaker-atk"), Dur: -1, Stat: attributes.ATKP, Val: (0.036 + r*0.012) * n})
		if n >= 3 {
			c.AddStatMod(flat.StatMod{Key: s.Key("chain-breaker-em"), Dur: -1, Stat: attributes.EM, Val: 18 + r*6})
		}
	}
}
