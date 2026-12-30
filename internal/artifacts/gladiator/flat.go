package gladiator

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.GladiatorsFinale, newFlat, "0a118469c8809f7d") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("glad-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	return func() {
		if count < 4 || c.Class != info.WeaponClassSpear && c.Class != info.WeaponClassSword && c.Class != info.WeaponClassClaymore {
			return
		}
		c.AddAttackMod(s.Key("glad-4pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal {
				h.Stats[attributes.DmgP] += 0.35
			}
		})
	}
}
