package rust

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Rust, newFlat, "d925ceaf8f0282f3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBonus(s, c, "rust", .3+float64(c.Refine)*0.1, common.FlatIsNormal)
	common.FlatBonus(s, c, "rust-charged", -0.1, common.FlatIsExtra)
	return nil
}
