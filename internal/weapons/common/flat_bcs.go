package common

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// AllElements are the bonuses of the seven elements.
var AllElements = []attributes.Stat{
	attributes.PyroP, attributes.HydroP, attributes.CryoP, attributes.ElectroP, attributes.AnemoP, attributes.GeoP, attributes.DendroP,
}

func FlatIsNormal(h *flat.Hit) bool { return h.AttackTag == attacks.AttackTagNormal }
func FlatIsExtra(h *flat.Hit) bool  { return h.AttackTag == attacks.AttackTagExtra }
func FlatIsBurst(h *flat.Hit) bool  { return h.AttackTag == attacks.AttackTagElementalBurst }

func FlatIsNormalOrExtra(h *flat.Hit) bool { return FlatIsNormal(h) || FlatIsExtra(h) }

func FlatIsSkill(h *flat.Hit) bool {
	return h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold
}

// FlatOnDamage runs f when the active holder of the weapon damages the enemy with such a hit; nil is any.
func FlatOnDamage(s *flat.Sim, c *flat.Char, is func(*flat.Hit) bool, f func(h *flat.Hit)) {
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index && (is == nil || is(h)) {
			f(h)
		}
	})
}

// FlatOnUse runs f when the holder of the weapon uses a skill or a burst.
func FlatOnUse(s *flat.Sim, c *flat.Char, a action.Action, f func()) {
	s.OnUse(a, func() {
		if s.Active() == c.Index {
			f()
		}
	})
}

// FlatOnReact runs f after a reaction of the holder, on the field or not.
func FlatOnReact(s *flat.Sim, c *flat.Char, f func(), r ...flat.React) {
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index {
			f()
		}
	}, r...)
}

// FlatBonus is a damage bonus to such hits for the whole fight.
func FlatBonus(s *flat.Sim, c *flat.Char, key string, val float64, is func(*flat.Hit) bool) {
	c.AddAttackMod(s.Key(key), -1, false, FlatAdd(attributes.DmgP, val, is))
}

// FlatAdd is an attack mod that gives one stat to such hits.
func FlatAdd(stat attributes.Stat, val float64, is func(*flat.Hit) bool) func(*flat.Hit) {
	return func(h *flat.Hit) {
		if is(h) {
			h.Stats[stat] += val
		}
	}
}

// FlatVsAura is a weapon with a damage bonus while the enemy carries one of the elements.
func FlatVsAura(name string, ele ...attributes.Element) flat.Setup {
	return func(s *flat.Sim, c *flat.Char, _ int) func() {
		FlatBonus(s, c, name, 0.09+float64(c.Refine)*0.03, func(*flat.Hit) bool { return s.AuraContains(ele...) })
		return nil
	}
}

// FlatProc is a hit of a weapon around the enemy.
func FlatProc(s *flat.Sim, c *flat.Char, abil string, mult, radius float64) *flat.Info {
	return &flat.Info{
		ActorIndex: c.Index,
		Abil:       abil,
		AttackTag:  attacks.AttackTagWeaponSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 100,
		Mult:       mult,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, radius)),
	}
}

// FlatStacks is a buff of the holder that grows with every such hit up to most stacks, each worth
// per of all the stats.
func FlatStacks(s *flat.Sim, c *flat.Char, name, icdKey string, icd, dur, most int, per float64, is func(*flat.Hit) bool, stats ...attributes.Stat) {
	k, wait, stacks := s.Key(name), s.Key(icdKey), flat.Keep(s, new(int))
	give := s.StatModsFn(name, dur, true, stats, func(int) float64 { return per * float64(*stacks) })
	FlatOnDamage(s, c, is, func(*flat.Hit) {
		if c.StatusIsActive(wait) {
			return
		}
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, most)
		c.AddStatus(wait, icd, true)
		give(c)
	})
}

// FlatReactEM is Snare Hook and Master Key: EM after a reaction, twice as much under a full moonsign.
func FlatReactEM(name string) flat.Setup {
	return func(s *flat.Sim, c *flat.Char, _ int) func() {
		em := 45 + 15*float64(c.Refine)
		if s.Moonsign() >= 2 {
			em *= 2
		}
		m := flat.StatMod{Key: s.Key(name + "-em"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: em}
		give := func() { c.AddStatMod(m) }
		FlatOnReact(s, c, give, flat.EnemyReaction...)
		FlatOnReact(s, c, give, flat.Hyperbloom, flat.Burgeon)
		return nil
	}
}

// FlatLeaf is Forest Regalia and Moonpiercer: a dendro reaction leaves a leaf that buffs who picks it up.
func FlatLeaf(name, buff string, stat attributes.Stat, val func(refine float64) float64) flat.Setup {
	return func(s *flat.Sim, c *flat.Char, _ int) func() {
		delay, ok := c.Ref.Weapon.Params["pickup_delay"]
		c.WeaponParam("pickup_delay")
		if !ok {
			delay = 120
		}
		icd := s.Key(name + "-icd")
		m := flat.StatMod{Key: s.Key(buff), Dur: 720, Hitlag: true, Stat: stat, Val: val(float64(c.Refine))}
		pick := flat.Fn(func(int) { s.ActiveChar().AddStatMod(m) })
		FlatOnReact(s, c, func() {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 1200, true)
			if delay > 0 {
				s.After(pick, 0, delay)
			}
		}, flat.Burning, flat.Quicken, flat.Aggravate, flat.Spread, flat.Bloom, flat.Hyperbloom, flat.Burgeon)
		return nil
	}
}

