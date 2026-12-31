package skyrider

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SkyriderGreatsword, newFlat, "4524da4b5a91677b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatStacks(s, c, "skyrider", "skyrider-icd", 30, 360, 4, 0.05+float64(c.Refine)*0.01, common.FlatIsNormalOrExtra, attributes.ATKP)
	return nil
}
