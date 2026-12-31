package citlali

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Citlali, newFlat, "444b5d4836e5d753") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 13, 3
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		opalSrc int
		blades  int
		c6      float64
	}{opalSrc: -1})
	var (
		ns      = c.NewNightsoul()
		opal    = s.Key(opalFireStateKey)
		partICD = s.Key(particleICDKey)
		a1ICD   = s.Key(nightSoulGenerationIcd)
		a1Hydro = s.Key("citlali-a1-hydro")
		a1Pyro  = s.Key("citlali-a1-pyro")
		c2EM    = s.Key("citlali-c2-em")
		c4ICD   = s.Key(c4SkullIcd)
		c6K     = s.Key("citlali-c6")
	)
	ns.Max = 100
	flag := func(on bool) int {
		if on {
			return 1
		}
		return 0
	}
	c.Fields = map[string]func() int{
		"stellar-blade":      func() int { return st.blades },
		"opal-fire":          func() int { return flag(c.StatusIsActive(opal)) },
		"nightsoul.state":    func() int { return flag(ns.HasBlessing()) },
		"nightsoul.duration": ns.Duration,
	}
	c.Numbers = map[string]func() float64{
		"c6-stacks":        func() float64 { return st.c6 },
		"nightsoul.points": ns.Points,
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if k != "travel" || v < 0 || a != action.ActionAttack && a != action.ActionCharge {
				flat.Refuse("citlali %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}

	// attack
	bolt := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:   c.Index,
			Abil:         fmt.Sprintf("Normal %v", n),
			AttackTag:    attacks.AttackTagNormal,
			ICDTag:       attacks.ICDTagNormalAttack,
			StrikeType:   attacks.StrikeTypeDefault,
			Element:      attributes.Cryo,
			Durability:   25,
			Mult:         attack[n][c.TalentAttack()],
			HitlagFactor: attackHitlagFactor,
			IsDeployable: true,
			At:           bolt,
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travelOf(p))
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charge Attack",
		AttackTag:    attacks.AttackTagExtra,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Cryo,
		Durability:   25,
		Mult:         charge[c.TalentAttack()],
		HitlagFactor: 0.05,
		IsDeployable: true,
		At:           s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, chargeRadius)),
	}
	shoot := flat.Fn(func(travel int) { s.QueueAttack(&aiCharge, 0, travel) })
	c.Charge = func(p flat.Params) flat.Anim {
		c.QueueTask(shoot, travelOf(p), chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// Itzpapa
	aiFrost := flat.Info{
		ActorIndex:   c.Index,
		Abil:         frostFallAbil,
		AttackTag:    attacks.AttackTagElementalArt,
		ExtraTag:     attacks.AttackTagNightsoul,
		ICDTag:       attacks.ICDTagCitlaliFrostfallStorm,
		ICDGroup:     attacks.ICDGroupCitlaliFrostfallStorm,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Cryo,
		Durability:   25,
		Mult:         frostfall[c.TalentSkill()],
		HitlagFactor: 0.01,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 6)),
	}
	a4Dmg := func(mult float64) float64 {
		if asc < 4 {
			return 0
		}
		return mult * c.Stat(attributes.EM)
	}
	var generate func(v float64)
	aiC4 := aiFrost
	aiC4.Abil = "Spiritvessel Skull DMG (C4)"
	aiC4.AttackTag = attacks.AttackTagNone
	aiC4.ICDTag, aiC4.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
	aiC4.Mult, aiC4.HitlagFactor = 0, 0
	aiC4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			c.AddStatus(c4ICD, 8*60, true)
			generate(16)
			c.AddEnergy(8)
			ai := aiC4
			ai.FlatDmg = 18 * c.Stat(attributes.EM)
			s.QueueAttack(&ai, spiritVesselSkullHitmark, spiritVesselSkullHitmark)
		}
	}
	var frost, drain flat.Fn
	frost = func(src int) {
		if src != st.opalSrc || !c.StatusIsActive(opal) {
			return
		}
		ai := aiFrost
		ai.FlatDmg = a4Dmg(0.9)
		s.QueueAttack(&ai, 0, 0, onC4)
		c.QueueTask(frost, src, itzpapaInterval)
	}
	drain = func(src int) {
		if st.opalSrc != src || !c.StatusIsActive(opal) {
			return
		}
		prev := ns.Points()
		ns.Consume(0.8)
		if cons >= 6 {
			st.c6 = min(maxC6Stacks, st.c6+(prev-ns.Points()))
		} else if ns.Points() < 0.001 {
			st.opalSrc = -1
			c.DeleteStatus(opal)
			return
		}
		c.QueueTask(drain, src, 6)
	}
	tryOpal := func() {
		if !ns.HasBlessing() || ns.Points() < 50 && cons < 6 || c.StatusIsActive(opal) {
			return
		}
		c.AddStatus(opal, -1, false)
		st.opalSrc = s.F
		c.QueueTask(frost, s.F, itzpapaInterval)
		c.QueueTask(drain, s.F, 6)
	}
	generate = func(v float64) {
		ns.Generate(v)
		tryOpal()
	}
	ns.Exit = func() {
		st.c6 = 0
		st.blades = 0
		st.opalSrc = -1
		c.DeleteStatus(opal)
		ns.ExitBlessing()
	}

	// skill
	aiSkill := aiFrost
	aiSkill.Abil = "Obsidian Tzitzimitl DMG"
	aiSkill.ICDTag, aiSkill.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
	aiSkill.Mult = skill[c.TalentSkill()]
	aiSkill.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6))
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, false)
		s.QueueParticle(5, attributes.Cryo, c.ParticleDelay)
	}
	summon := flat.Fn(func(int) {
		c.SetCD(action.ActionSkill, 16*60)
		ns.Enter(ns.Points()+24, 20*60)
		tryOpal()
		s.ApplySelfInfusion(attributes.Cryo, 25, 0.1*60)
	})
	guard := flat.Fn(func(int) {
		em := c.Stat(attributes.EM)
		s.AddShield(flat.Shield{
			Type: shield.CitlaliSkill, Owner: c.Index, Target: -1, Ele: attributes.Cryo,
			HP: shieldEM[c.TalentSkill()]*em + shieldFlat[c.TalentSkill()], Expires: s.F + 20*60,
		})
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, obsidianTzitzimitlHitmark, obsidianTzitzimitlHitmark, particle)
		c.QueueTask(summon, 0, 18)
		c.QueueTask(guard, 0, 37)
		if cons >= 1 {
			st.blades = 10
		}
		if cons >= 6 {
			points := ns.Points()
			ns.Consume(points)
			st.c6 = min(maxC6Stacks, points)
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	aiStorm := aiSkill
	aiStorm.Abil = iceStormAbil
	aiStorm.AttackTag = attacks.AttackTagElementalBurst
	aiStorm.Durability = 50
	aiStorm.Mult = iceStorm[c.TalentBurst()]
	aiStorm.HitlagFactor = 0
	aiStorm.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.5))
	aiSkull := aiStorm
	aiSkull.Abil = "Spiritvessel Skull DMG"
	aiSkull.ICDTag = attacks.ICDTagCitlaliSpiritVessel
	aiSkull.Durability = 25
	aiSkull.Mult = spiritVessel[c.TalentBurst()]
	aiSkull.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 3.5))
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 7))
	points := flat.Fn(func(int) { generate(24) })
	skull := flat.Fn(func(int) {
		generate(3.0)
		s.QueueAttack(&aiSkull, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiStorm
		ai.FlatDmg = a4Dmg(12)
		c.ConsumeEnergy(8)
		c.SetCD(action.ActionBurst, 15*60)
		c.QueueTask(points, 0, 115)
		s.QueueAttack(&ai, iceStormHitmark, iceStormHitmark)
		if near {
			c.QueueTask(skull, 0, iceStormHitmark+spiritVesselSkullHitmark+30+s.Rand.Intn(31))
		}
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			amt := -0.2
			if cons >= 2 {
				amt = -0.4
			}
			s.OnReact(func(*flat.Hit) {
				if !ns.HasBlessing() {
					return
				}
				if !c.StatusIsActive(a1ICD) {
					c.AddStatus(a1ICD, 8*60, true)
					generate(16)
					if cons >= 1 {
						st.blades += 3
					}
				}
				s.AddResistMod(a1Hydro, 12*60, attributes.Hydro, amt)
				s.AddResistMod(a1Pyro, 12*60, attributes.Pyro, amt)
			}, flat.Melt, flat.Freeze)
		}
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) { generate(4) })
		}
		if cons >= 1 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index || h.ActorIndex != s.Active() {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
					attacks.AttackTagElementalBurst, attacks.AttackTagPlunge:
				default:
					return
				}
				if st.blades > 0 {
					h.FlatDmg += c.Stat(attributes.EM) * 2
					st.blades--
				}
			})
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: c2EM, Dur: -1, Stat: attributes.EM, Val: 125})
			for _, x := range s.Chars {
				if x == c {
					continue
				}
				x.AddStatMod(flat.StatMod{Key: c2EM, Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					if s.Active() != x.Index || s.ShieldOf(shield.CitlaliSkill) == nil && !ns.HasBlessing() {
						return 0
					}
					return 250
				}})
			}
		}
		if cons >= 6 {
			both := s.StatModsFn("citlali-c6", -1, true, []attributes.Stat{attributes.PyroP, attributes.HydroP}, func(int) float64 { return 0.015 * st.c6 })
			for _, x := range s.Chars {
				if x != c {
					both(x)
				}
			}
			c.AddAttackMod(c6K, -1, true, func(h *flat.Hit) { h.Stats[attributes.DmgP] += 0.025 * st.c6 })
		}
	}
}
