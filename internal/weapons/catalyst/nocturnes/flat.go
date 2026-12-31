package nocturnes

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.NocturnesCurtainCall, newFlat, "2b886a941c10fb3c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.AddStatMod(flat.StatMod{Key: s.Key("nocturnes-curtain-call-hp"), Dur: -1, Stat: attributes.HPP, Val: 0.08 + float64(c.Refine)*0.02})
	r := float64(c.Refine)
	icd, cd, crit, energy := s.Key(ICDKey), s.Key(cdBuffKey), 0.4+r*0.2, 13+r
	hp := flat.StatMod{Key: s.Key(hpBuffKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.HPP, Val: 0.12 + r*0.02}
	lunar := func(h *flat.Hit) {
		if h.AttackTag.IsLunar() {
			h.Stats[attributes.CD] += crit
		}
	}
	buff := func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		if !c.StatusIsActive(icd) {
			c.AddEnergy(energy)
			c.AddStatus(icd, 18*60, true)
		}
		c.AddStatMod(hp)
		c.AddAttackMod(cd, 12*60, true, lunar)
	}
	s.OnContribution(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && c.AttackModIsActive(cd) {
			lunar(h)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.AttackTag.IsLunar() {
			buff(h)
		}
	})
	s.OnReact(buff, flat.LunarCharged, flat.LunarBloom, flat.OtherLunarBloom, flat.LunarCrystallize)
	return nil
}
