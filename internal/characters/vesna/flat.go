package vesna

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

func init() { flat.RegisterChar(keys.Vesna, newFlat, "ac9084cf623d7236") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	s.StellarReactions(false, true)
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		essence int // in wind pinions
		level   int // of the next sword
		uses    int // of the highest level in this mode
		src     int // the frame the mode started on
		a1      [a1MaxStacks]int
		a1N     int
	}{src: -1})
	var (
		skillK   = s.Key(skillKey)
		partICD  = s.Key(particleICDKey)
		c6K      = s.Key(c6Key)
		radiance = s.RadianceSwirl()
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("vesna %v[%v]", a, k)
		}
	}
	radiant := func() bool { return c.StatusIsActive(radiance) }

	// the stacks of a1, the oldest first
	stacks := func() int {
		n := 0
		for _, end := range st.a1[:st.a1N] {
			if end > c.TimePassed() {
				st.a1[n] = end
				n++
			}
		}
		st.a1N = n
		return n
	}
	addStack := func() {
		if asc < 1 {
			return
		}
		if stacks() == a1MaxStacks {
			copy(st.a1[:], st.a1[1:])
			st.a1N--
		}
		st.a1[st.a1N] = c.TimePassed() + a1Dur
		st.a1N++
	}

	// her mode
	gain := func(pinions int) { st.essence = min(st.essence+pinions, maxSwordEssence) }
	leave := func() {
		if st.src >= 0 {
			st.src, st.essence = -1, 0
			c.DeleteStatus(skillK)
		}
	}
	leaveSoon := flat.Fn(func(int) { leave() })
	over := flat.Fn(func(src int) {
		if st.src == src {
			leave()
		}
	})
	maxUses := swordMaxLvlUses
	if cons >= 1 {
		maxUses++
	}
	freeSword := func() bool { return cons >= 1 && st.level == swordMaxLvl && st.uses == 0 }
	canUse := func() bool { return st.uses < maxUses && (freeSword() || st.essence >= essencePerStack) }
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && (c.StatusIsActive(c6K) || c.StatusIsActive(skillK) && canUse())
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(skillK) }
	c.Fields = map[string]func() int{
		"sword-essence":       func() int { return st.essence / essencePerStack },
		"sword-essence-parts": func() int { return st.essence },
		"sword-level": func() int {
			if !c.StatusIsActive(skillK) {
				return 0
			}
			return st.level
		},
		"disciplinary-action": stacks,
	}

	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 2.5*60, true)
		s.QueueParticle(1, attributes.Anemo, c.ParticleDelay)
	}
	sword := func(abil string, mult float64) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupVesnaSkill,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       mult,
		}
	}

	// spirit blades: the kind is known when one is summoned, a1 and the stats when it hits
	const (
		blade2 = iota
		blade3
		bladeFinal
		bladeC6
		bladeBurst
		bladeKinds
	)
	var blades [bladeKinds][2]flat.Info
	blade := func(kind int, ai flat.Info, radius, stellar float64) {
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, radius))
		blades[kind][0] = ai
		ai.Abil += stellarSwirlText
		ai.AttackTag = attacks.AttackTagDirectStellarSwirl
		ai.ICDTag, ai.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
		ai.Durability = 0
		ai.Mult = stellar
		ai.IgnoreDefPercent = 1
		blades[kind][1] = ai
	}
	lvl := c.TalentSkill()
	blade(blade2, sword("Windborne Sword Lv. 2 Spirit Blade", skillBlade2[lvl]), 5, skillBlade2SSw[lvl])
	blade(blade3, sword("Windborne Sword Lv. 3 Spirit Blade", skillBlade3[lvl]), 5, skillBlade3SSw[lvl])
	blade(bladeFinal, sword("Windborne Sword Lv. 3 Spirit Blade Final Hit", skillBlade3Final[lvl]), 5, skillBlade3FinalSSw[lvl])
	blade(bladeC6, sword("Windborne Sword: Transpose Spirit Blade (C6)", 2), 5, 2)
	blade(bladeBurst, flat.Info{
		ActorIndex: c.Index,
		Abil:       "For the Tsaritsa! Spirit Blade",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
	}, 6.5, burstSSw[c.TalentBurst()])
	cut := flat.Fn(func(arg int) {
		ai := blades[arg>>1][arg&1]
		ai.Mult *= 1.0 + 0.1*float64(stacks())
		s.QueueAttack(&ai, 0, 0, particle)
	})
	delays := [bladeKinds]int{blade2: blade2Delay, bladeC6: c6BladeHitmark - c6TransposeHitmark, bladeBurst: burstHitmark - burstEssenceFrame}
	summon := flat.Fn(func(kind int) {
		if kind == bladeBurst {
			gain(essencePerStack)
		}
		arg := kind << 1
		if radiant() {
			arg |= 1
		}
		if d := delays[kind]; d > 0 {
			s.After(cut, arg, d)
		} else {
			cut(arg)
		}
		if kind == bladeFinal && st.uses >= maxUses {
			c.QueueTask(leaveSoon, 0, 1)
		}
	})

	// wind pinions
	aiPinion := sword("Wind Pinion", skillPinion[lvl])
	aiPinion.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.6))
	pinions := flat.Fn(func(count int) {
		if !c.StatusIsActive(skillK) {
			return
		}
		gain(count)
		for range count {
			s.QueueAttack(&aiPinion, pinionTravel, pinionTravel, particle)
		}
	})

	// c6, for a normal attack or a skill
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	aiTranspose := sword("Windborne Sword: Transpose (C6)", 1.5)
	aiTranspose.At = around
	transpose := func() flat.Anim {
		c.DeleteStatus(c6K)
		s.QueueAttack(&aiTranspose, c6TransposeHitmark, c6TransposeHitmark, particle)
		c.QueueTask(summon, bladeC6, c6TransposeHitmark)
		c.QueueTask(pinions, c6Pinions, c6TransposeHitmark)
		return flat.AbilAnim(c6Frames, c6Frames[action.ActionDash], action.SkillState)
	}

	// attack
	var normals [2][normalHitNum][]flat.Info // outside of the mode and in it
	for n := range attackHitmarks {
		off := info.Point{Y: attackOffsets[n]}
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, attackHitboxes[n][0], attackFanAngles[n])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
		}
		for i := range attackHitmarks[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			normals[0][n] = append(normals[0][n], ai)
			ai.Element, ai.IgnoreInfusion = attributes.Anemo, true
			normals[1][n] = append(normals[1][n], ai)
		}
	}
	mode := func() int {
		if c.StatusIsActive(skillK) {
			return 1
		}
		return 0
	}
	c.Attack = func(flat.Params) flat.Anim {
		if c.StatusIsActive(c6K) {
			return transpose()
		}
		n := c.NormalCounter
		hits := normals[mode()][n]
		for i, m := range attackHitmarks[n] {
			s.QueueAttack(&hits[i], m, m)
			c.QueueTask(pinions, attackPinions[n][i], m)
		}
		a := c.NormalAnim(attackFrames, attackFrames[n][action.ActionDash])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [2]flat.Info
	charges[0] = flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		HitlagHaltFrames:   0.03 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		Mult:               charge[c.TalentAttack()],
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.1}, 2.8, 4.8)),
	}
	charges[1] = charges[0]
	charges[1].Element, charges[1].IgnoreInfusion = attributes.Anemo, true
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&charges[mode()], chargeHitmark, chargeHitmark)
		c.QueueTask(pinions, 2, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "The Art of Victory",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[lvl],
		At:         around,
	}
	var swords [2]flat.Info
	for i := range swords {
		swords[i] = sword(fmt.Sprintf("Windborne Sword Lv. %d", i+1), skillSword[i][lvl])
		swords[i].At = around
	}
	useSword := func() flat.Anim {
		level := st.level
		if !freeSword() {
			st.essence -= essencePerStack
		}
		addStack()
		if level < swordMaxLvl {
			st.level++
			m := swordHitmarks[level-1]
			s.QueueAttack(&swords[level-1], m, m, particle)
			if level == 2 {
				c.QueueTask(summon, blade2, m)
			}
		} else {
			st.uses++
			for _, m := range blade3Hitmarks {
				c.QueueTask(summon, blade3, m)
			}
			c.QueueTask(summon, bladeFinal, blade3FinalHitmark)
			if cons >= 6 {
				c.AddStatus(c6K, 5*60, true)
			}
		}
		return flat.AbilAnim(swordFrames[level-1], swordFrames[level-1][action.ActionSwap], action.SkillState)
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(c6K) {
			return transpose()
		}
		if c.StatusIsActive(skillK) {
			return useSword()
		}
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		c.SetCDWithDelay(action.ActionSkill, 18*60, skillHitmark)

		c.AddStatus(skillK, skillDur+skillHitmark, true)
		st.uses, st.level, st.src = 0, 1, s.F
		c.QueueTask(over, s.F, skillDur+skillHitmark)
		gain(2 * essencePerStack)
		st.a1N = 0
		if cons >= 2 {
			for range a1MaxStacks {
				addStack()
			}
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	c.Burst = func(flat.Params) flat.Anim {
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		addStack()
		c.QueueTask(summon, bladeBurst, burstEssenceFrame)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionWalk], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				leave()
				st.a1N = 0
				c.DeleteStatus(c6K)
			}
		})
		if asc >= 4 {
			mult := 1.0
			if cons >= 4 {
				mult = 3
			}
			same, other := 0, 0
			for _, x := range s.Chars {
				if e := x.Base.Element; e == attributes.Cryo || e == attributes.Anemo {
					same++
				} else {
					other++
				}
			}
			vals := [2]float64{0.06 * float64(same) * mult, 25 * float64(other) * mult}
			s.StatModsFn(a4Key, -1, false, []attributes.Stat{attributes.ATKP, attributes.EM}, func(i int) float64 {
				if !radiant() {
					return 0
				}
				return vals[i]
			})(c)
		}

		bonus := func(h *flat.Hit) { h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectStellarSwirl {
				bonus(h)
			}
		})
		s.OnStellarContribution(bonus)

		if cons >= 1 {
			c.AddReactBonusMod(s.Key(c1Key), -1, false, func(ai *flat.Info) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarSwirl && ai.AttackTag != attacks.AttackTagReactionStellarSwirl || !c.StatusIsActive(skillK) {
					return 0
				}
				return 0.2
			})
		}
		if cons >= 2 && asc >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key(c2Key), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				if stacks() < a1MaxStacks {
					return 0
				}
				return 0.4
			}})
		}
		if cons >= 6 {
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarSwirl && h.ActorIndex == c.Index {
					h.Elevation += 0.2
				}
			})
			s.OnStellarContribution(func(h *flat.Hit) {
				if h.ActorIndex == c.Index {
					h.Elevation += 0.2
				}
			})
		}
	}
}
