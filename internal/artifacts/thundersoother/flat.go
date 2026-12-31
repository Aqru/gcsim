package thundersoother

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Thundersoother, newFlat, "f6770a4023ef678e") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count < 4 {
		return nil
	}
	c.AddAttackMod(s.Key("ts-4pc"), -1, false, func(h *flat.Hit) {
		if s.AuraContains(attributes.Electro) {
			h.Stats[attributes.DmgP] += 0.35
		}
	})
	return nil
}
