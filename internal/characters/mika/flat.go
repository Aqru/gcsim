package mika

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

func init() { flat.RegisterChar(keys.Mika, newFlat, "210132a385dcc4a6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		stacks, c4 int
		a4         bool // the soulwind that goes on has had its stack of a crit
	}{})
	var (
		wind    = s.Key(skillBuffKey)
		plume   = s.Key(healKey)
		healICD = s.Key(healIcdKey)
	)
	most, icd := 3, int(2.5*60)
	if asc >= 4 {
		most++
	}
	if cons >= 1 {
		icd = int(float64(icd) * (1.0 - atkSpdBuff[c.InitTalentSkill()]))
	}
	if cons >= 6 {
		most++
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("mika %v[%v]", a, k)
			}
		}
	}
	addStack := func() { st.stacks = min(st.stacks+1, most) }

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off := info.Point{Y: attackOffsets[n]}
		for i, mult := range attack[n] {
			box := attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
			if n%2 == 0 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			if n == 2 || n == 3 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			normals[n] = append(normals[n], ai)
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, f := range marks {
			c.QueueTask(hit, n<<1|i, f)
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
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill; the shards of a hold look for other enemies, and there are none
	aiPress := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Flowfrost Arrow",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Cryo,
		Durability:         25,
		Mult:               skillPress[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.4}, 2.5, 10)),
	}
	aiHold := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Rimestar Flare",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillHold[c.TalentSkill()],
	}
	particle := func(*flat.Hit) { s.QueueParticle(4, attributes.Cryo, c.ParticleDelay) }
	var c2 flat.CB
	if cons >= 2 && asc >= 1 {
		c2 = func(*flat.Hit) { addStack() }
	}
	speed := flat.StatMod{Key: wind, Dur: skillBuffDuration, Hitlag: true, Stat: attributes.AtkSpd, Val: atkSpdBuff[c.InitTalentSkill()]}
	c6 := s.Key("mika-c6")
	var detector []flat.StatMod
	var crits []func(*flat.Hit)
	for i := range s.Ref.Player.Chars() {
		detector = append(detector, flat.StatMod{Key: s.Key(a1Buff), Dur: skillBuffDuration, Hitlag: true, Stat: attributes.PhyP, Fn: func() float64 {
			if s.Active() != i {
				return 0
			}
			return 0.1 * float64(st.stacks)
		}})
		crits = append(crits, func(h *flat.Hit) {
			if s.Active() == i && h.Element == attributes.Physical {
				h.Stats[attributes.CD] += 0.6
			}
		})
	}
	buffs := flat.Fn(func(int) {
		st.stacks, st.a4 = 0, false
		for i, x := range s.Chars {
			x.AddStatMod(speed)
			if asc >= 1 {
				x.AddStatMod(detector[i])
			}
			if cons >= 6 {
				x.AddAttackMod(c6, skillBuffDuration, true, crits[i])
			}
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] != 0 {
			s.QueueAttack(&aiHold, skillHoldHitmark, skillHoldHitmark+skillHoldTravel, particle, c2)
			c.QueueTask(buffs, 0, skillHoldCDStart+1)
			c.SetCDWithDelay(action.ActionSkill, 15*60, skillHoldCDStart+1)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
		}
		s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark+skillPressTravel, particle, c2)
		c.QueueTask(buffs, 0, skillPressCDStart)
		c.SetCDWithDelay(action.ActionSkill, 15*60, skillPressCDStart)
		return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionWalk], action.SkillState)
	}

	// burst
	song := flat.Fn(func(int) {
		s.Heal(c.Index, -1, burstHealFirstF[c.TalentBurst()]+burstHealFirstP[c.TalentBurst()]*c.MaxHP(), c.Stat(attributes.Heal))
		if cons >= 4 {
			st.c4 = 5
		}
		c.AddStatus(plume, 15*60, false)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(song, 0, initialHeal)
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal || !c.StatusIsActive(plume) {
				return
			}
			x := s.Chars[h.ActorIndex]
			if x.StatusIsActive(healICD) {
				return
			}
			x.AddStatus(healICD, icd, true)
			s.Heal(c.Index, x.Index, burstHealF[c.TalentBurst()]+burstHealP[c.TalentBurst()]*c.MaxHP(), c.Stat(attributes.Heal))
			if cons >= 4 && st.c4 > 0 {
				c.AddEnergy(3)
				st.c4--
			}
		})
		if asc >= 4 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !st.a4 && h.Crit && h.ActorIndex == s.Active() && s.Chars[h.ActorIndex].StatModIsActive(wind) && c.StatusIsActive(plume) {
					addStack()
					st.a4 = true
				}
			})
		}
	}
}
