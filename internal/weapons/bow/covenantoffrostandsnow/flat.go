package covenantoffrostandsnow

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CovenantOfFrostAndSnow, newFlat, "e84fa60972bb3ce0") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("covenant-of-frost-and-snow-em"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 90 + float64(c.Refine)*30}
	common.FlatOnUse(s, c, action.ActionSkill, func() { c.AddStatMod(m) })
	return nil
}
