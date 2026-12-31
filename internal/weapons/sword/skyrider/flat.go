package skyrider

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkyriderSword, newFlat, "6c8db968791b3530") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: s.Key("skyrider"), Dur: 900, Hitlag: true, Stat: attributes.ATKP, Val: 0.09 + 0.03*float64(c.Refine)}, action.ActionBurst)
	return nil
}
