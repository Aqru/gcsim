package common

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// FlatFavonius is Favonius.NewWeapon.
func FlatFavonius(s *flat.Sim, c *flat.Char, _ int) func() {
	k, prob, cd := s.Key("favonius-cd"), 0.50+float64(c.Refine)*0.1, 810-c.Refine*90
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.Dmg == 0 || !h.Crit || h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(k) {
			return
		}
		if s.Rand.Float64() > prob {
			return
		}
		s.QueueParticle(3, attributes.NoElement, c.ParticleDelay)
		c.AddStatus(k, cd, true)
	})
	return nil
}

// FlatSacrificial is Sacrificial.NewWeapon.
func FlatSacrificial(s *flat.Sim, c *flat.Char, _ int) func() {
	r := c.Refine
	k, prob, cd := s.Key("sacrificial-cd"), 0.3+float64(r)*0.1, (34-r*4)*60
	if r >= 4 {
		cd = (19 - (r-4)*3) * 60
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagElementalArt || c.StatusIsActive(k) || h.Dmg == 0 {
			return
		}
		if c.Cooldown(action.ActionSkill) == 0 && s.State() == action.SkillState {
			return
		}
		if s.Rand.Float64() < prob {
			c.ResetCD(action.ActionSkill)
			c.AddStatus(k, cd, true)
		}
	})
	return nil
}

// FlatGoldenMajesty is GoldenMajesty.NewWeapon.
func FlatGoldenMajesty(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	shield, atk := .15+r*.05, 0.03+0.01*r
	s.AddShieldBonusMod(s.Key("golden-majesty-"+c.Base.Key.String()), -1, func() float64 { return shield })
	buff, icd, stacks := s.Key("golden-majesty"), s.Key("golden-majesty-icd"), flat.Keep(s, new(int))
	m := flat.StatMod{Key: buff, Dur: 60 * 8, Hitlag: true, Stat: attributes.ATKP, Fn: func() float64 {
		v := atk * float64(*stacks)
		if s.IsShielded(c.Index) {
			v *= 2
		}
		return v
	}}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 18, true)
		if !c.StatModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 5)
		c.AddStatMod(m)
	})
	return nil
}

// FlatEMToAtk is Wandering Evenstar and Makhaira Aquamarine: every 10s a part of the EM becomes ATK for everybody.
func FlatEMToAtk(s *flat.Sim, c *flat.Char, name string) func() {
	return FlatEMTo(s, c, name, attributes.ATK, 0.18+float64(c.Refine)*0.06)
}

// FlatEMTo gives a part of the EM as another stat, and 30% of that to the others.
func FlatEMTo(s *flat.Sim, c *flat.Char, name string, stat attributes.Stat, part float64) func() {
	own, team := s.Key(name), s.Key(name+"-"+c.Base.Key.String())
	var update flat.Fn
	update = func(int) {
		v := part * c.NonExtraStat(attributes.EM)
		c.AddStatMod(flat.StatMod{Key: own, Dur: 12 * 60, Hitlag: true, Stat: stat, Extra: true, Val: v})
		for _, x := range s.Chars {
			if x != c {
				x.AddStatMod(flat.StatMod{Key: team, Dur: 12 * 60, Hitlag: true, Stat: stat, Extra: true, Val: v * 0.3})
			}
		}
		c.QueueTask(update, 0, 10*60)
	}
	s.OnReady(func() { update(0) })
	return nil
}
