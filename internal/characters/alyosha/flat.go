package alyosha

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

func init() { flat.RegisterChar(keys.Alyosha, newFlat, "3abd8093b3ed01e3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 14
	st := flat.Keep(s, &struct{ skillStacks, burstSrc int }{})

	var (
		mark     = s.Key(skillMarkKey)
		buff     = s.Key(skillBuffKey)
		partICD  = s.Key(particleICDKey)
		field    = s.Key(burstKey)
		c1ICD    = s.Key(c1IcdKey)
		cons     = c.Cons
		stackMax = 1
	)
	if cons >= 6 {
		stackMax = 2
	}

	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.5*60, true)
		s.QueueParticle(5, attributes.Electro, c.ParticleDelay)
	}
	markTask := flat.Fn(func(canApply int) {
		if s.EnemyStatusIsActive(mark) {
			s.EnemyDeleteStatus(mark)
			if !c.StatusIsActive(buff) {
				st.skillStacks = 0
			}
			st.skillStacks = min(st.skillStacks+1, stackMax)
			c.AddStatus(buff, skillBuffDur, true)
			return
		}
		if canApply != 0 {
			s.EnemyStatus(mark, skillBuffDur, true)
		}
	})
	markCB := func(*flat.Hit) { s.After(markTask, 1, 6) }
	markNoApplyCB := func(*flat.Hit) { s.After(markTask, 0, 6) }

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           attacks.ICDGroupDefault,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
			}
			offset := info.Point{X: attackOffsets[n][i][0], Y: attackOffsets[n][i][1]}
			box := attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTarget(s.Player(), offset, box[0])
			if n == 1 || (n == 2 && i == 1) || n == 3 {
				ai.StrikeType = attacks.StrikeTypeSpear
				ap = combat.NewBoxHitOnTarget(s.Player(), offset, box[0], box[1])
			}
			ai.At = s.Pattern(ap)
			normals[n] = append(normals[n], ai)
		}
	}
	hit := flat.Fn(func(x int) {
		ai := &normals[x>>4][x&15]
		if x>>4 == normalHitNum-1 {
			s.QueueAttack(ai, 0, 0, markCB)
			return
		}
		s.QueueAttack(ai, 0, 0)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(hit, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, 0, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skill",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillTap[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 2.5, 10)),
	}
	aiHold := aiSkill
	aiHold.Abil = "Skill (Hold)"
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 15, 150))
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] > 0 {
			s.QueueAttack(&aiHold, skillHoldHitmark, skillHoldHitmark, particle, markCB)
			c.SetCDWithDelay(action.ActionSkill, 15*60, 111)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionSwap], action.SkillState)
		}
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle, markCB)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 16)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiField := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fulgurite Hunting Field",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupAlyoshaBurst,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6)),
	}
	aiDog := aiField
	aiDog.Abil = "Tugarin"
	aiDog.Mult = burstTick[c.TalentBurst()]
	aiDog.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1))
	dog := flat.Fn(func(int) {
		s.QueueAttack(&aiDog, 0, 0, markNoApplyCB)
		if c.Base.Ascension >= 1 {
			s.Heal(c.Index, s.Active(), 1.2*c.TotalAtk(), c.Stat(attributes.Heal))
		}
		if cons < 4 {
			return
		}
		low, hp := c.Index, c.HPRatio()
		for i, x := range s.Chars {
			if x.HPRatio() < hp {
				low, hp = i, x.HPRatio()
			}
		}
		s.Heal(c.Index, low, 0.6*c.TotalAtk(), c.Stat(attributes.Heal))
	})
	var ticker flat.Fn
	ticker = func(src int) {
		if st.burstSrc != src || !c.StatusIsActive(field) {
			return
		}
		s.QueueAttack(&aiField, 0, 0)
		if cons >= 2 {
			s.EnemyStatus(mark, skillBuffDur, true)
		}
		s.After(dog, 0, 39)
		s.After(ticker, src, fieldInterval)
	}
	fieldDur := 14 * 60
	if cons >= 2 {
		fieldDur += 6 * 60
	}
	c.Burst = func(flat.Params) flat.Anim {
		st.burstSrc = s.F
		s.After(ticker, s.F, fieldFirstTick)
		c.AddStatus(field, fieldDur, true)
		c.SetCDWithDelay(action.ActionBurst, 18*60, 1)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("alyosha %v[%v]", a, k)
			}
		}
	}

	return func() {
		atk := skillBuff[c.TalentSkill()]
		for _, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: s.Key(skillBuffKey + "-atkp"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				if s.Active() != x.Index || !c.StatusIsActive(buff) {
					return 0
				}
				return atk * float64(st.skillStacks)
			}})
		}
		if c.Base.Ascension >= 4 {
			c.AddAttackMod(s.Key(a4Key), -1, false, func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
					h.Stats[attributes.DmgP] += min(c.Stat(attributes.ER)/0.01*0.0035, 0.7)
				}
			})
		}
		field := s.PolestarField()
		for _, x := range s.Chars {
			x.AddReactBonusMod(s.Key("alyosha-ssc"), -1, false, func(ai *flat.Info) float64 {
				if ai.AttackTag != attacks.AttackTagDirectStellarConduct || !c.StatusIsActive(field) || !c.StatusIsActive(buff) || s.Active() != x.Index {
					return 0
				}
				return 0.2 * float64(st.skillStacks)
			})
		}
		if cons >= 1 {
			// gcsim listens to hyperbloom too, but its target is the core, not an enemy
			s.OnReact(func(*flat.Hit) {
				if c.StatusIsActive(c1ICD) {
					return
				}
				c.AddStatus(c1ICD, 18*60, true)
				c.AddEnergy(15)
			}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.SwirlElectro, flat.CrystallizeElectro, flat.Quicken, flat.Aggravate)
		}
		if cons >= 6 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: s.Key(c6Key + "-em"), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					if st.skillStacks < 2 || s.Active() != x.Index || !c.StatusIsActive(buff) {
						return 0
					}
					return 100
				}})
			}
		}
	}
}
