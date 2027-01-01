package diona

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Diona, newFlat, "aa0621cbd3bf485c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	rev := c.Switch("revelation")
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		travel      int
		src, shdSrc int
		shieldHP    float64
		heal        float64
		snap        attributes.Stats
	}{})
	var (
		q        = s.PublicStatus("diona-q")
		c6EM     = s.Key("diona-c6")
		c6Heal   = s.Key("diona-c6-healbonus")
		c6SSC    = s.Key("diona-revelation-c6-ssc")
		c6SSW    = s.Key("diona-revelation-c6-ssw")
		revSkill = s.Key(revelationSkillKey)
		revICD   = s.Key(revelationICDKey)
		field    = s.PolestarField()
		swirl    = s.RadianceSwirl()
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v <= 20 && (a == action.ActionAttack || a == action.ActionAim || a == action.ActionSkill):
			case a == action.ActionSkill && k == "hold":
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("diona %v[%v=%v]", a, k, v)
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
			Mult:       auto[n][c.TalentAttack()],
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
	burstAP := combat.NewCircleHit(s.Player(), s.Target(), nil, 6.5)
	inside := s.Ref.Combat.Player().IsWithinArea(combat.NewCircleHitOnTarget(burstAP.Shape.Pos(), nil, 7))
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		ICDTag:               attacks.ICDTagExtraAttack,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Cryo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		fr, m := aimedFrames[hold], aimedHitmarks[hold]
		if cons >= 4 && s.StatusDuration(q) > 0 && inside && hold == attacks.AimParamLv1 {
			ai.Abil = "Fully-Charged Aimed Shot (C4)"
			fr, m = aimedC4Frames, aimedC4Hitmark
		}
		s.QueueAttack(&ai, m, m+travelOf(p))
		return flat.AbilAnim(fr, m, action.AimState)
	}

	// skill
	aiPaw := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Icy Paw",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       paw[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.5)),
	}
	particle := func(*flat.Hit) {
		if s.Rand.Float64() < 0.8 {
			s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
		}
	}
	dur := int(pawDur[c.TalentSkill()] * 60)
	guard := func(*flat.Hit) {
		x := flat.Shield{Type: shield.DionaSkill, Owner: c.Index, Target: -1, Ele: attributes.Cryo, HP: st.shieldHP, Expires: s.F + dur}
		if old := s.ShieldOf(shield.DionaSkill); old != nil {
			x = *old
			if st.shdSrc != st.src {
				x.HP = st.shieldHP
				x.Expires += dur
			}
			x.Expires += dur
		}
		st.shdSrc = st.src
		x.Expires = min(x.Expires, s.F+dur*5)
		s.AddShield(x)
	}
	setCD := flat.Fn(func(cd int) {
		c.SetCD(action.ActionSkill, cd)
		if rev {
			c.AddStatus(revSkill, 20*60, true)
		}
	})
	extra := 1.0
	if cons >= 2 {
		extra += 0.15
	}
	c.Skill = func(p flat.Params) flat.Anim {
		st.travel = travelOf(p)
		m, n, bonus, cd := skillPressHitmark, 2, 1.0, 360
		if p["hold"] == 1 {
			m, n, bonus, cd = skillHoldHitmark, 5, 1.75, 900
		}
		st.shieldHP = (pawShieldPer[c.TalentSkill()]*c.MaxHP() + pawShieldFlat[c.TalentSkill()]) * bonus
		st.shieldHP *= extra
		st.src = s.F
		for i := range n {
			s.QueueAttack(&aiPaw, 0, st.travel+m-5+i, guard, particle)
		}
		c.QueueTask(setCD, cd, m)
		if n == 5 {
			return flat.AbilAnim(skillHoldFrames, skillHoldHitmark, action.SkillState)
		}
		return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Signature Mix (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3)),
	}
	aiTick := aiBurst
	aiTick.Abil = "Signature Mix (Tick)"
	aiTick.Mult = burstDot[c.TalentBurst()]
	aiTick.At = s.Pattern(burstAP)
	tick := flat.Fn(func(int) {
		s.QueueAttackWithSnap(&aiTick, &st.snap, c.Base.Level, 0)
		if inside {
			s.Heal(c.Index, s.Active(), st.heal, st.snap[attributes.Heal])
		}
	})
	healBonus := func() float64 { return 0.3 }
	ssc := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagDirectStellarConduct || ai.AttackTag == attacks.AttackTagSuperconductDamage {
			return 0.4
		}
		return 0
	}
	ssw := func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl, attacks.AttackTagSwirlCryo:
			return 0.4
		}
		return 0
	}
	c6 := flat.Fn(func(int) {
		if !inside {
			return
		}
		x := s.ActiveChar()
		if x.HPRatio() > 0.5 {
			x.AddStatMod(flat.StatMod{Key: c6EM, Dur: 120, Hitlag: true, Stat: attributes.EM, Val: 200})
		} else {
			x.AddHealBonusMod(c6Heal, 120, true, healBonus)
		}
		if !rev {
			return
		}
		if c.StatusIsActive(field) {
			x.AddReactBonusMod(c6SSC, 120, true, ssc)
		} else if c.StatusIsActive(swirl) {
			x.AddReactBonusMod(c6SSW, 120, true, ssw)
		}
	})
	start := flat.Fn(func(int) {
		for i := range 6 {
			s.After(tick, 0, 120+i*120)
		}
		if cons >= 6 {
			for i := 30; i <= 750; i += 30 {
				s.After(c6, 0, i)
			}
		}
	})
	c1Energy := flat.Fn(func(int) { c.AddEnergy(15) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, 0, burstStart)
		c.Snapshot(&aiTick, &st.snap)
		st.heal = burstHealPer[c.TalentBurst()]*c.MaxHP() + burstHealFlat[c.TalentBurst()]
		s.StatusAdd(q, 750+burstStart)
		s.After(start, 0, burstStart)
		if cons >= 1 {
			s.After(c1Energy, 0, burstStart+750)
		}
		c.SetCDWithDelay(action.ActionBurst, 1200, 41)
		c.ConsumeEnergy(43)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	c2, c6HP := s.Key("diona-c2"), s.Key("diona-c6-revelation")
	return func() {
		aiRev := aiPaw
		aiRev.Abil = "Icy Paw (Revelation)"
		if rev {
			s.OnReact(func(*flat.Hit) {
				if !c.StatusIsActive(revSkill) || c.StatusIsActive(revICD) {
					return
				}
				c.AddStatus(revICD, 3.5*60, true)
				for i := range 3 {
					s.QueueAttack(&aiRev, 0, st.travel+i)
				}
			}, flat.StellarSwirl, flat.SwirlCryo, flat.Superconduct, flat.StellarConduct)
		}
		if asc >= 1 {
			s.AddStamPercentMod(func(action.Action) float64 {
				if s.ShieldOf(shield.DionaSkill) != nil {
					return -0.1
				}
				return 0
			})
		}
		if cons >= 2 {
			c.AddAttackMod(c2, -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt {
					h.Stats[attributes.DmgP] += .15
				}
			})
		}
		if cons >= 6 && rev {
			c.AddStatMod(flat.StatMod{Key: c6HP, Dur: -1, Stat: attributes.HPP, Val: .25})
		}
	}
}
