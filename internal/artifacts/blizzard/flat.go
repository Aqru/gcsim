package blizzard

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.BlizzardStrayer, newFlat, "748087bdc6ab5386") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("bs-2pc"), Dur: -1, Stat: attributes.CryoP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	cr := func(h *flat.Hit) {
		if s.AuraContains(attributes.Frozen) {
			h.Stats[attributes.CR] += 0.4
		} else if s.AuraContains(attributes.Cryo) {
			h.Stats[attributes.CR] += 0.2
		}
	}
	c.AddAttackMod(s.Key("bs-4pc"), -1, false, cr)
	s.OnContribution(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			cr(h)
		}
	})
	return nil
}
