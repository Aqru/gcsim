package rainslasher

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Rainslasher, newFlat, "cfe9b9845249b7ae") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBonus(s, c, "rainslasher", 0.16+float64(c.Refine)*0.04, func(*flat.Hit) bool { return s.AuraContains(attributes.Hydro, attributes.Electro) })
	return nil
}
