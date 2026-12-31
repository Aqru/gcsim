package whiteblind

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Whiteblind, newFlat, "64857f5d2fc361b5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatStacks(s, c, "whiteblind", "whiteblind-icd", 30, 360, 4, 0.045+float64(c.Refine)*0.015, common.FlatIsNormalOrExtra, attributes.ATKP, attributes.DEFP)
	return nil
}