// FlatSymbols collects up to three symbols from heals and spends them on a skill or a burst.
func FlatSymbols(s *flat.Sim, c *flat.Char, name string, spend func(n int)) {
	symbol, icd, stacks := s.Key(name+"-symbol"), s.Key(name+"-icd"), flat.Keep(s, new(int))
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index && h.Target != c.Index || h.Amount <= 0 {
			return
		}
		if !c.StatusIsActive(symbol) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatus(symbol, 30*60, true)
	})
	use := func() {
		if !c.StatusIsActive(symbol) || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 15*60, true)
		c.DeleteStatus(symbol)
		n := *stacks
		*stacks = 0
		spend(n)
	}
	FlatOnUse(s, c, action.ActionBurst, use)
	FlatOnUse(s, c, action.ActionSkill, use)
}

// FlatStruggle is Range Gauge and Prospector's Drill: symbols become ATK and elemental damage.
func FlatStruggle(name string) flat.Setup {
	return func(s *flat.Sim, c *flat.Char, _ int) func() {
		ele, atk, spent := 0.055+0.015*float64(c.Refine), 0.02+0.01*float64(c.Refine), flat.Keep(s, new(float64))
		give := s.StatModsFn(name, 10*60, true, append([]attributes.Stat{attributes.ATKP}, AllElements...), func(i int) float64 {
			if i == 0 {
				return atk * *spent
			}
			return ele * *spent
		})
		FlatSymbols(s, c, name, func(n int) {
			*spent = float64(n)
			give(c)
		})
		return nil
	}
}

// FlatSkillEnergy is Kitain Cross Spear and Katsuragikiri Nagamasa: a skill takes energy and gives it back.
func FlatSkillEnergy(name string) flat.Setup {
	return func(s *flat.Sim, c *flat.Char, _ int) func() {
		FlatBonus(s, c, name+"-skill-dmg-buff", 0.045+float64(c.Refine)*0.015, FlatIsSkill)
		icd, regen := s.Key(name+"-icd"), 2.5+float64(c.Refine)*0.5
		back := flat.Fn(func(int) { c.AddEnergy(regen) })
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.ActorIndex != c.Index || !FlatIsSkill(h) || c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 600, true)
			c.AddEnergy(-3)
			for i := 120; i <= 360; i += 120 {
				c.QueueTask(back, 0, i)
			}
		})
		return nil
	}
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

// FlatLithic is Lithic.NewWeapon.
func FlatLithic(s *flat.Sim, c *flat.Char, _ int) func() {
	n, r := 0.0, float64(c.Refine)
	for _, x := range s.Chars {
		if z := x.Ref.CharZone; z == info.ZoneLiyue || z == info.ZoneNodKraiZibai {
			n++
		}
	}
	stats, val := []attributes.Stat{attributes.CR, attributes.ATKP}, [...]float64{(0.02 + r*0.01) * n, (0.06 + r*0.01) * n}
	s.StatMods("lithic", -1, false, stats, func(int) float64 { return 0 })(c) // its place among the buffs
	give := s.StatMods("lithic", -1, false, stats, func(i int) float64 { return val[i] })
	s.OnReady(func() { give(c) })
	return nil
}

// FlatWavebreaker is Wavebreaker.NewWeapon.
func FlatWavebreaker(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	s.OnReady(func() {
		var energy float64
		for _, x := range s.Chars {
			energy += x.EnergyMax
		}
		FlatBonus(s, c, "wavebreaker", min(energy*(0.09+0.03*r)/100, 0.3+0.1*r), FlatIsBurst)
	})
	return nil
}

// FlatKillHeal is a weapon that heals its active holder after a kill.
func FlatKillHeal(s *flat.Sim, c *flat.Char, _ int) func() {
	part := 0.06 + float64(c.Refine)*0.02
	s.OnKill(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			s.Heal(c.Index, c.Index, c.MaxHP()*part, 0)
		}
	})
	return nil
}

// FlatNoLunar refuses a team with lunar reactions, for weapons whose part in them is not ported.
func FlatNoLunar(s *flat.Sim, name string) {
	for _, k := range [...]string{reactable.LunarChargeEnableKey, reactable.LunarBloomEnableKey, reactable.LunarCrystallizeEnableKey} {
		if _, on := s.Ref.Flags.Custom[k]; on {
			flat.Refuse("%v with lunar reactions", name)
		}
	}
}
