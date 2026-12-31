package paleflame

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.PaleFlame, newFlat, "50f9efb55f8dbd4a") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("pf-2pc"), Dur: -1, Stat: attributes.PhyP, Val: 0.25})
	}
	if count < 4 {
		return nil
	}
	k, icd, stacks := s.Key(pf4key), s.Key("pf-4pc-icd"), flat.Keep(s, new(int))
	atk := flat.StatMod{Key: k, Dur: 420, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 { return 0.09 * float64(*stacks) }}
	phys := flat.StatMod{Key: s.Key(pf4key + "-phys"), Dur: 420, Hitlag: true, Stat: attributes.PhyP, Fn: func() float64 {
		if *stacks == 2 {
			return 0.25
		}
		return 0
	}}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		if h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold || c.StatusIsActive(icd) {
			return
		}
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		c.AddStatus(icd, 18, true)
		c.AddStatMod(atk)
		c.AddStatMod(phys)
	})
	return nil
}
