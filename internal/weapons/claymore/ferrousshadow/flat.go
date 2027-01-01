package ferrousshadow

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FerrousShadow, newFlat, "9050824b974cab3a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	low := 0.65 + r*0.05
	common.FlatBonus(s, c, "ferrousshadow", 0.25+r*0.05, func(h *flat.Hit) bool { return common.FlatIsExtra(h) && c.HPRatio() <= low })
	return nil
}
