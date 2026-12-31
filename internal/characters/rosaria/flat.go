package rosaria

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

func init() { flat.RegisterChar(keys.Rosaria, newFlat, "da7522270866b10a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ a1, c4 bool }{}) // both once a cast
	var (
		partICD = s.Key(particleICDKey)
		c1Dmg   = s.Key("rosaria-c1-dmg")
		c6      = s.Key("rosaria-c6")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && k == "nobehind":
			default:
				flat.Refuse("rosaria %v[%v=%v]", a, k, v)
			}
		}
	}
	var onC1, onC4, onC6 flat.CB
	if cons >= 1 {
		dmg := func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal {
				h.Stats[attributes.DmgP] += 0.1
			}
		}
		speed := flat.StatMod{Key: s.Key("rosaria-c1-speed"), Dur: 240, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
			if s.StartsNormal() {
				return 0.1
			}
			return 0
		}}
		onC1 = func(h *flat.Hit) {
			if s.Active() == c.Index && h.Crit {
				c.AddAttackMod(c1Dmg, 240, true, dmg)
				c.AddStatMod(speed)
			}
		}
	}
	if cons >= 4 {
		onC4 = func(h *flat.Hit) {
			if s.Active() == c.Index && h.Crit && !st.c4 {
				st.c4 = true
				c.AddEnergy(5)
			}
		}
	}
	if cons >= 6 {
		onC6 = func(*flat.Hit) { s.AddResistMod(c6, 600, attributes.Physical, -0.2) }
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionAttack], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionAttack], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
			if n == 2 || n == 4 && i == 0 {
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
			if n == 2 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			normals[n] = append(normals[n], ai)
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0, onC1) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i, m := range attackHitmarks[n] {
			c.QueueTask(hit, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}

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
		Mult:               nc[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark, onC1)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.6*60, true)
		s.QueueParticle(3, attributes.Cryo, c.ParticleDelay)
	}
	aiStab := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Ravaging Confession (Hit 1)",
		AttackTag:        attacks.AttackTagElementalArt,
		StrikeType:       attacks.StrikeTypeSpear,
		Element:          attributes.Cryo,
		Durability:       25,
		Mult:             skill[0][c.TalentSkill()],
		HitlagHaltFrames: 0.06 * 60,
		HitlagFactor:     0.01,
		At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1}, 2, 4)),
	}
	aiSwing := aiStab
	aiSwing.Abil = "Ravaging Confession (Hit 2)"
	aiSwing.StrikeType = attacks.StrikeTypeSlash
	aiSwing.Mult = skill[1][c.TalentSkill()]
	aiSwing.HitlagHaltFrames = 0.09 * 60
	aiSwing.CanBeDefenseHalted = true
	aiSwing.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 2.8))
	a1 := flat.StatMod{Key: s.Key("rosaria-a1"), Dur: 300, Hitlag: true, Stat: attributes.CR, Val: 0.12}
	onA1 := func(*flat.Hit) {
		if asc >= 1 && !st.a1 {
			st.a1 = true
			c.AddStatMod(a1)
		}
	}
	swing := flat.Fn(func(int) { s.QueueAttack(&aiSwing, 0, 0, particle, onC1, onC4) })
	c.Skill = func(p flat.Params) flat.Anim {
		st.a1, st.c4 = p["nobehind"] == 1, false
		s.QueueAttack(&aiStab, skillHitmark, skillHitmark, onA1, onC1, onC4)
		c.QueueTask(swing, 0, skillHitmark+14)
		c.SetCDWithDelay(action.ActionSkill, 360, 23)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	lance := s.PublicStatus("rosariaburst")
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Rites of Termination (Initial 1)",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeSlash,
		Element:          attributes.Cryo,
		Durability:       25,
		Mult:             burst[0][c.TalentBurst()],
		HitlagHaltFrames: 0.06 * 60,
		HitlagFactor:     0.01,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 3.5)),
	}
	ai2 := aiBurst
	ai2.Abil = "Rites of Termination (Initial 2)"
	ai2.StrikeType = attacks.StrikeTypeDefault
	ai2.Mult = burst[1][c.TalentBurst()]
	ai2.HitlagHaltFrames = 0
	ai2.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 3}, 6))
	aiDot := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Rites of Termination (DoT)",
		AttackTag:  attacks.AttackTagElementalBurst,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burstDot[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 3}, 6.5)),
	}
	dur := 510
	if cons >= 2 {
		dur += 240
	}
	stand := flat.Fn(func(int) {
		s.QueueAttack(&ai2, 0, 0, onC1, onC6)
		s.StatusAdd(lance, dur)
		for i := 120; i < dur; i += 120 {
			s.QueueAttack(&aiDot, 0, i, onC1, onC6)
		}
	})
	a4 := s.Key("rosaria-a4")
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, 15, 15, onC1, onC6)
		c.QueueTask(stand, 0, 56)
		if asc >= 4 {
			share := min(0.15*c.NonExtraStat(attributes.CR), 0.15)
			for _, x := range s.Chars {
				if x != c {
					x.AddStatMod(flat.StatMod{Key: a4, Dur: 600, Hitlag: true, Stat: attributes.CR, Extra: true, Val: share})
				}
			}
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}
	return nil
}
