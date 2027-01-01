package breezebornerefrain

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BreezeborneRefrain, newFlat, "db1babe326838b5d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key(erBufffKey), Dur: -1, Stat: attributes.ER, Val: 0.15 + r*0.05})
	stellar := 0.18 + 0.06*r
	bonus := func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
			return stellar
		}
		return 0
	}
	buff, status, icd := s.Key(buffKey), s.Key(statusKey), s.Key(stackICDKey)
	stacks := flat.Keep(s, new(int))
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
		default:
			return
		}
		if c.StatusIsActive(status) || c.StatusIsActive(icd) {
			return
		}
		*stacks++
		c.AddStatus(icd, 2, true)
		if *stacks < 3 {
			return
		}
		*stacks = 0
		c.AddStatus(status, buffDur, true)
		for _, x := range s.Chars {
			x.AddReactBonusMod(buff, buffDur, true, bonus)
		}
	})
	return nil
}
