package wanderer

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.WanderersTroupe, newFlat, "051fc31adb8f0e1a") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("wt-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
	}
	if count < 4 || c.Class != info.WeaponClassCatalyst && c.Class != info.WeaponClassBow {
		return nil
	}
	return func() {
		c.AddAttackMod(s.Key("wt-4pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagExtra {
				h.Stats[attributes.DmgP] += 0.35
			}
		})
	}
}
