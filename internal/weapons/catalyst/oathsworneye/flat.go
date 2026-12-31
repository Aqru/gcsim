package oathsworneye

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.OathswornEye, newFlat, "7e872a83a0348cbc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: s.Key("oathsworn"), Dur: 10 * 60, Hitlag: true, Stat: attributes.ER, Val: 0.18 + 0.06*float64(c.Refine)}, action.ActionSkill)
	return nil
}
