package emblem

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.EmblemOfSeveredFate, newFlat, "aaf56adb8b380821") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("emblem-2pc"), Dur: -1, Stat: attributes.ER, Val: 0.20})
	}
	if count >= 4 {
		c.AddAttackMod(s.Key("emblem-4pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalBurst {
				h.Stats[attributes.DmgP] += min(0.25*c.NonExtraStat(attributes.ER), 0.75)
			}
		})
	}
	return nil
}
