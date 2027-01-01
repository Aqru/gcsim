package xinyan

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

func init() { flat.RegisterChar(keys.Xinyan, newFlat, "b97d5cad3c5aa26a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 28
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		level, src int
		casts      int
		skills     [4]struct { // the last ones: what differs from cast to cast
			def float64
			hit bool
		}
		defs flat.Slots // of the shields of C2
	}{level: 1})
	partICD, c1ICD := s.Key(particleICDKey), s.Key(c1ICDKey)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("xinyan %v with parameters", a)
		}
	}

	var c1, c4 flat.CB
	if cons >= 1 {
		speed := flat.StatMod{Key: s.Key("xinyan-c1"), Dur: 5 * 60, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
			if s.StartsNormal() {
				return 0.12
			}
			return 0
		}}
		c1 = func(h *flat.Hit) {
			if s.Active() == c.Index && h.Crit && !c.StatusIsActive(c1ICD) {
				c.AddStatus(c1ICD, 5*60, true)
				c.AddStatMod(speed)
			}
		}
	}
	if cons >= 4 {
		shred := s.Key("xinyan-c4")
		c4 = func(*flat.Hit) { s.AddResistMod(shred, 12*60, attributes.Physical, -0.15) }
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
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 1 {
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
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n], c1)
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// shield
	aiDot := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Sweeping Fervor (DoT)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skillDot[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	var dot flat.Fn
	dot = func(src int) {
		if s.ShieldOf(shield.XinyanSkill) == nil || st.level != 3 || st.src != src {
			return
		}
		s.QueueAttack(&aiDot, 1, 1, c1)
		s.After(dot, src, 2*60)
	}
	lose := flat.Fn(func(int) { st.level = 1 })
	broken := func(_ float64, holds bool) {
		if !holds {
			st.level = 1
		}
	}
	tl := c.TalentSkill()
	setShield := func(level int, def float64) {
		hp := 0.0
		switch level {
		case 1:
			hp = shieldLevel1Flat[tl] + shieldLevel1[tl]*def
		case 2:
			hp = shieldLevel2Flat[tl] + shieldLevel2[tl]*def
		case 3:
			hp = shieldLevel3Flat[tl] + shieldLevel3[tl]*def
			st.src = s.F
			s.After(dot, s.F, 2*60)
		}
		s.AddShield(flat.Shield{Type: shield.XinyanSkill, Owner: c.Index, Target: -1, Ele: attributes.Pyro, HP: hp, Expires: s.F + 12*60, Over: lose, Damaged: broken})
		st.level = level // the shield it takes the place of has just reset it
	}

	// skill; one enemy is never enough for level 3
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Sweeping Fervor (Initial)",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           200,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               skill[tl],
		HitlagHaltFrames:   0.09 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3)),
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, true)
			s.QueueParticle(4, attributes.Pyro, c.ParticleDelay)
		}
	}
	first := flat.Fn(func(i int) {
		if asc < 1 || !st.skills[i].hit {
			setShield(1, st.skills[i].def)
		}
	})
	second := flat.Fn(func(i int) {
		if asc >= 1 && st.level < 2 {
			setShield(2, st.skills[i].def)
		}
	})
	var onSkill [len(st.skills)]flat.CB
	for i := range onSkill {
		onSkill[i] = func(*flat.Hit) {
			st.skills[i].hit = true
			c.QueueTask(second, i, skillShieldStart-skillHitmark)
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		i := st.casts % len(st.skills)
		st.casts++
		st.skills[i].def, st.skills[i].hit = c.TotalDef(), false
		if s.ShieldOf(shield.XinyanSkill) == nil {
			c.QueueTask(first, i, skillShieldStart)
		}
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, onSkill[i], particle, c1, c4)
		c.SetCDWithDelay(action.ActionSkill, 18*60, 13)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Riff Revolution (Initial)",
		AttackTag:          attacks.AttackTagElementalBurst,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Physical,
		Durability:         100,
		Mult:               burstDmg[c.TalentBurst()],
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiFirst := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Riff Revolution (DoT)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurstPyro,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               burstDot[c.TalentBurst()],
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 4)),
	}
	aiRest := aiFirst
	aiRest.CanBeDefenseHalted = false
	rest := flat.Fn(func(int) {
		for i := range 6 {
			s.QueueAttack(&aiRest, i*17, i*17, c1)
		}
	})
	flames := flat.Fn(func(int) {
		s.QueueAttack(&aiFirst, 0, 0, c1)
		c.QueueTask(rest, 0, 17)
	})
	rave := flat.Fn(func(i int) { setShield(3, st.defs.Get(i)) })
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstInitialHitmark, burstInitialHitmark, c1)
		c.QueueTask(flames, 0, burstDoT1Hitmark)
		if cons >= 2 {
			c.QueueTask(rave, st.defs.Put(c.TotalDef()), burstShieldStart)
			for _, m := range c2PulseHitmarks {
				s.QueueAttack(&aiDot, 1, m, c1)
			}
		}
		c.ConsumeEnergy(5)
		c.SetCDWithDelay(action.ActionBurst, 15*60, 1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			a4 := s.Key("xinyan-a4")
			for i, x := range s.Chars {
				x.AddAttackMod(a4, -1, false, func(h *flat.Hit) {
					if s.Active() == i && s.ShieldOf(shield.XinyanSkill) != nil {
						h.Stats[attributes.PhyP] += 0.15
					}
				})
			}
		}
		if cons >= 2 {
			c.AddAttackMod(s.Key("xinyan-c2"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst && h.Element == attributes.Physical {
					h.Stats[attributes.CR]++
				}
			})
		}
	}
}
