package absolution

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Absolution, newFlat, "763dfeb3fd1ee5fe") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	k, dmg, stacks := s.Key(dmgBonusKey), 0.12+0.04*r, flat.Keep(s, new(int))
	c.AddStatMod(flat.StatMod{Key: s.Key(cdKey), Dur: -1, Stat: attributes.CD, Val: 0.15 + 0.05*r})
	buff := func(h *flat.Hit) { h.Stats[attributes.DmgP] += dmg * float64(*stacks) }
	s.OnDebt(func(char int, change float64) {
		if char != c.Index || change >= 0 {
			return
		}
		if !c.AttackModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddAttackMod(k, 6*60, true, buff)
	})
	return nil
}
