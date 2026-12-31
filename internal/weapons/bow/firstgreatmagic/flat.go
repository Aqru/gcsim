package firstgreatmagic

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheFirstGreatMagic, newFlat, "7d40e4c78dcf6182") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	val := 0.12 + float64(c.Refine)*0.04
	common.FlatBonus(s, c, "thefirstgreatmagic-dmg%", val, common.FlatIsExtra)
	return func() {
		same := 0
		for _, x := range s.Chars {
			if x.Base.Element == c.Base.Element {
				same++
			}
		}
		c.AddStatMod(flat.StatMod{Key: s.Key("thefirstgreatmagic-atk"), Dur: -1, Stat: attributes.ATKP, Val: val * float64(min(same, 3))})
	}
}
