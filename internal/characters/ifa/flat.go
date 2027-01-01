package ifa

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Ifa, newFlat, "d16ff63940b682f7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 7, 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src       int
		particles bool
		stamF     int // the last use of stamina before the skill
		speed     float64
		more      int // frames of C6
	}{})
	var (
		ns      = c.NewNightsoul()
		falling = s.Key(plungeAvailableKey)
		tapICD  = s.Key(healTapICDKey)
		holdICD = s.Key(healHoldICDKey)
		c1ICD   = s.Key(c1EnergyICDKey)
		a4      = s.Key("ifa-a4")
		c4      = s.Key("ifa-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionCharge):
			case k == "hold" && a == action.ActionSkill:
			case k == "collision" && (a == action.ActionSkill || a == action.ActionLowPlunge):
			default:
				flat.Refuse("ifa %v[%v]", a, k)
			}
		}
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSwap && ns.Points() > 0 }
	c.Stam = func(action.Action) float64 {
		if ns.HasBlessing() {
			return 0
		}
		return -1
	}

	// nightsoul
	exit := func() {
		if !ns.HasBlessing() {
			return
		}
		s.SetSwapCD(37)
		ns.ExitBlessing()
		ns.Clear()
		st.src = -1
		c.SetCD(action.ActionSkill, 7.5*60)
		c.NormalCounter = 0
		s.SetLastStamUse(st.stamF)
		c.AddStatus(falling, 26, true)
	}
	spend := func(v float64) {
		ns.Consume(v)
		if ns.Points() < 0.001 {
			exit()
		}
	}
	var drain flat.Fn
	drain = func(src int) {
		if st.src == src {
			spend(0.8)
			s.After(drain, src, 6)
		}
	}

	hit := func(abil string, tag attacks.AttackTag, icd attacks.ICDTag, mult float64, at *flat.Pattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			ICDTag:     icd,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       mult,
			At:         at,
		}
	}

	// shots of the skill: taps and holds
	heal := func() {
		s.Heal(c.Index, -1, skillHeal[c.TalentSkill()]*c.Stat(attributes.EM)+skillHealFlat[c.TalentSkill()], c.Stat(attributes.Heal))
	}
	healOf := func(icd flat.Key) flat.CB {
		return func(*flat.Hit) {
			if !c.StatusIsActive(icd) {
				c.AddStatus(icd, 0.1*60, true)
				heal()
			}
		}
	}
	particle := func(*flat.Hit) {
		if st.particles {
			return
		}
		st.particles = true
		n := 4.0
		if s.Rand.Float64() < 0.3 {
			n = 5
		}
		s.QueueParticle(n, attributes.Anemo, c.ParticleDelay)
	}
	var onC1 flat.CB
	if cons >= 1 {
		onC1 = func(*flat.Hit) {
			if !c.StatusIsActive(c1ICD) {
				c.AddEnergy(6)
				c.AddStatus(c1ICD, 8*60, true)
			}
		}
	}
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3))
	aiTonic := hit("Tonic Shot", attacks.AttackTagNormal, attacks.ICDTagIfaSkill, skillDmg[c.TalentSkill()], around)
	aiTonic.ExtraTag = attacks.AttackTagNightsoul
	aiTonic.ICDGroup = attacks.ICDGroupIfaSkillHit
	aiC6 := aiTonic
	aiC6.Abil = "Tonic Shot C6"
	aiC6.Mult = 1.2
	heals := [2]flat.CB{healOf(tapICD), healOf(holdICD)}
	tonic := flat.Fn(func(x int) {
		if ns.HasBlessing() {
			s.QueueAttack(&aiTonic, x>>1, x>>1, particle, heals[x&1], onC1)
		}
	})
	tonicC6 := flat.Fn(func(int) {
		if ns.HasBlessing() {
			s.QueueAttack(&aiC6, 0, 0)
		}
	})
	afterTap := func(next action.Action) int { return frames.AtkSpdAdjust(skillAttackTapFrames[next], st.speed) }
	afterHold := func(next action.Action) int {
		return frames.AtkSpdAdjust(skillAttackHoldFrames[next]+st.more, st.speed)
	}

	// attack
	near := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, attackRadius))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attack[n][c.TalentAttack()], near)
	}
	shot := flat.Fn(func(n int) { s.QueueAttack(&normals[n], 0, 0) })
	c.Attack = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			c.QueueTask(tonic, p["travel"]<<1, 3)
			st.speed = c.AttackSpeed()
			return flat.Anim{Fn: afterTap, Length: attackSkillInterval, State: action.NormalAttackState}
		}
		n := c.NormalCounter
		c.QueueTask(shot, n, attackHitmarks[n]+p["travel"])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := hit("Charge Attack", attacks.AttackTagExtra, attacks.ICDTagNone, charge[c.TalentAttack()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, chargeRadius)))
	c.Charge = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			c.QueueTask(tonic, p["travel"]<<1|1, 1)
			st.more = 0
			if cons >= 6 && s.Rand.Float64() <= 0.5 {
				c.QueueTask(tonicC6, 0, c6ExtensionFrame+1)
				st.more = c6ExtensionFrame
			}
			st.speed = c.AttackSpeed()
			return flat.Anim{Fn: afterHold, Length: attackSkillInterval + st.more, State: action.NormalAttackState}
		}
		m := chargeHitmark + p["travel"]
		s.QueueAttack(&aiCharge, m, m)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// dash, jump
	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		if !ns.HasBlessing() {
			return dash(p)
		}
		spend(13.5)
		s.DashCD()
		return flat.AbilAnim(skillDashFrames, skillDashFrames[action.ActionSkill], action.DashState)
	}
	errJump := errors.New("ifa jump in nightsoul blessing not implemented")
	c.Jump = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			s.Fail(errJump)
			return flat.Anim{}
		}
		return jump(p)
	}

	// plunge
	aiPlunge := hit("Low Plunge Attack", attacks.AttackTagPlunge, attacks.ICDTagNone, plungeLow[c.TalentAttack()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)))
	aiSkillPlunge := aiPlunge
	aiSkillPlunge.ExtraTag = attacks.AttackTagNightsoul
	aiFall := hit("Plunge Collision", attacks.AttackTagPlunge, attacks.ICDTagNone, collision[c.TalentAttack()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1.5)))
	aiFall.Durability = 0
	fall := func(p flat.Params) {
		if p["collision"] <= 0 {
			return
		}
		ai := aiFall
		if ns.HasBlessing() {
			ai.ExtraTag = attacks.AttackTagNightsoul
		}
		s.QueueAttack(&ai, collisionHitmark, collisionHitmark)
	}
	errPlunge := errors.New("only plunge after skill ends")
	c.Flies = true // no plunge under the burst of Xianyun either
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if !c.StatusIsActive(falling) {
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		c.DeleteStatus(falling)
		fall(p)
		s.QueueAttack(&aiPlunge, lowPlungeHitmark, lowPlungeHitmark)
		return flat.AbilAnim(lowPlungeFrames, lowPlungeHitmark, action.PlungeAttackState)
	}

	// skill
	landed := flat.Fn(func(int) {
		exit()
		c.DeleteStatus(falling)
		s.SetSwapCD(0)
	})
	c.Skill = func(p flat.Params) flat.Anim {
		switch {
		case ns.HasBlessing() && p["hold"] == 1:
			c.DeleteStatus(falling)
			fall(p)
			s.QueueAttack(&aiSkillPlunge, skillCancelPlungeHitmark, skillCancelPlungeHitmark)
			s.After(landed, 0, skillCancelPlungeHitmark)
			return flat.AbilAnim(skillCancelPlungeFrames, skillCancelPlungeFrames[action.ActionDash], action.PlungeAttackState)
		case ns.HasBlessing():
			exit()
			return flat.AbilAnim(skillCancelFrames, skillCancelFrames[action.ActionLowPlunge], action.SkillState)
		}
		st.particles = false
		ns.Enter(80, -1)
		st.src = s.F
		s.After(drain, s.F, 4)
		st.stamF = s.LastStamUse()
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	field := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.0))
	aiBurst := hit("Compound Sedation Field", attacks.AttackTagElementalBurst, attacks.ICDTagNone, burstDmg[c.TalentBurst()], field)
	aiBurst.ExtraTag = attacks.AttackTagNightsoul
	aiMark := hit("Sedation Mark", attacks.AttackTagElementalBurst, attacks.ICDTagIfaSedationMark, burstMark[c.TalentBurst()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.5)))
	aiMark.ExtraTag = attacks.AttackTagNightsoul
	aiMark.ICDGroup = attacks.ICDGroupIfaSedationMark
	kinds := [...]attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
	mark := flat.Fn(func(int) {
		for _, e := range kinds {
			if s.AuraContains(e) {
				ai := aiMark
				ai.Element = e
				s.QueueAttack(&ai, sedationMarkHitmark, sedationMarkHitmark)
				return
			}
		}
	})
	afterBurst := func(next action.Action) int {
		if ns.HasBlessing() {
			return burstFramesNS[next]
		}
		return burstFramesGrounded[next]
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.After(mark, 0, burstHitmark)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: c4, Dur: 15 * 60, Hitlag: true, Stat: attributes.EM, Val: 100})
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		return flat.Anim{
			Fn:       afterBurst,
			Length:   burstFramesGrounded[action.InvalidAction],
			CanQueue: burstFramesNS[action.ActionDash],
			State:    action.BurstState,
		}
	}

	return func() {
		if asc >= 1 {
			most := 150.0
			if cons >= 2 {
				most += 50
			}
			a1 := func(ai *flat.Info) float64 {
				per := 0.0
				switch ai.AttackTag {
				case attacks.AttackTagSwirlPyro, attacks.AttackTagSwirlHydro, attacks.AttackTagSwirlElectro, attacks.AttackTagSwirlCryo, attacks.AttackTagECDamage:
					per = 0.015
				case attacks.AttackTagReactionLunarCharge, attacks.AttackTagDirectLunarCharged:
					per = 0.002
				case attacks.AttackTagReactionStellarSwirl, attacks.AttackTagDirectStellarSwirl:
					per = 0.0024
				default:
					return 0
				}
				if !ns.HasBlessing() {
					return 0
				}
				n := s.NightsoulPoints()
				if cons >= 2 {
					n += max(n-60, 0) * 4
				}
				return per * min(n, most)
			}
			k := s.Key("ifa-a1")
			for _, x := range s.Chars {
				x.AddReactBonusMod(k, -1, false, a1)
			}
		}
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) {
				c.AddStatMod(flat.StatMod{Key: a4, Dur: 10 * 60, Hitlag: true, Stat: attributes.EM, Val: 80})
			})
		}
	}
}
