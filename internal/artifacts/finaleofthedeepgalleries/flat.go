package finaleofthedeepgalleries

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.FinaleOfTheDeepGalleries, newFlat, "5b6fd1eaa60e40df") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("deep-galleries-2pc"), Dur: -1, Stat: attributes.CryoP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	normal, burst := s.Key(normalDebuffKey), s.Key(burstDebuffKey)
	c.AddAttackMod(s.Key("deep-galleries-4pc"), -1, false, func(h *flat.Hit) {
		if c.Energy != 0 {
			return
		}
		if h.AttackTag == attacks.AttackTagNormal && !c.StatusIsActive(normal) || h.AttackTag == attacks.AttackTagElementalBurst && !c.StatusIsActive(burst) {
			h.Stats[attributes.DmgP] += 0.6
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			c.AddStatus(burst, 360, true)
		case attacks.AttackTagElementalBurst:
			c.AddStatus(normal, 360, true)
		}
	})
	return nil
}
