package deepwood

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.DeepwoodMemories, newFlat, "e4eb69d6715b767b") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("dm-2pc"), Dur: -1, Stat: attributes.DendroP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	k := s.Key("dm-4pc")
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			s.AddResistMod(k, 8*60, attributes.Dendro, -0.3)
		}
	})
	return nil
}
