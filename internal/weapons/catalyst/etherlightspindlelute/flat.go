package etherlightspindlelute

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EtherlightSpindlelute, newFlat, "599f1604e4979564") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatOnUse(s, c, flat.StatMod{Key: s.Key("etherlight"), Dur: 20 * 60, Hitlag: true, Stat: attributes.EM, Val: 75 + 25*float64(c.Refine)}, action.ActionSkill)
	return nil
}
