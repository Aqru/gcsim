package braveheart

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.BraveHeart, newFlat, "cc620ca7257d4762") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("braveheart-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count >= 4 && s.ToDeath() {
		c.AddAttackMod(s.Key("braveheart-4pc"), -1, false, func(h *flat.Hit) {
			if s.EnemyHPRatio() > 0.5 {
				h.Stats[attributes.DmgP] += 0.30
			}
		})
	}
	return nil
}
