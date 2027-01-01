package candace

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

func init() { flat.RegisterChar(keys.Candace, newFlat, "fbe89f21c9d53d5b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 14
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ waves, src int }{})
	var (
		q       = s.Key(burstKey)
		infuse  = s.Key("candace-q-infuse")
		partICD = s.Key(particleICDKey)
		c6ICD   = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "hold" && k != "perfect" || v < 0 {
				flat.Refuse("candace %v[%v=%v]", a, k, v)
			}
		}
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
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 1 || n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		at := s.Pattern(ap)
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attackStrikeTypes[n][i],
				PoiseDMG:           attackPoiseDMG[n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackHitlagDefHalt[n][i],
				At:                 at,
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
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
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, 0, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump], action.ChargeAttackState)
	}

	// skill
	var c2 flat.CB
	if cons >= 2 {
		hp := flat.StatMod{Key: s.Key("candace-c2"), Dur: 15 * 60, Hitlag: true, Stat: attributes.HPP, Val: 0.2}
		c2 = func(*flat.Hit) { c.AddStatMod(hp) }
	}
	var aiSkill [2]flat.Info
	var particle [2]flat.CB
	for i := range aiSkill {
		off, box := info.Point{Y: skillOffsets[i]}, skillHitboxes[i]
		aiSkill[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               "Sacred Rite: Heron's Sanctum",
			AttackTag:          attacks.AttackTagElementalArt,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           150,
			Element:            attributes.Hydro,
			Durability:         25,
			HitlagFactor:       0.01,
			HitlagHaltFrames:   0.05 * 60,
			CanBeDefenseHalted: true,
		}
		if i == 0 {
			aiSkill[i].At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1]))
		} else {
			aiSkill[i].PoiseDMG = 300
			aiSkill[i].Abil += " (Charged)"
			aiSkill[i].At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), off, box[0]))
		}
		particle[i] = func(*flat.Hit) {
			if !c.StatusIsActive(partICD) {
				c.AddStatus(partICD, 0.5*60, true)
				s.QueueParticle(float64(2+i), attributes.Hydro, c.ParticleDelay)
			}
		}
	}
	skillAnim := func(level, windup int) flat.Anim {
		f := skillFrames[level]
		return flat.Anim{
			Fn:     func(next action.Action) int { return f[next] - windup },
			Length: f[action.InvalidAction], CanQueue: f[action.ActionSwap], State: action.SkillState,
		}
	}
	const early = 55 // what a perfect one saves
	press, hold, perfect := skillAnim(0, 0), skillAnim(1, 0), skillAnim(1, early)
	c.Skill = func(p flat.Params) flat.Anim {
		level, windup, a := 0, 0, press
		if p["hold"] != 0 {
			level, a = 1, hold
		}
		if p["perfect"] != 0 {
			level, windup, a = 1, early, perfect
		}
		ai := aiSkill[level]
		ai.FlatDmg = skillDmg[level][c.TalentSkill()] * c.MaxHP()
		mark := skillHitmarks[level] - windup
		s.QueueAttack(&ai, mark, mark, c2, particle[level])
		s.AddShield(flat.Shield{
			Type:    shield.CandaceSkill,
			Owner:   c.Index,
			Target:  c.Index,
			Ele:     attributes.Hydro,
			HP:      skillShieldPct[c.TalentSkill()]*c.MaxHP() + skillShieldFlat[c.TalentSkill()],
			Expires: s.F + mark,
		})
		cd := skillCD[level]
		if cons >= 4 {
			cd = skillCD[0]
		}
		c.SetCDWithDelay(action.ActionSkill, cd, skillCDStarts[level])
		return a
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Sacred Rite: Wagtail's Tide (Initial)",
		AttackTag:          attacks.AttackTagElementalBurst,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Hydro,
		Durability:         25,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	aiWave := aiBurst
	aiWave.Abil = "Sacred Rite: Wagtail's Tide (Wave)"
	aiC6 := aiBurst
	aiC6.Abil = "The Overflow (C6)"
	aiC6.HitlagFactor = 0
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	var wet flat.Fn // the argument is the frame of the burst and whom it is for
	wet = func(x int) {
		i := x & 7
		if x>>3 != st.src || s.Active() != i || !c.StatusIsActive(q) {
			return
		}
		switch s.Chars[i].Class {
		case info.WeaponClassClaymore, info.WeaponClassSpear, info.WeaponClassSword:
			s.Chars[i].AddInfusion(infuse, attributes.Hydro, 60, true, tags)
		}
		c.QueueTask(wet, x, 30)
	}
	duration := 540
	if cons >= 1 {
		duration = 720
	}
	crown := flat.Fn(func(int) {
		c.AddStatus(q, duration, true)
		wet(st.src<<3 | c.Index)
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.waves = 0
		ai := aiBurst
		ai.FlatDmg = burstDmg[c.TalentBurst()] * c.MaxHP()
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		st.src = s.F
		s.After(crown, 0, burstHitmark)
		c.ConsumeEnergy(4)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		blessed := func(h *flat.Hit) bool {
			return c.StatusIsActive(q) && h.AttackTag == attacks.AttackTagNormal && h.Element != attributes.Physical && h.Element != attributes.NoElement
		}
		for _, x := range s.Chars {
			x.AddAttackMod(s.Key(burstDmgKey), -1, false, func(h *flat.Hit) {
				if blessed(h) {
					h.Stats[attributes.DmgP] += 0.2
				}
			})
			if asc >= 4 {
				x.AddAttackMod(s.Key(a4Key), -1, false, func(h *flat.Hit) {
					if blessed(h) {
						h.Stats[attributes.DmgP] += 0.005 * c.MaxHP() / 1000
					}
				})
			}
		}
		s.OnSwap(func(_, next int) {
			if !c.StatusIsActive(q) {
				return
			}
			wet(st.src<<3 | next)
			if st.waves > 2 {
				return
			}
			ai := aiWave
			ai.FlatDmg = burstWaveDmg[c.TalentBurst()] * c.MaxHP()
			s.QueueAttack(&ai, waveHitmark, waveHitmark)
			st.waves++
		})
		if cons >= 6 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !blessed(h) || h.ActorIndex != s.Active() || h.ActorIndex == c.Index || c.StatusIsActive(c6ICD) || h.Dmg == 0 {
					return
				}
				c.AddStatus(c6ICD, 138, true)
				ai := aiC6
				ai.FlatDmg = 0.15 * c.MaxHP()
				s.QueueAttack(&ai, waveHitmark, waveHitmark)
			})
		}
	}
}
