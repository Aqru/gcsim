package disenchantmentindeepshadow

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.DisenchantmentInDeepShadow, newFlat, "211880bf3ea862c0") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("disenchantment-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	c.AddReactBonusMod(s.Key("disenchantment-4pc-dmg"), -1, false, func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagSuperconductDamage:
			return 0.8
		case attacks.AttackTagDirectStellarConduct:
			return 0.4
		}
		return 0
	})
	cr := func(h *flat.Hit) {
		if s.Superconducted() {
			h.Stats[attributes.CR] += 0.16
		}
	}
	c.AddAttackMod(s.Key("disenchantment-4pc-cr"), -1, false, cr)
	s.OnContribution(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			cr(h)
		}
	})
	return nil
}
