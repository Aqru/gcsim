package footprint

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FootprintOfTheRainbow, newFlat, "267d098dc8e6864b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("footprint-def"), Dur: 15 * 60, Hitlag: true, Stat: attributes.DEFP, Val: 0.12 + float64(c.Refine)*0.04}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			c.AddStatMod(m)
		}
	})
	return nil
}
