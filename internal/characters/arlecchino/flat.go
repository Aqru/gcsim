package arlecchino

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Arlecchino, newFlat, "4072c8967543c262") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 15, 7
	c.FreeCharge = true
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		debt, debtMax float64
		healing       bool
	}{})
	var (
		masked      = s.Key(naBuffKey)
		consumeICD  = s.Key(bondConsumeICDKey)
		c2ICD       = s.Key(c2IcdKey)
		c4ICD       = s.Key(c4IcdKey)
		c6ICD       = s.Key(c6IcdKey)
		c6Mod       = s.Key(c6Key)
		partICD     = s.Key(particleICDKey)
		limit       = s.Key(directiveLimitKey)
		mark        = s.Key(directiveKey)
		level       = s.EnemyTag(mark)
		source      = s.EnemyTag(s.Key(directiveSrcKey))
		firstLevel  = int32(1)
		errEarly    = errors.New("arlecchino: cannot early cancel charged attack")
		errOffField = errors.New("arlecchino: not on field")
	)
	if cons >= 2 && asc >= 1 {
		firstLevel = 2
	}
	c.NoHeal = func(float64) bool {
		own := st.healing
		st.healing = false // only this heal is her own: one that an effect answers it with comes before it is over
		return !own
	}
	c.Invalid = func(a action.Action) error {
		if s.Active() != c.Index && a != action.ActionSwap {
			return errOffField
		}
		if _, last := s.LastAction(); last == action.ActionCharge && s.LastParams()["early_cancel"] > 0 && a != action.ActionDash && a != action.ActionJump {
			return errEarly
		}
		return nil
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionCharge || k != "early_cancel" {
				flat.Refuse("arlecchino %v[%v]", a, k)
			}
		}
	}
	s.OnDebt(func(char int, _ float64) {
		if char != c.Index {
			return
		}
		if c.Debt() >= c.MaxHP()*0.3 {
			c.AddStatus(masked, -1, false)
		} else {
			c.DeleteStatus(masked)
		}
	})

	// the plunge under the burst of Xianyun
	talent := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionBurst], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[talent]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionAttack], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[talent]},
		Touch:   collision[talent],
		TouchAt: collisionHitmark,
		TouchY:  1,
		Change: func(ai *flat.Info) flat.CB {
			if c.StatusIsActive(masked) {
				ai.Element, ai.IgnoreInfusion = attributes.Pyro, true
			}
			return nil
		},
	})

	// attack
	var normals [normalHitNum][]flat.Info
	var masks [normalHitNum][]*flat.Pattern
	for n := range attack {
		for i, mult := range attack[n] {
			at := func(k int) *flat.Pattern {
				off := info.Point{X: attackOffsets[n][i][0], Y: attackOffsets[n][i][1]}
				b := attackHitboxes[k][n][i]
				if len(b) == 1 {
					return s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), off, b[0], attackFanAngles[n][i]))
				}
				return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), off, b[0], b[1]))
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attackStrikeTypes[n][i],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at(0),
			})
			masks[n] = append(masks[n], at(1))
		}
	}
	bond := masque[c.TalentAttack()]
	if cons >= 1 {
		bond += 1.0
	} else {
		bond += 0.0
	}
	consume := func(*flat.Hit) {
		if !c.StatusIsActive(masked) || c.StatusIsActive(consumeICD) {
			return
		}
		c.AddStatus(consumeICD, 2, true)
		c.AddDebt(-0.075 * c.Debt())
		c.ReduceCD(action.ActionSkill, 0.8*60)
	}
	strike := flat.Fn(func(x int) {
		n, i := x>>2, x&3
		ai := normals[n][i]
		if c.NormalCounter == 3 && i == 0 { // gcsim looks at the next attack here
			ai.HitlagFactor = 0
		}
		if c.StatusIsActive(masked) {
			ai.At = masks[n][i]
			ai.Element = attributes.Pyro
			ai.IgnoreInfusion = true
			ai.FlatDmg += bond * c.Debt() / c.MaxHP() * c.TotalAtk()
		}
		s.QueueAttack(&ai, 0, 0, consume)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(strike, n<<2|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// directives
	aiC2 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Balemoon Bloodfire (C2)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       9.00,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 3}, 6.5)),
	}
	near := len(s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 3.0}, 6.5), nil)) > 0
	absorb := flat.Fn(func(int) {
		if !near || !s.EnemyStatusIsActive(mark) {
			return
		}
		lv := *level
		debt := directiveScaling[lv] * c.MaxHP()
		if c.StatusIsActive(limit) {
			debt = min(st.debtMax-st.debt, debt)
		}
		if debt > 0 {
			st.debt += debt
			c.AddDebt(debt)
		}
		*level, *source = 0, 0
		s.EnemyDeleteStatus(mark)
		if cons >= 4 && !c.StatusIsActive(c4ICD) {
			c.AddStatus(c4ICD, 10*60, true)
			c.ReduceCD(action.ActionBurst, 2*60)
			c.AddEnergy(15)
		}
		if lv >= 2 && cons >= 2 && asc >= 1 && !c.StatusIsActive(c2ICD) {
			c.AddStatus(c2ICD, 10*60, true)
			s.QueueAttack(&aiC2, 50, 50)
		}
	})

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		HitlagHaltFrames:   0.02,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		Mult:               charge[c.TalentAttack()],
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 0.9}, 4)),
	}
	thrust := flat.Fn(func(int) {
		ai := aiCharge
		if c.StatusIsActive(masked) {
			ai.Element = attributes.Pyro
			ai.IgnoreInfusion = true
		}
		s.QueueAttack(&ai, 0, 0)
	})
	var charges, early [2]flat.Anim
	for i, windup := range [2]int{0, 12} {
		charges[i] = flat.Anim{
			Fn:       func(next action.Action) int { return chargeFrames[next] - windup },
			Length:   chargeFrames[action.InvalidAction] - windup,
			CanQueue: chargeHitmark - windup,
			State:    action.ChargeAttackState,
		}
		early[i] = flat.Anim{
			Fn:       func(action.Action) int { return 13 - windup },
			Length:   chargeHitmark - 1,
			CanQueue: 13 - windup,
			State:    action.ChargeAttackState,
		}
	}
	c.Charge = func(p flat.Params) flat.Anim {
		i, windup := 0, 0
		if s.State() == action.NormalAttackState {
			i, windup = 1, 12
		}
		c.QueueTask(absorb, 0, 12-windup)
		if p["early_cancel"] > 0 {
			return early[i]
		}
		c.QueueTask(thrust, 0, chargeHitmark-windup)
		return charges[i]
	}

	// skill
	aiSpike := flat.Info{
		ActorIndex: c.Index,
		Abil:       "All is Ash (Spike)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupArlecchinoElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skillSpike[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 0.5)),
	}
	aiSigil := aiSpike
	aiSigil.Abil = "Blood Debt Directive"
	aiSigil.Mult = skillSigil[c.TalentSkill()]
	aiSigil.At = nil
	aiCleave := aiSpike
	aiCleave.Abil = "All is Ash (Cleave)"
	aiCleave.ICDTag, aiCleave.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
	aiCleave.CanBeDefenseHalted = true
	aiCleave.Mult = skillFinal[c.TalentSkill()]
	aiCleave.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), info.Point{Y: 4.5}, 6))
	var tick flat.Fn
	tick = func(x int) {
		src, count := x>>2, x&3
		if *source != int32(src) || !s.EnemyStatusIsActive(mark) {
			return
		}
		s.QueueAttack(&aiSigil, 0, 0)
		if count > 1 {
			s.QueueEnemyTask(tick, src<<2|(count-1), 5*60)
		}
	}
	upgrade := flat.Fn(func(src int) {
		if *level == 1 && *source == int32(src) {
			*level = 2
		}
	})
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.3*60, false)
			s.QueueParticle(5, attributes.Pyro, c.ParticleDelay)
		}
	}
	directive := func(*flat.Hit) {
		s.EnemyStatus(mark, 30*60, true)
		*source, *level = int32(s.F), firstLevel
		s.QueueEnemyTask(tick, s.F<<2|2, 5*60)
		if asc >= 1 {
			s.QueueEnemyTask(upgrade, s.F, 5*60)
		}
	}
	newLimit := flat.Fn(func(int) {
		c.AddStatus(limit, 35*60, true)
		st.debtMax, st.debt = 1.45*c.MaxHP(), 0
	})
	c6 := flat.Fn(func(int) {
		if cons < 6 || c.StatusIsActive(c6ICD) {
			return
		}
		c.AddStatus(c6ICD, 15*60, true)
		c.AddAttackMod(c6Mod, 20*60, true, func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagElementalBurst, attacks.AttackTagNormal:
				h.Stats[attributes.CR] += 0.1
				h.Stats[attributes.CD] += 0.7
			}
		})
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSpike, spikeHitmark, spikeHitmark)
		s.QueueAttack(&aiCleave, finalHitmark, finalHitmark, particle, directive)
		c.QueueTask(newLimit, 0, finalHitmark+1)
		c.SetCDWithDelay(action.ActionSkill, 30*60, 16)
		c.QueueTask(c6, 0, finalHitmark)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Balemoon Rising",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 6}, 6.5)),
	}
	reset := flat.Fn(func(int) { c.ResetCD(action.ActionSkill) })
	rise := flat.Fn(func(int) {
		ai := aiBurst
		if cons >= 6 {
			ai.FlatDmg += c.TotalAtk() * 7.0 * c.Debt() / c.MaxHP()
		}
		s.QueueAttack(&ai, 0, 0)
	})
	heal := flat.Fn(func(int) {
		st.healing = true
		s.Heal(c.Index, c.Index, 1.5*c.Debt()+1.5*c.TotalAtk(), c.Stat(attributes.Heal))
		st.healing = false
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(absorb, 0, 22)
		c.QueueTask(reset, 0, 107)
		c.QueueTask(rise, 0, burstHitmarks)
		c.QueueTask(heal, 0, 123)
		c.SetCDWithDelay(action.ActionBurst, 15*60, 0)
		c.ConsumeEnergy(12)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}
	return func() {
		c.AddStatMod(flat.StatMod{Key: s.Key("arlecchino-passive"), Dur: -1, Stat: attributes.PyroP, Val: 0.4})
	}
}
