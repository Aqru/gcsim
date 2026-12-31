package ibispiercer

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.IbisPiercer, newFlat, "e34a6b3d751ac819") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatStacks(s, c, "ibispiercer-stacks", "ibispiercer-icd", 0.5*60, 6*60, 2, 30+float64(c.Refine)*10, common.FlatIsExtra, attributes.EM)
	return nil
}
