package engulfing

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EngulfingLightning, newFlat, "f7ce488cfc4faa48") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	atk, most := .21+.07*r, 0.7+0.1*r
	c.AddStatMod(flat.StatMod{Key: s.Key("engulfing-lightning"), Dur: -1, Stat: attributes.ATKP, Extra: true, Fn: func() float64 {
		return min(atk*max(c.NonExtraStat(attributes.ER)-1, 0), most)
	}})
	m := flat.StatMod{Key: s.Key("engulfing-er"), Dur: 720, Hitlag: true, Stat: attributes.ER, Val: .25 + .05*r}
	common.FlatOnUse(s, c, action.ActionBurst, func() { c.AddStatMod(m) })
	return nil
}
