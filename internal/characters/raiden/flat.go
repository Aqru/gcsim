package raiden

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

func init() { flat.RegisterChar(keys.RaidenShogun, newFlat, "bfa2b560411fad8f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 90
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 13
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a4                       float64
		castF, eyeICD, a1ICD     int
		consumed, stacks         float64
		restoreICD, restoreCount int
		applyC4                  bool
		c6Count, c6ICD, animSrc  int
	}{animSrc: -1})
	var (
		inBurst = s.Key(BurstKey)
		eye     = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
	)

	c4 := func() {
		for i, x := range s.Chars {
			if i != c.Index {
				x.AddStatMod(flat.StatMod{Key: s.Key("raiden-c4"), Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.3})
			}
		}
	}
	s.Key("raiden-c4")
	restore := func(*flat.Hit) {
		if s.F <= st.restoreICD || st.restoreCount >= 5 {
			return
		}
		st.restoreCount++
		st.restoreICD = s.F + 60
		er := 0.0
		if asc >= 4 {
			er = float64(int(max(c.NonExtraStat(attributes.ER)-1, 0)*100)) * 0.006
		}
		energy := burstRestore[c.TalentBurst()] * (1 + er)
		for _, x := range s.Chars {
			x.AddEnergy(energy)
		}
	}
	var c6 flat.CB
	if cons >= 6 {
		c6 = func(*flat.Hit) {
			if s.F < st.c6ICD || st.c6Count == 5 {
				return
			}
			st.c6ICD = s.F + 60
			st.c6Count++
			for i, x := range s.Chars {
				if i != c.Index {
					x.ReduceCD(action.ActionBurst, 60)
				}
			}
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionSkill], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionAttack], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	level = c.TalentBurst()
	burstLow, burstHigh := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFramesB, Hitmark: lowPlungeHitmarkB, CanQueue: lowPlungeFramesB[action.ActionAttack], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFramesB, Hitmark: highPlungeHitmarkB, CanQueue: highPlungeFramesB[action.ActionSkill], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmarkB,
		TouchY:  1,
		Edit: func(ai *flat.Info) {
			ai.Abil += " (Musou Isshin)"
			ai.AttackTag = attacks.AttackTagElementalBurst
			ai.Element, ai.IgnoreInfusion = attributes.Electro, true
		},
		Change: func(ai *flat.Info) flat.CB {
			ai.Mult += resolveBonus[level] * st.consumed
			return nil
		},
	})
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(inBurst) {
			st.animSrc = s.F
			return burstLow(p)
		}
		return low(p)
	}
	c.HighPlunge = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(inBurst) {
			st.animSrc = s.F
			return burstHigh(p)
		}
		return high(p)
	}

	// attack
	var normals, swords [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			off := info.Point{X: attackOffsets[n][i][0], Y: attackOffsets[n][i][1]}
			ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, attackHitboxes[n][0], attackFanAngles[n])
			if n == 0 || n == 2 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
			}
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           attacks.ICDGroupDefault,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			normals[n] = append(normals[n], ai)
			ai.Abil = fmt.Sprintf("Musou Isshin %v", n)
			ai.AttackTag = attacks.AttackTagElementalBurst
			ai.Element = attributes.Electro
			if n == 2 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			ai.Mult = attackB[n][i][c.TalentBurst()]
			ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(),
				info.Point{X: swordOffsets[n][i][0], Y: swordOffsets[n][i][1]}, swordHitboxes[n][i][0], swordHitboxes[n][i][1]))
			swords[n] = append(swords[n], ai)
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	// the stacks cannot change before the hit: the burst that spends them needs 98 frames
	sword := func(ai flat.Info) {
		ai.Mult += resolveBonus[c.TalentBurst()] * st.consumed
		s.QueueAttack(&ai, 0, 0, restore, c6)
	}
	swordHit := flat.Fn(func(x int) { sword(swords[x>>4][x&15]) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks, fr, fn := attackHitmarks[n], attackFrames, hit
		if c.StatusIsActive(inBurst) {
			st.animSrc = s.F
			marks, fr, fn = swordHitmarks[n], swordFrames, swordHit
		}
		for i, m := range marks {
			c.QueueTask(fn, n<<4|i, m)
		}
		a := c.NormalAnim(fr, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		HitlagHaltFrames:   0.02 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		Mult:               charge[c.TalentAttack()],
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.1}, 2.8, 4.8)),
	}
	var swordCharges []flat.Info
	for i, mult := range chargeSword {
		ai := aiCharge
		ai.Abil = fmt.Sprintf("Musou Isshin (Charge Attack %v)", i)
		ai.AttackTag = attacks.AttackTagElementalBurst
		ai.ICDTag = attacks.ICDTagNormalAttack
		ai.Element = attributes.Electro
		ai.Mult = mult[c.TalentBurst()]
		if i == 0 {
			ai.HitlagHaltFrames = 0
			ai.CanBeDefenseHalted = false
		}
		ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.1}, 7.5, 8))
		swordCharges = append(swordCharges, ai)
	}
	swordChargeHit := flat.Fn(func(i int) { sword(swordCharges[i]) })
	c.Charge = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(inBurst) {
			s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
			return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
		}
		st.animSrc = s.F
		for i, m := range swordCAHitmarks {
			c.QueueTask(swordChargeHit, i, m)
		}
		return flat.AbilAnim(swordCAFrames, swordCAHitmarks[len(swordCAHitmarks)-1], action.ChargeAttackState)
	}
	c.Stam = func(a action.Action) float64 {
		if a != action.ActionCharge {
			return -1
		}
		if c.StatusIsActive(inBurst) {
			return 20
		}
		return 25
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Eye of Stormy Judgement",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	eyeBuffs := make([]func(*flat.Hit), len(s.Chars))
	for i, x := range s.Chars {
		eyeBuffs[i] = func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalBurst {
				h.Stats[attributes.DmgP] += skillBurstBonus[c.TalentSkill()] * x.EnergyMax
			}
		}
	}
	giveEye := flat.Fn(func(i int) { s.Chars[i].AddAttackMod(eye, 1500, true, eyeBuffs[i]) })
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark)
		for i := range s.Chars {
			s.After(giveEye, i, 6+60)
		}
		c.SetCDWithDelay(action.ActionSkill, 600, 6)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.8*60, true)
		if s.Rand.Float64() < 0.5 {
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	aiEye := aiSkill
	aiEye.Abil = "Eye of Stormy Judgement (Strike)"
	aiEye.ICDTag = attacks.ICDTagElementalArt
	aiEye.StrikeType = attacks.StrikeTypeSlash
	aiEye.Mult = skillTick[c.TalentSkill()]
	aiEye.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4))

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Musou Shinsetsu",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Electro,
		Durability: 50,
		Mult:       burstBase[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.1}, 13, 8)),
	}
	burstHit := flat.Fn(func(int) {
		st.consumed = st.stacks
		st.stacks = 0
		ai := aiBurst
		ai.Mult += resolveBaseBonus[c.TalentBurst()] * st.consumed
		s.QueueAttack(&ai, 0, 0)
	})
	burstEnd := flat.Fn(func(src int) {
		if src == st.castF && st.applyC4 {
			st.applyC4 = false
			c4()
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.animSrc, st.castF = s.F, s.F
		st.restoreCount, st.restoreICD, st.c6Count, st.c6ICD = 0, 0, 0, 0
		c.AddStatus(inBurst, 420+burstHitmark, true)
		if cons >= 4 {
			st.applyC4 = true
			c.QueueTask(burstEnd, s.F, 420+burstHitmark)
		}
		s.After(burstHit, 0, burstHitmark)
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(8)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	gain := func(n float64) { st.stacks = min(st.stacks+n, 60) }

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if st.eyeICD > s.F || !s.Chars[h.ActorIndex].AttackModIsActive(eye) {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagECDamage, attacks.AttackTagBurningDamage, attacks.AttackTagSwirlHydro:
				return
			case attacks.AttackTagElementalArt:
				if h.ActorIndex == c.Index && h.StrikeType == attacks.StrikeTypeSlash {
					return
				}
			}
			if h.Dmg == 0 {
				return
			}
			s.QueueAttack(&aiEye, 5, 5, particle)
			st.eyeICD = s.F + 54
		})
		if asc >= 1 {
			s.OnParticle(func() {
				if st.a1ICD > s.F {
					return
				}
				st.a1ICD = s.F + 180
				gain(2)
			})
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("raiden-a4"), Dur: -1, Stat: attributes.ElectroP, Extra: true, Fn: func() float64 { return st.a4 }})
			var a4 flat.Fn
			a4 = func(int) {
				st.a4 = max(c.NonExtraStat(attributes.ER)-1, 0) * 0.4
				c.QueueTask(a4, 0, 30)
			}
			a4(0)
		}
		s.OnEnergyBurst(func(x *flat.Char, _, amt float64) {
			if s.Active() == c.Index {
				return
			}
			n := resolveStackGain[c.TalentBurst()] * amt
			if cons > 0 {
				if x.Base.Element == attributes.Electro {
					n *= 1.8
				} else {
					n *= 1.2
				}
			}
			gain(n)
		})
		s.OnSwap(func(prev, _ int) {
			if !c.StatusIsActive(inBurst) || prev != c.Index {
				return
			}
			c.DeleteStatus(inBurst)
			if st.applyC4 {
				st.applyC4 = false
				c4()
			}
		})
		if cons >= 2 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index && (c.StatusIsActive(inBurst) || s.StateStart() == st.animSrc) {
					h.IgnoreDefPercent += 0.6
				}
			})
		}
	}
}
