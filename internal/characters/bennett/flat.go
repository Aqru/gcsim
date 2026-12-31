package bennett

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

func init() { flat.RegisterChar(keys.Bennett, newFlat, "ff80381c9168852c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.ParticleDelay = 80
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	cons, asc := c.Cons, c.Base.Ascension
	heals := flat.Keep(s, &flat.Slots{})
	var snap attributes.Stats
	healBonus := func() float64 { // Stats of gcsim, which also forgets the buffs that are over
		c.Snapshot(&flat.Info{ActorIndex: c.Index}, &snap)
		return snap[attributes.Heal]
	}
	var (
		burstOn  = s.PublicStatus(burstKey)
		field    = s.Key(burstFieldKey)
		fieldE   = s.Key(burstFieldKey + "-pyro")
		infuse   = s.Key("bennett-fire-weapon")
		pressICD = s.Key(pressParticleICDKey)
		holdICD  = s.Key(holdParticleICDKey)
	)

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
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			HitlagHaltFrames:   attackHitlagHaltFrames[n] * 60,
			HitlagFactor:       0.01,
			CanBeDefenseHalted: true,
			Mult:               attack[n][c.TalentAttack()],
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.2)),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i, m := range chargeHitmarks {
			s.QueueAttack(&charges[i], m, m)
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	inField := func() bool { return asc >= 4 && c.StatModIsActive(field) }
	cd := func(x int) int {
		if asc >= 1 {
			x = int(float64(x) * 0.8)
		}
		if inField() {
			x = int(float64(x) * 0.5)
		}
		return x
	}
	press := func(*flat.Hit) {
		if c.StatusIsActive(pressICD) {
			return
		}
		c.AddStatus(pressICD, 0.3*60, true)
		count := 2.0
		if s.Rand.Float64() < 0.25 {
			count = 3
		}
		s.QueueParticle(count, attributes.Pyro, c.ParticleDelay)
	}
	held := func(*flat.Hit) {
		if c.StatusIsActive(holdICD) {
			return
		}
		c.AddStatus(holdICD, 1.5*60, true)
		s.QueueParticle(3, attributes.Pyro, c.ParticleDelay)
	}
	aiPress := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Passion Overload (Press)",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagNone,
		ICDGroup:           attacks.ICDGroupDefault,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Pyro,
		Durability:         50,
		HitlagHaltFrames:   0.09 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		Mult:               skill[c.TalentSkill()],
		At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 0.8}, 2.5, 270)),
	}
	var holds [2][]flat.Info
	for l := range holds {
		for i, v := range skillHold[l] {
			ai := aiPress
			ai.Abil = fmt.Sprintf("Passion Overload (Level %v)", l+1)
			ai.Durability = 25
			ai.Mult = v[c.TalentSkill()]
			off := info.Point{Y: skillHoldOffsets[i]}
			ap := combat.NewCircleHitOnTarget(s.Player(), off, skillHoldHitboxes[i][0])
			if i == 1 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, skillHoldHitboxes[i][0], skillHoldHitboxes[i][1])
			}
			ai.At = s.Pattern(ap)
			holds[l] = append(holds[l], ai)
		}
	}
	aiBoom := holds[1][0]
	aiBoom.StrikeType = attacks.StrikeTypeDefault
	aiBoom.Mult = explosion[c.TalentSkill()]
	aiBoom.HitlagHaltFrames = 0
	aiBoom.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3.5))
	aiC4 := holds[0][0]
	aiC4.Mult = skillHold[0][1][c.TalentSkill()] * 1.35
	aiC4.Abil = "Passion Overload (C4)"
	aiC4.HitlagHaltFrames = 0.12 * 60
	aiC4.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1}, 3, 4))
	holdHit := flat.Fn(func(x int) { s.QueueAttack(&holds[x>>4][x&15], 0, 0, held) })
	c.Skill = func(p flat.Params) flat.Anim {
		level, ok := p["hold"]
		if !ok || level < 0 || level > 2 {
			level = 0
		}
		c4 := p["hold_c4"] == 1 && cons >= 4
		if c4 {
			level = 1
		}
		idx := 0
		if level == 0 {
			s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark, press)
			c.SetCDWithDelay(action.ActionSkill, cd(5*60), 14)
		} else {
			for i, m := range skillHoldHitmarks[level-1] {
				c.QueueTask(holdHit, (level-1)<<4|i, m)
			}
			if level == 2 {
				idx = 3
				s.QueueAttack(&aiBoom, 166, 166, held)
				if inField() {
					idx = 4
				}
				c.SetCDWithDelay(action.ActionSkill, cd(10*60), 110)
			} else {
				idx = 1
				if c4 {
					idx = 2
					s.QueueAttack(&aiC4, 94, 94, held)
				}
				c.SetCDWithDelay(action.ActionSkill, cd(7.5*60), 43)
			}
		}
		return flat.AbilAnim(skillFrames[idx], skillFrames[idx][action.ActionDash], action.SkillState)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "hold_c4" {
				flat.Refuse("bennett %v[%v]", a, k)
			}
		}
	}

	// burst
	area := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 6)
	if !s.Player().IsWithinArea(area) {
		flat.Refuse("bennett's burst area")
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fantastic Voyage",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(area),
	}
	pc := burstatk[c.TalentBurst()]
	threshold := .7
	if cons >= 1 {
		pc += 0.2
		threshold = 0
	}
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	fieldTick := flat.Fn(func(arg int) {
		s.ApplySelfInfusion(attributes.Pyro, 25, burstBuffDuration)
		heal := bursthp[c.TalentBurst()] + bursthpp[c.TalentBurst()]*c.MaxHP()
		atk := pc * c.Stat(attributes.BaseATK)
		x := s.ActiveChar()
		if arg&1 == 0 && x.HPRatio() < 0.7 {
			s.Heal(c.Index, x.Index, heal, heals.Get(arg>>1))
		}
		if x.HPRatio() <= threshold {
			return
		}
		x.AddStatMod(flat.StatMod{Key: field, Dur: burstBuffDuration, Hitlag: true, Stat: attributes.ATK, Extra: true, Val: atk})
		if cons >= 6 {
			switch x.Class {
			case info.WeaponClassClaymore, info.WeaponClassSpear, info.WeaponClassSword:
				x.AddInfusion(infuse, attributes.Pyro, burstBuffDuration, true, tags)
			}
			x.AddStatMod(flat.StatMod{Key: fieldE, Dur: burstBuffDuration, Hitlag: true, Stat: attributes.PyroP, Extra: true, Val: 0.15})
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.StatusAdd(burstOn, 720+burstStartFrame)
		s.QueueAttack(&aiBurst, 37, 37)
		i := heals.Put(healBonus()) << 1
		s.After(fieldTick, i|1, burstStartFrame)
		for d := 60; d <= 12*60; d += 60 {
			s.After(fieldTick, i, d+burstStartFrame)
		}
		c.ConsumeEnergy(36)
		c.SetCDWithDelay(action.ActionBurst, 900, burstStartFrame)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key("bennett-c2"), Dur: -1, Stat: attributes.ER, Fn: func() float64 {
				if c.HPRatio() < 0.7 {
					return .3
				}
				return 0
			}})
		}
	}
}
