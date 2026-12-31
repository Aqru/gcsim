package redhorn

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RedhornStonethresher, newFlat, "f0e00cda5fce2cd4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("redhorn-stonethrasher-def-boost"), Dur: -1, Stat: attributes.DEFP, Val: .21 + 0.07*r})
	boost := .3 + .1*r
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && common.FlatIsNormalOrExtra(h) {
			add := c.TotalDef() * boost
			h.FlatDmg += add
		}
	})
	return nil
}
