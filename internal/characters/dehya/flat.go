package dehya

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

func init() { flat.RegisterChar(keys.Dehya, newFlat, "8f023a148f16b20f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 22, 22
	cons, asc := c.Cons, c.Base.Ascension
	for _, x := range s.Ref.Player.Chars() {
		if x.Base.Key == keys.HuTao && x.Base.Cons >= 6 && asc >= 4 {
			flat.Refuse("dehya with hutao's C6") // one takes the listener of the other
		}
	}
	st := flat.Keep(s, &struct {
		recast, c2, queued, own, near bool
		saved, icd, counter, src, c6  int
		blood                         float64
		dot                           flat.Info
		snap                          attributes.Stats
	}{})
	var (
		q      = s.Key(burstKey)
		kick   = s.Key(kickKey)
		field  = s.Key(dehyaFieldKey)
		icd    = s.Key(skillICDKey)
		blood  = s.Key(skillSelfDoTStatus)
		window = s.Key(jumpKickWindowKey)
		a1ICD  = s.Key(a1ICDKey)
		a1Less = s.Key(a1ReductionKey)
		a4ICD  = s.Key(a4ICDKey)
		c4ICD  = s.Key(c4ICDKey)
		c6ICD  = s.Key(c6ICDKey)
	)
	fighting := func() bool { return c.StatusIsActive(q) || c.StatusIsActive(kick) }
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && (c.StatusIsActive(field) && !st.recast || fighting())
	}
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("dehya %v with parameters", a)
		}
	}
	flatE, flatQ := 0.0, 0.0
	if cons >= 1 {
		flatE, flatQ = 0.036, 0.06
	}

	// skill
	area := func(y float64) (at info.Point, near bool) {
		at = info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: y}, s.Player().Direction())
		return at, s.Target().IsWithinArea(combat.NewCircleHitOnTarget(at, nil, 10))
	}
	at, near := area(0.8)
	atRecast, nearRecast := area(0.5)
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Molten Inferno",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   50,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(at, nil, 5)),
	}
	aiRecast := aiSkill
	aiRecast.Abil = "Ranging Flame"
	aiRecast.Mult = skillReposition[c.TalentSkill()]
	aiRecast.HitlagHaltFrames = 0.02 * 60
	aiRecast.HitlagFactor = 0.01
	aiRecast.At = s.Pattern(combat.NewCircleHitOnTarget(atRecast, nil, 6))
	aiDot := flat.Info{
		ActorIndex:       c.Index,
		Abil:             skillDoTAbil,
		AttackTag:        attacks.AttackTagElementalArt,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Pyro,
		Durability:       25,
		Mult:             skillDotAtk[c.TalentSkill()],
		HitlagHaltFrames: 0.02 * 60,
		HitlagFactor:     0.01,
		IsDeployable:     true,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4.5)),
	}
	addField := flat.Fn(func(dur int) {
		c.AddStatus(field, dur, false)
		st.dot = aiDot
		st.dot.FlatDmg = (flatE + skillDotHP[c.TalentSkill()]) * c.MaxHP()
		c.Snapshot(&st.dot, &st.snap)
	})
	noField := flat.Fn(func(int) { c.DeleteStatus(field) })
	pickUp := flat.Fn(func(int) {
		if asc >= 1 && !c.StatusIsActive(a1ICD) {
			c.AddStatus(a1ICD, 2*60, true)
			c.AddStatus(a1Less, a1ReductionDuration, true)
		}
		st.icd = c.StatusDuration(icd)
		st.saved = c.StatusDuration(field) + sanctumPickupExtension
		s.After(noField, 0, 1)
	})
	moved := flat.Fn(func(int) {
		if cons >= 2 {
			st.saved += 360
		}
		addField(st.saved)
	})
	// burst
	var onC4, onC6 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if c.StatusIsActive(c4ICD) {
				return
			}
			c.AddStatus(c4ICD, 12, true)
			c.AddEnergy(1.5)
			s.Heal(c.Index, c.Index, 0.025*c.MaxHP(), c.Stat(attributes.Heal))
		}
	}
	if cons >= 6 {
		onC6 = func(h *flat.Hit) {
			if !h.Crit || st.c6 == 4 || c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 12, true)
			st.c6++
			c.ExtendStatus(q, 30)
		}
	}
	aiPunch := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Flame-Mane's Fist",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   50,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burstPunchAtk[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -2.8}, 5, 7.8)),
	}
	aiKick := aiPunch
	aiKick.Abil = "Incineration Drive"
	aiKick.ICDTag = attacks.ICDTagNone
	aiKick.PoiseDMG = 100
	aiKick.Mult = burstKickAtk[c.TalentBurst()]
	aiKick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 6.5))
	putBack := flat.Fn(func(dur int) {
		c.AddStatus(icd, st.icd, false)
		addField(dur)
	})
	doKick := flat.Fn(func(src int) {
		if src != st.src || s.Active() != c.Index {
			return
		}
		ai := aiKick
		ai.FlatDmg = (flatQ + burstKickHP[c.TalentBurst()]) * c.MaxHP()
		s.QueueAttack(&ai, 0, 0, onC4)
		if dur := st.saved; dur > 0 {
			st.saved = 0
			s.After(putBack, dur, 1)
		}
	})
	var punch flat.Fn
	punch = func(src int) {
		if st.src != src || s.Active() != c.Index {
			return
		}
		ai := aiPunch
		ai.FlatDmg = (flatQ + burstPunchHP[c.TalentBurst()]) * c.MaxHP()
		s.QueueAttack(&ai, 0, 0, onC4, onC6)
		st.src++
		if !c.StatusIsActive(q) {
			c.AddStatus(kick, burstKickHitmark, true)
			s.After(doKick, st.src, burstKickHitmark)
			return
		}
		st.counter++
		s.After(punch, st.src, burstPunchSlowHitmark)
	}
	still := func(n int, state action.AnimationState) flat.Anim {
		return flat.Anim{Fn: func(action.Action) int { return n }, Length: n, CanQueue: n, State: state}
	}
	var punches []flat.Anim
	for _, m := range punchHitmarks {
		punches = append(punches, still(m, action.Idle))
	}
	kickAnim := flat.Anim{Frames: kickFrames, Length: kickFrames[action.ActionAttack], CanQueue: kickFrames[action.ActionSwap], State: action.Idle}
	burstAction := func() (flat.Anim, bool) {
		st.src++
		if c.StatusIsActive(kick) {
			s.After(doKick, st.src, burstKickHitmark)
			return kickAnim, true
		}
		if c.StatusIsActive(q) {
			s.After(punch, st.src, punchHitmarks[st.counter])
			return punches[st.counter], true
		}
		return flat.Anim{}, false
	}
	start := flat.Fn(func(int) {
		st.src, st.counter = 0, 0
		c.AddStatus(q, burstDuration, true)
		punch(0)
	})
	burstAnim := still(burstPunch1Hitmark, action.BurstState)
	c.Burst = func(flat.Params) flat.Anim {
		st.c6, st.saved = 0, 0
		if c.StatusIsActive(field) {
			pickUp(0)
		}
		s.After(start, 0, burstPunch1Hitmark)
		c.ConsumeEnergy(15)
		c.SetCDWithDelay(action.ActionBurst, 18*60, 1)
		return burstAnim
	}

	// dash and jump
	dash, jump := c.Dash, c.Jump
	length := c.DashLength()
	var dashes [2]flat.Anim // the second one while the burst lasts
	for i, n := range [...]int{length, burstDashDuration} {
		dashes[i] = flat.Anim{Fn: func(next action.Action) int {
			if c.StatusIsActive(q) && next == action.ActionJump {
				return n
			}
			return length
		}, Length: length, CanQueue: n, State: action.DashState}
	}
	c.Dash = func(p flat.Params) flat.Anim {
		dash(p)
		if c.StatusIsActive(q) {
			c.AddStatus(window, jumpKickWindowDuration, false)
			return dashes[1]
		}
		return dashes[0]
	}
	errJump := errors.New("can't jump cancel burst kick")
	c.Jump = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(q) && c.StatusIsActive(window) {
			st.src++
			c.DeleteStatus(window)
			s.After(doKick, st.src, burstKickHitmark)
			return kickAnim
		}
		if c.StatusIsActive(kick) {
			s.Fail(errJump)
			return flat.Anim{}
		}
		if c.StatusIsActive(q) {
			st.src = -1
			c.DeleteStatus(q)
			if dur := st.saved; dur > 0 {
				st.saved = 0
				addField(dur)
			}
		}
		return jump(p)
	}

	c.Skill = func(flat.Params) flat.Anim {
		if a, ok := burstAction(); ok {
			return a
		}
		again := c.StatusIsActive(field)
		if again && !st.recast {
			st.recast = true
			ai := aiRecast
			ai.FlatDmg = flatE * c.MaxHP()
			pickUp(0)
			c.AddStatus(icd, skillRecastHitmark+st.icd, false)
			st.near = nearRecast
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, skillRecastHitmark)
			s.After(moved, 0, skillRecastHitmark+1)
			return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionSwap], action.SkillState)
		}
		st.recast, st.c2 = false, false
		ai := aiSkill
		ai.FlatDmg = flatE * c.MaxHP()
		c.Snapshot(&ai, &st.snap)
		st.near = near
		s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, skillHitmark)
		c.AddStatus(icd, skillHitmark+1, false)
		if again {
			s.After(pickUp, 0, skillHitmark-1)
		}
		s.After(addField, dehyaFieldDuration, skillHitmark+1)
		c.SetCDWithDelay(action.ActionSkill, 20*60, 18)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           attackPoiseDMG[n],
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		if a, ok := burstAction(); ok {
			return a
		}
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	return func() {
		s.OnSwap(func(int, int) {
			if !fighting() {
				return
			}
			c.DeleteStatus(q)
			if dur := st.saved; dur > 0 {
				st.saved = 0
				c.QueueTask(addField, dur, burstKickHitmark)
			}
		})

		aiBlood := flat.Info{ActorIndex: c.Index}
		var bleed flat.Fn
		bleed = func(int) {
			if !c.StatusIsActive(blood) {
				st.queued = false
				return
			}
			c.QueueTask(bleed, 0, skillSelfDoTInterval)
			if s.Active() == c.Index && s.State() == action.BurstState {
				return
			}
			dmg := st.blood * skillSelfDoTRatio
			st.blood = max(st.blood-dmg, 0)
			if c.StatusIsActive(a1Less) {
				dmg *= 1 - a1ReductionMult
			}
			var none attributes.Stats
			c.Snapshot(&aiBlood, &none) // forgets the buffs that are over
			st.own = true
			s.HurtSelf(c, dmg, attributes.Physical)
			st.own = false
		}
		s.OnPreHPDrain(func(d flat.Drained) float64 {
			if !d.External || d.Amount <= 0 || !c.StatusIsActive(field) || st.own || st.blood >= 2*c.MaxHP() {
				return d.Amount
			}
			less := d.Amount * skillMitigation[c.TalentSkill()]
			st.blood += less
			c.AddStatus(blood, skillSelfDoTDuration, true)
			if !st.queued {
				st.queued = true
				c.QueueTask(bleed, 0, skillSelfDoTStart)
			}
			return max(d.Amount-less, 0)
		})

		noC2 := flat.Fn(func(int) { st.c2 = false })
		s.OnEnemyDamage(func(h *flat.Hit) {
			if !c.StatusIsActive(field) || c.StatusIsActive(icd) || h.Dmg == 0 || !st.near {
				return
			}
			c.AddStatus(icd, 2.5*60, false)
			s.QueueAttackWithSnap(&st.dot, &st.snap, c.Base.Level, 2)
			if st.c2 {
				s.After(noC2, 0, 3)
			}
			s.QueueParticle(1, attributes.Pyro, c.ParticleDelay)
		})

		if asc >= 4 {
			heal := func(part float64) { s.Heal(c.Index, c.Index, part*c.MaxHP(), c.Stat(attributes.Heal)) }
			var more flat.Fn
			more = func(n int) {
				if n < 5 {
					heal(a4DoTHealRatio)
					c.QueueTask(more, n+1, a4DoTHealInterval)
				}
			}
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount <= 0 || c.HPRatio() >= a4Threshold || c.StatusIsActive(a4ICD) {
					return
				}
				c.AddStatus(a4ICD, 20*60, true)
				heal(a4InitialHealRatio)
				c.QueueTask(more, 0, a4DoTHealInterval)
			})
		}
		if cons >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key("dehya-c1"), Dur: -1, Stat: attributes.HPP, Val: 0.2})
		}
		if cons >= 2 {
			c.AddAttackMod(s.Key("dehya-sanctum-dot-c2"), -1, false, func(h *flat.Hit) {
				if h.Abil == skillDoTAbil && st.c2 {
					h.Stats[attributes.DmgP] += 0.5
				}
			})
			s.OnPlayerHit(func() {
				if c.StatusIsActive(field) {
					st.c2 = true
				}
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key("dehya-c6"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.CR] += 0.1
					h.Stats[attributes.CD] += 0.15 * float64(st.c6)
				}
			})
		}
	}
}
