package scarletproof

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ScarletProof, newFlat, "0bf5e691f9008e28") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("scarletproof-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	cr := flat.StatMod{Key: s.Key(crKey), Dur: 10 * 60, Hitlag: true, Stat: attributes.CR, Val: 0.16}
	dmg := s.Key(dmgKey)
	bonus := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagReactionStellarSwirl || ai.AttackTag == attacks.AttackTagDirectStellarSwirl {
			return 0.40
		}
		return 0
	}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			c.AddStatMod(cr)
			c.AddReactBonusMod(dmg, 10*60, true, bonus)
		}
	}, flat.StellarSwirl)
	return nil
}
