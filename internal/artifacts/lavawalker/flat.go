package lavawalker

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Lavawalker, newFlat, "65de79f651f19c6e") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count < 4 {
		return nil
	}
	c.AddAttackMod(s.Key("lavawalker-4pc"), -1, false, func(h *flat.Hit) {
		if s.AuraContains(attributes.Pyro) {
			h.Stats[attributes.DmgP] += 0.35
		}
	})
	return nil
}
