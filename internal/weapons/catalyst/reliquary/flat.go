package reliquary

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The other half starts with a lunar bloom, and a team that has it is refused.
func init() { flat.RegisterWeapon(keys.ReliquaryOfTruth, newFlat, "048d28f48d204308") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("reliquary-cr"), Dur: -1, Stat: attributes.CR, Val: 0.06 + 0.02*r})
	common.FlatOnUse(s, c, flat.StatMod{Key: s.Key(secretOfLiesKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 60 + 20*r}, action.ActionSkill)
	return nil
}
