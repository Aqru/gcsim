package amos

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AmosBow, newFlat, "1b944cfb582be881") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	per, base := 0.06+0.02*r, 0.09+0.03*r
	c.AddAttackMod(s.Key("amos"), -1, false, func(h *flat.Hit) {
		if common.FlatIsNormalOrExtra(h) {
			travel := float64(s.F-h.From) / 60
			h.Stats[attributes.DmgP] += base + per*float64(min(int(travel/0.1), 5))
		}
	})
	return nil
}
