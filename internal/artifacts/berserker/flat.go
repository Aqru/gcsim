package berserker

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Berserker, newFlat, "b40f9f7ddc8de399") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("berserker-2pc"), Dur: -1, Stat: attributes.CR, Val: 0.12})
	}
	if count < 4 {
		return nil
	}
	c.AddStatMod(flat.StatMod{Key: s.Key("berserker-4pc"), Dur: -1, Stat: attributes.CR, Fn: func() float64 {
		if c.HPRatio() > 0.7 {
			return 0
		}
		return 0.24
	}})
	return nil
}
