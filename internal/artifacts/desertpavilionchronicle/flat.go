package desertpavilionchronicle

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.DesertPavilionChronicle, newFlat, "a4226e0e1fb1e924") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("desert-2pc"), Dur: -1, Stat: attributes.AnemoP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	dmg := s.Key("desert-4pc-dmg")
	spd := flat.StatMod{Key: s.Key("desert-4pc-spd"), Dur: 15 * 60, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return 0.1
		}
		return 0
	}}
	on := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += 0.4
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagExtra {
			c.AddStatMod(spd)
			c.AddAttackMod(dmg, 15*60, true, on)
		}
	})
	return nil
}
