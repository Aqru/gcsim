package sharpshooter

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SharpshootersOath, newFlat, "dcc471a3f4fe99d5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatBonus(s, c, "sharpshooter", 0.18+float64(c.Refine)*0.06, func(h *flat.Hit) bool { return h.HitWeakPoint })
	return nil
}
