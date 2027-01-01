package eternalflow

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TomeOfTheEternalFlow, newFlat, "f804802c68fbad9e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("eternalflow-hpp"), Dur: -1, Stat: attributes.HPP, Val: 0.12 + r*0.04})
	stacks := flat.Keep(s, new(int))
	k, icd, eicd := s.Key(buffKey), s.Key(buffIcd), s.Key(energyIcd)
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += (0.10 + 0.04*r) * float64(*stacks)
		}
	}
	change := func() {
		if c.StatusIsActive(icd) {
			return
		}
		if !c.AttackModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatus(icd, 0.3*60, true)
		c.AddAttackMod(k, 4*60, true, buff)
		if *stacks == 3 && !c.StatusIsActive(eicd) {
			c.AddEnergy(7 + r*1)
			c.AddStatus(eicd, 12*60, true)
		}
	}
	s.OnHPDrain(func(d flat.Drained) {
		if s.Active() == c.Index && d.Char == c.Index && d.Amount > 0 {
			change()
		}
	})
	s.OnHeal(func(h flat.Healed) {
		if s.Active() != c.Index || h.Target != c.Index || h.Amount <= 0 || math.Abs(h.Amount-h.Over) <= 1e-9 {
			return
		}
		change()
	})
	return nil
}
