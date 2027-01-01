package tenacity

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.TenacityOfTheMillelith, newFlat, "66a5636ae1eff613") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("tom-2pc"), Dur: -1, Stat: attributes.HPP, Val: 0.20})
	}
	if count < 4 {
		return nil
	}
	icd := s.Key("tom-4pc-icd")
	m := flat.StatMod{Key: s.Key("tom-4pc"), Dur: 180, Hitlag: true, Stat: attributes.ATKP, Val: 0.2}
	shield := func() float64 { return 0.30 }
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 30, true)
		for _, x := range s.Chars {
			x.AddStatMod(m)
		}
		s.AddShieldBonusMod(m.Key, 180, shield)
	})
	return nil
}
