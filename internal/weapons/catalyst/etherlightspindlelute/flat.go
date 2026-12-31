package etherlightspindlelute

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EtherlightSpindlelute, newFlat, "16801191059e65dc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: s.Key("etherlight"), Dur: 20 * 60, Hitlag: true, Stat: attributes.EM, Val: 75 + 25*float64(c.Refine)}, action.ActionSkill)
	return nil
}
