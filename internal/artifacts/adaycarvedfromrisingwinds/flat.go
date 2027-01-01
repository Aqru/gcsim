package adaycarvedfromrisingwinds

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ADayCarvedFromRisingWinds, newFlat, "27046b1043244923") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("a-day-carved-from-rising-winds-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	atk := flat.StatMod{Key: s.Key("blessing-of-pastoral-winds"), Dur: 6 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.25}
	cr := flat.StatMod{Key: s.Key("resolve-of-pastoral-winds"), Dur: 6 * 60, Hitlag: true, Stat: attributes.CR, Val: 0.2}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
		default:
			return
		}
		c.AddStatMod(atk)
		if c.Ref.IsHexerei {
			c.AddStatMod(cr)
		}
	})
	return nil
}
