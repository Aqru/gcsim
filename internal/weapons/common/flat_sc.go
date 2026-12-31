package common

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// FlatProc is the physical damage of a weapon effect in a circle around the enemy, 0 for the enemy alone.
func FlatProc(s *flat.Sim, c *flat.Char, abil string, mult, radius float64) *flat.Info {
	ai := &flat.Info{
		ActorIndex: c.Index,
		Abil:       abil,
		AttackTag:  attacks.AttackTagWeaponSkill,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       mult,
	}
	if radius > 0 {
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, radius))
	}
	return ai
}

// FlatOnUse gives the buff when the character on the field uses one of the actions.
func FlatOnUse(s *flat.Sim, c *flat.Char, m flat.StatMod, on ...action.Action) {
	for _, a := range on {
		s.OnUse(a, func() {
			if s.Active() == c.Index {
				c.AddStatMod(m)
			}
		})
	}
}

// FlatAura raises the damage against an enemy that carries one of the elements.
func FlatAura(s *flat.Sim, c *flat.Char, name string, dmg float64, ele ...attributes.Element) {
	c.AddAttackMod(s.Key(name), -1, false, func(h *flat.Hit) {
		if s.AuraContains(ele...) {
			h.Stats[attributes.DmgP] += dmg
		}
	})
}

// FlatAllEle is a buff of the damage bonus of every element.
func FlatAllEle(s *flat.Sim, name string, dur int, val func() float64) func(c *flat.Char) {
	return s.StatModsFn(name, dur, dur >= 0, []attributes.Stat{
		attributes.PyroP, attributes.HydroP, attributes.CryoP, attributes.ElectroP, attributes.AnemoP, attributes.GeoP, attributes.DendroP,
	}, func(int) float64 { return val() })
}

// FlatParticleHeal is Traveler's Handy Sword and Otherworldly Story: every particle heals.
func FlatParticleHeal(s *flat.Sim, c *flat.Char, _ int) func() {
	heal := 0.0075 + float64(c.Refine)*0.0025
	s.OnParticles(func(num float64) {
		if s.Active() != c.Index {
			return
		}
		for n := num; n > 0; n-- {
			s.Heal(c.Index, c.Index, c.MaxHP()*(heal*min(n, 1)), 0)
		}
	})
	return nil
}

// FlatStellarBuff is Emberwell and Echoes of the Heart: a stat after a reaction, and stellar damage after a stellar one.
func FlatStellarBuff(s *flat.Sim, c *flat.Char, m flat.StatMod, name string) {
	k, dmg := s.Key(name), 0.12+float64(c.Refine)*0.04
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			c.AddStatMod(m)
		}
	}, flat.AnyReaction...)
	stellar := func(ai *flat.Info) float64 {
		if ai.AttackTag.IsStellar() {
			return dmg
		}
		return 0
	}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			c.AddReactBonusMod(k, 12*60, true, stellar)
		}
	}, flat.StellarConduct, flat.StellarSwirl)
}

// FlatRoyal is Royal.NewWeapon.
func FlatRoyal(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, rate, stacks := s.Key(icdKey), 0.06+float64(c.Refine)*0.02, flat.Keep(s, new(int))
	s.OnEnemyDamage(func(h *flat.Hit) {
		switch {
		case h.Dmg == 0 || h.ActorIndex != c.Index:
		case h.Crit:
			*stacks = 0
		case !c.StatusIsActive(icd):
			*stacks = min(*stacks+1, 5)
			c.AddStatus(icd, 18, true)
		}
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("royal"), Dur: -1, Stat: attributes.CR, Fn: func() float64 { return float64(*stacks) * rate }})
	return nil
}
