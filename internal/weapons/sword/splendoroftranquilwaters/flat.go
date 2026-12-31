package splendoroftranquilwaters

import (
	"math"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SplendorOfTranquilWaters, newFlat, "0b886c138596636e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct{ skill, hp int }{})
	skill, skillICD, hpICD, dmg, hp := s.Key(skillBuffKey), s.Key(skillBuffIcd), s.Key(hpBuffIcd), 0.06+0.02*r, 0.105+r*0.035
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.DmgP] += dmg * float64(st.skill)
		}
	}
	m := flat.StatMod{Key: s.Key(hpBuffKey), Dur: 6 * 60, Hitlag: true, Stat: attributes.HPP, Fn: func() float64 { return hp * float64(st.hp) }}
	changed := func(char int) {
		switch {
		case char == c.Index && !c.StatusIsActive(skillICD):
			if !c.AttackModIsActive(skill) {
				st.skill = 0
			}
			st.skill = min(st.skill+1, 3)
			c.AddStatus(skillICD, 0.2*60, true)
			c.AddAttackMod(skill, 6*60, true, buff)
		case char != c.Index && !c.StatusIsActive(hpICD):
			if !c.StatModIsActive(m.Key) {
				st.hp = 0
			}
			st.hp = min(st.hp+1, 2)
			c.AddStatus(hpICD, 0.2*60, true)
			c.AddStatMod(m)
		}
	}
	s.OnHPDrain(func(d flat.Drained) {
		if d.Amount > 0 {
			changed(d.Char)
		}
	})
	s.OnHeal(func(h flat.Healed) {
		if h.Amount > 0 && math.Abs(h.Amount-h.Over) > 1e-9 {
			changed(h.Target)
		}
	})
	return nil
}
