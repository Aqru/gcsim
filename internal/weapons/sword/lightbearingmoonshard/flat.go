package lightbearingmoonshard

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The rest is for lunar crystallize, and a team that has it is refused.
func init() { flat.RegisterWeapon(keys.LightbearingMoonshard, newFlat, "2ac33c34a9df5174") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.AddStatMod(flat.StatMod{Key: s.Key("lightbearing-moonshard-def"), Dur: -1, Stat: attributes.DEFP, Val: 0.15 + 0.05*float64(c.Refine)})
	return nil
}
