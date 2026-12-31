package hamayumi

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Hamayumi, newFlat, "2046a55471884443") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	normal, charged := .12+.04*r, .09+.03*r
	c.AddAttackMod(s.Key("hamayumi"), -1, false, func(h *flat.Hit) {
		val := normal
		if common.FlatIsExtra(h) {
			val = charged
		} else if !common.FlatIsNormal(h) {
			return
		}
		if c.Energy == c.EnergyMax {
			val *= 2
		}
		h.Stats[attributes.DmgP] += val
	})
	return nil
}
