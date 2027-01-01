package faruzan

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Faruzan, newFlat, "7438a8950ffaaf39") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ arrows, burstSrc int }{})
	var (
		gale    = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
		gift    = s.Key(burstBuffKey)
		shred   = s.Key(burstShredKey)
		a4ICD   = s.Key(a4ICDKey)
		c6      = s.Key(c6Key)
		c6ICD   = s.Key(c6ICDKey)
	)
	c.Fields = map[string]func() int{"hurricane-count": func() int {
		if !c.StatusIsActive(gale) {
			return 0
		}
		return st.arrows
	}}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("faruzan %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	ruin := func() { s.AddResistMod(shred, 240, attributes.Anemo, -0.3) }
	onRuin := func(*flat.Hit) { ruin() }

	// the vortex
	aiVortex := flat.Info{
		ActorIndex:  c.Index,
		Abil:        VortexAbilName,
		AttackTag:   attacks.AttackTagElementalArt,
		StrikeType:  attacks.StrikeTypeDefault,
		Element:     attributes.Anemo,
		Durability:  25,
		Mult:        vortexDmg[c.TalentSkill()],
		SwirlsLures: true,
		At:          s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 6)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 5.5*60, true)
		s.QueueParticle(2, attributes.Anemo, c.ParticleDelay)
	}
	var onC4, onA1 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) { c.AddEnergy(2) }
	}
	if asc >= 1 {
		onA1 = onRuin
	}
	collapse := func() { s.QueueAttack(&aiVortex, 0, vortexHitmark, onC4, onA1, particle) }

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         box,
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

	// aim
	var aims [3]flat.Info // the last one is the hurricane arrow
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Anemo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     .12 * 60,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0], aims[2] = aims[1], aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	aims[2].Abil += " (Hurricane Arrow)"
	onArrow := func(*flat.Hit) { collapse() }
	c.Aim = func(p flat.Params) flat.Anim {
		i, ok := p["hold"]
		if !ok {
			i = attacks.AimParamLv1
		}
		fr, m := aimedFrames[i], aimedHitmarks[i]
		var cb flat.CB
		if c.StatusIsActive(gale) && st.arrows > 0 {
			st.arrows--
			if st.arrows <= 0 {
				c.DeleteStatus(gale)
			}
			if i == attacks.AimParamLv1 {
				i, cb = 2, onArrow
				if asc >= 1 {
					fr, m = aimedEFrames, aimedEHitmark
				}
			}
		}
		ai := aims[i]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, m, m+travelOf(p), cb)
		return flat.AbilAnim(fr, m, action.AimState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Wind Realm of Nasamjnin",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 3}, 3)),
	}
	manifest := flat.Fn(func(int) {
		c.AddStatus(gale, 1080, true)
		c.SetCD(action.ActionSkill, 360)
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark)
		st.arrows = 1
		if cons >= 1 {
			st.arrows = 2
		}
		s.After(manifest, 0, 12)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "The Wind's Secret Ways",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 6.3)),
	}
	duration := 745
	if cons >= 2 {
		duration += 360
	}
	var pulses [3]bool // whether the enemy is near the corner
	for i, p := range [...]info.Point{{X: 5.19, Y: 10.5}, {X: -5.19, Y: 10.5}, {Y: 1.5}} {
		at := info.CalcOffsetPoint(s.Player().Pos(), p, s.Player().Direction())
		pulses[i] = s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(at, nil, 6), nil) != nil
	}
	pulse := flat.Fn(func(src int) {
		if st.burstSrc == src {
			ruin()
		}
	})
	anemo := func(h *flat.Hit) {
		if h.Element == attributes.Anemo {
			h.Stats[attributes.CD] += 0.4
		}
	}
	give := flat.Fn(func(src int) {
		if st.burstSrc != src {
			return
		}
		for _, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: gift, Dur: 240, Hitlag: true, Stat: attributes.AnemoP, Val: burstBuff[c.TalentBurst()]})
			if cons >= 6 {
				x.AddAttackMod(c6, 240, true, anemo)
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark, onRuin)
		st.burstSrc = s.F
		n := 0
		for i := 137; i <= duration; i += 120 {
			if pulses[n%3] {
				s.After(pulse, s.F, 43+i)
			}
			n++
		}
		for i := 0; i <= duration; i += 239 {
			s.After(give, s.F, 43+i)
		}
		s.After(give, s.F, 43+duration)
		c.SetCD(action.ActionBurst, 1200)
		c.ConsumeEnergy(3)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.Element != attributes.Anemo {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt,
					attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
				default:
					return
				}
				if s.Chars[h.ActorIndex].StatModIsActive(gift) && !c.StatusIsActive(a4ICD) {
					h.FlatDmg += 0.32 * c.Stat(attributes.BaseATK)
					c.AddStatus(a4ICD, 48, false)
				}
			})
		}
		if cons >= 6 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.Dmg == 0 || h.ActorIndex != s.Active() || !s.ActiveChar().StatModIsActive(gift) || c.StatusIsActive(c6ICD) {
					return
				}
				c.AddStatus(c6ICD, 180, false)
				collapse()
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.Element == attributes.Anemo && s.Chars[h.ActorIndex].AttackModIsActive(c6) {
					h.Stats[attributes.CD] += 0.4
				}
			})
		}
	}
}
