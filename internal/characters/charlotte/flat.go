package charlotte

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

func init() { flat.RegisterChar(keys.Charlotte, newFlat, "26e128de806d0074") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 6, 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		c2, c4        int
		photo         bool // the heal that goes on is one that c1 looks at
		heal, healDot float64
		snap          attributes.Stats
	}{})
	var (
		thornICD = s.Key(arkheIcdKeys)
		press    = s.Key(skillPressMarkKey)
		hold     = s.Key(skillHoldMarkKey)
		mark     = s.EnemyTag(s.Key(skillMarkKey))
		c1K      = s.Key(c1StatusKey)
		c2K      = s.Key("charlotte-c2")
		c6ICD    = s.Key(c6IcdKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("charlotte %v[%v=%v]", a, k, v)
			}
		}
	}
	cryo := func(name string, tag attacks.AttackTag, icd attacks.ICDTag, mult float64) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       name,
			AttackTag:  tag,
			ICDTag:     icd,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       mult,
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = cryo(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attack[n][c.TalentAttack()])
		normals[n].At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, attackRadius[n]))
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackEarliestCancel[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := cryo("Charge Attack", attacks.AttackTagExtra, attacks.ICDTagNone, charge[c.TalentAttack()])
	aiCharge.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, chargeRadius))
	aiThorn := cryo("Spiritbreath Thorn ("+c.Base.Key.String()+")", attacks.AttackTagExtra, attacks.ICDTagNone, arkhe[c.TalentAttack()])
	aiThorn.StrikeType, aiThorn.Durability, aiThorn.IgnoreInfusion = attacks.StrikeTypePierce, 0, true
	aiThorn.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, arkheRadius))
	thorn := flat.Fn(func(int) {
		if !c.StatusIsActive(thornICD) {
			c.AddStatus(thornICD, 6*60, true)
			s.QueueAttack(&aiThorn, 0, 0)
		}
	})
	charged := flat.Fn(func(int) {
		s.QueueAttack(&aiCharge, 0, 0)
		c.QueueTask(thorn, 0, 30)
	})
	var chargeFr [15][]int // by windup
	for w := range chargeFr {
		for _, x := range chargeFrames {
			chargeFr[w] = append(chargeFr[w], x-w)
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		windup := 0
		switch s.State() {
		case action.NormalAttackState:
			windup = 14
		case action.SkillState:
			if s.LastParams()["hold"] == 0 {
				windup = 8
			}
		case action.BurstState:
			windup = 3
		}
		c.QueueTask(charged, 0, chargeHitmark-windup)
		fr := chargeFr[windup]
		return flat.AbilAnim(fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	var c2 flat.CB
	if cons >= 2 {
		c2 = func(*flat.Hit) {
			if st.c2 == 3 {
				return
			}
			st.c2++
			c.AddStatMod(flat.StatMod{Key: c2K, Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.1 * float64(st.c2)})
		}
	}
	// a skill puts its mark on the enemy, the mark ticks until it is over or replaced
	marks := func(ai *flat.Info, on, off flat.Key, dur int) flat.CB {
		var tick flat.Fn
		tick = func(src int) {
			if int32(src) == *mark && s.EnemyStatusIsActive(on) {
				s.QueueAttack(ai, 0, 0)
				s.After(tick, src, 1.5*60)
			}
		}
		return func(*flat.Hit) {
			s.EnemyDeleteStatus(off)
			*mark = int32(s.F)
			s.EnemyStatus(on, dur, true)
			s.QueueEnemyTask(tick, s.F, 1.5*60)
		}
	}
	aiPressMark := cryo("Snappy Silhouette Mark", attacks.AttackTagElementalArt, attacks.ICDTagCharlotteMark, skillPressMark[c.TalentSkill()])
	aiPressMark.ICDGroup = attacks.ICDGroupCharlotteMark
	aiHoldMark := cryo("Focused Impression Mark", attacks.AttackTagElementalArt, attacks.ICDTagCharlotteMark, skillHoldMark[c.TalentSkill()])
	aiHoldMark.ICDGroup = attacks.ICDGroupCharlotteMark
	pressMark := marks(&aiPressMark, press, hold, 360+0.8*60)
	holdMark := marks(&aiHoldMark, hold, press, 720+0.9*60)
	aiPress := cryo("Framing: Freezing Point Composition", attacks.AttackTagElementalArt, attacks.ICDTagElementalArt, skillPress[c.TalentSkill()])
	aiPress.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, skillPressBoxX, skillPressBoxY))
	aiHold := cryo("Framing: Freezing Point Composition (Hold)", attacks.AttackTagElementalArt, attacks.ICDTagElementalArt, skillHold[c.TalentSkill()])
	aiHold.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{X: skillHoldOffsetX}, skillHoldBoxX, skillHoldBoxY))
	particle := func(n float64) flat.CB {
		return func(*flat.Hit) { s.QueueParticle(n, attributes.Cryo, c.ParticleDelay) }
	}
	pressBall, holdBall := particle(skillPressParticleCount), particle(skillHoldParticleCount)
	c.Skill = func(p flat.Params) flat.Anim {
		st.c2 = 0
		if p["hold"] == 0 {
			s.QueueAttack(&aiPress, 0, skillPressHitmark, pressBall, pressMark, c2)
			c.SetCDWithDelay(action.ActionSkill, skillPressCD, skillPressDelay)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
		}
		held := min(max(p["hold"], 1), 809)
		s.QueueAttack(&aiHold, 0, held+skillHoldHitmark, holdBall, holdMark, c2)
		c.SetCDWithDelay(action.ActionSkill, skillHoldCD, held+skillHoldHitmark-2)
		return flat.Anim{
			Fn:     func(next action.Action) int { return held + skillHoldFrames[next] },
			Length: held + skillHoldFrames[action.InvalidAction], CanQueue: held + skillHoldFrames[action.ActionBurst], State: action.SkillState,
		}
	}

	// burst
	lens := info.Point{X: burstOffsetX, Y: burstOffsetY}
	inside := s.Player().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), lens, burstHealRadius))
	aiBurst := cryo(burstInitialAbil, attacks.AttackTagElementalBurst, attacks.ICDTagNone, burst[c.TalentBurst()])
	aiBurst.Durability = 50
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), lens, burstAttackRadius))
	aiDot := cryo(burstDotAbil, attacks.AttackTagElementalBurst, attacks.ICDTagCharlotteKamera, burstDot[c.TalentBurst()])
	aiDot.ICDGroup, aiDot.At = attacks.ICDGroupCharlotteKamera, aiBurst.At
	heal := func(target int, amt, bonus float64) {
		st.photo = true
		s.Heal(c.Index, target, amt, bonus)
		st.photo = false
	}
	dot := flat.Fn(func(int) {
		s.QueueAttackWithSnap(&aiDot, &st.snap, c.Base.Level, 0)
		if inside {
			heal(s.Active(), st.healDot, st.snap[attributes.Heal])
		}
	})
	start := flat.Fn(func(int) {
		heal(-1, st.heal, st.snap[attributes.Heal])
		for _, f := range burstTickFrames {
			s.After(dot, 0, f-burstStart)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.Snapshot(&aiBurst, &st.snap)
		atk, t := st.snap.TotalATK(), c.TalentBurst()
		st.heal = burstInitialHealFlat[t] + atk*burstInitialHealPer[t]
		st.healDot = burstDotHealFlat[t] + atk*burstDotHealPer[t]
		s.QueueAttack(&aiBurst, 0, burstStart)
		s.After(start, 0, burstStart)
		c.ConsumeEnergy(burstConsumeDelay)
		c.SetCD(action.ActionBurst, burstCD)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		// a1 needs a second enemy: the fight ends when this one dies
		if asc >= 4 {
			fontaine, others := 0, 0
			for _, x := range s.Chars {
				switch {
				case x == c:
				case x.Ref.CharZone == info.ZoneFontaine:
					fontaine++
				default:
					others++
				}
			}
			s.StatMods("charlotte-a4", -1, false, []attributes.Stat{attributes.Heal, attributes.CryoP}, func(i int) float64 {
				return [...]float64{0.05 * float64(fontaine), 0.05 * float64(others)}[i]
			})(c)
		}
		if cons >= 1 {
			var tick flat.Fn
			tick = func(i int) {
				x := s.Chars[i]
				if x.StatusIsActive(c1K) {
					s.Heal(c.Index, i, c.TotalAtk()*0.8, c.Stat(attributes.Heal))
					x.QueueTask(tick, i, 2*60)
				}
			}
			s.OnHeal(func(h flat.Healed) {
				x := s.Chars[h.Target]
				if !st.photo || x.StatusIsActive(c1K) {
					return
				}
				x.AddStatus(c1K, 6*60, true)
				st.photo = false
				tick(h.Target)
				st.photo = true
			})
		}
		if cons >= 4 {
			again := flat.Fn(func(int) { st.c4 = 0 })
			s.OnEnemyHit(func(h *flat.Hit) {
				if st.c4 == 5 || h.Abil != burstInitialAbil && h.Abil != burstDotAbil || !s.EnemyStatusIsActive(press) && !s.EnemyStatusIsActive(hold) {
					return
				}
				if st.c4 == 0 {
					s.After(again, 0, 1200)
				}
				h.Stats[attributes.DmgP] += 0.1
				c.AddEnergy(2)
				st.c4++
			})
		}
		if cons >= 6 {
			pos := s.Target().Pos()
			ai := cryo("A Summation of Interest (C6)", attacks.AttackTagElementalBurst, attacks.ICDTagNone, 1.8)
			ai.HitlagFactor, ai.CanBeDefenseHalted, ai.IsDeployable = 0.02, true, true
			ai.At = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, c6AttackRadius))
			near := s.Player().IsWithinArea(combat.NewCircleHitOnTarget(pos, nil, c6HealRadius))
			c6 := flat.Fn(func(int) {
				s.QueueAttack(&ai, 0, 0)
				if near {
					heal(s.Active(), c.TotalAtk()*0.42, c.Stat(attributes.Heal))
				}
			})
			s.OnEnemyDamage(func(h *flat.Hit) {
				if c.StatusIsActive(c6ICD) || !s.EnemyStatusIsActive(hold) || h.ActorIndex != s.Active() ||
					h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
					return
				}
				c.AddStatus(c6ICD, 6*60, true)
				s.After(c6, 0, 14)
			})
		}
	}
}
