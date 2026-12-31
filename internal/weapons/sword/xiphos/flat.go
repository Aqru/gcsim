package xiphos

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.XiphosMoonlight, newFlat, "7f3a4b40f15d6f4a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return common.FlatEMTo(s, c, "xiphos", attributes.ER, 0.00027+float64(c.Refine)*0.00009)
}
