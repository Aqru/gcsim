package slingshot

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Slingshot, newFlat, "a09a42d11de894bb") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	near := .3 + float64(c.Refine)*0.06
	c.AddAttackMod(s.Key("slingshot"), -1, false, func(h *flat.Hit) {
		switch {
		case !common.FlatIsNormalOrExtra(h):
		case c.Base.Key == keys.Tartaglia && h.StrikeType != attacks.StrikeTypePierce:
		case c.Base.Key == keys.Chasca && h.ExtraTag == attacks.AttackTagNightsoul:
		case s.F-h.From > 18:
			h.Stats[attributes.DmgP] += -0.10
		default:
			h.Stats[attributes.DmgP] += near
		}
	})
	return nil
}
