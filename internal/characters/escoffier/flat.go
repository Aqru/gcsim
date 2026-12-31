package escoffier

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

func init() { flat.RegisterChar(keys.Escoffier, newFlat, "49f60e57c9096c15") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ skillSrc, travel, a1Src, c2, c4, c6 int }{})
	var (
		skillK  = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
		bladeK  = s.Key(skillAlignedICDKey)
		a1K     = s.Key(a1key)
		a4Cryo  = s.Key("escoffier-a4-shred-cryo")
		a4Hydro = s.Key("escoffier-a4-shred-hydro")
		c1K     = s.Key(c1Key)
		c2K     = s.Key(c2Key)
		c6IK    = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "travel" {
				flat.Refuse("escoffier %v[%v]", a, k)
			}
		}
	}
	c.Fields = map[string]func() int{
		"c2-count": func() int { return st.c2 },
		"c4-count": func() int { return st.c4 },
		"c6-count": func() int { return st.c6 },
	}

	// a4 is at its best only with nobody but hydro and cryo
	cold := 0
	for _, x := range s.Chars {
		if x.Base.Element == attributes.Hydro || x.Base.Element == attributes.Cryo {
			cold++
		}
	}
	shred := -a4Shred[cold]
	a4 := func(*flat.Hit) {
		if asc >= 4 {
			s.AddResistMod(a4Cryo, a4Dur, attributes.Cryo, shred)
			s.AddResistMod(a4Hydro, a4Dur, attributes.Hydro, shred)
		}
	}
	c1On := cons >= 1 && asc >= 4 && cold == len(s.Chars)
	c1Hit := func(h *flat.Hit) {
		if h.Element == attributes.Cryo {
			h.Stats[attributes.CD] += 0.60
		}
	}
	c1 := func() {
		if c1On {
			for _, x := range s.Chars {
				x.AddAttackMod(c1K, c1Dur, true, c1Hit)
			}
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum][2]flat.Info
	for n := range normals {
		for i := range attack[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][i][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   0.06 * 60,
				CanBeDefenseHalted: true,
			}
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]
			if n == 0 {
				ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1]))
			} else {
				ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), off, box[0]))
			}
			if n == 1 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			normals[n][i] = ai
		}
	}
	normalHit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range attack[n] {
			c.QueueTask(normalHit, n<<1|i, marks[i])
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
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.10,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -1.2}, 3.3, 3.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, false)
			s.QueueParticle(4, attributes.Cryo, c.ParticleDelay)
		}
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Low-Temperature Cooking",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupEscoffierSkill,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skillInital[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	aiTick := aiSkill
	aiTick.Abil, aiTick.Mult = "Frosty Parfait", skillDot[c.TalentSkill()]
	aiTick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5))
	aiC6 := aiSkill
	aiC6.Abil, aiC6.Mult = "Special-Grade Frozen Parfait (C6)", c6Scaling
	aiC6.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4))
	aiBlade := aiSkill
	aiBlade.Abil, aiBlade.Mult = "Surging Blade ("+c.Base.Key.String()+")", arkhe[c.TalentSkill()]
	aiBlade.ICDTag, aiBlade.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
	aiBlade.StrikeType, aiBlade.Durability = attacks.StrikeTypeSpear, 0
	tick := flat.Fn(func(src int) {
		if st.skillSrc == src {
			s.QueueAttack(&aiTick, 0, st.travel, a4)
		}
	})
	blade := flat.Fn(func(int) {
		if !c.StatusIsActive(bladeK) {
			c.AddStatus(bladeK, skillAlignedICD, true)
			s.QueueAttack(&aiBlade, 0, 0, a4)
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 5
		}
		st.travel = travel
		s.QueueAttack(&aiSkill, skillInitHitmark, skillInitHitmark, particle, a4)
		st.skillSrc = s.F
		for i := range skillTicks {
			s.After(tick, s.F, skillFirstTickDelay+ceil(skillInterval*float64(i)))
		}
		c.AddStatus(skillK, skillFirstTickDelay+ceil((skillTicks-1)*skillInterval), false)
		c.QueueTask(blade, 0, skillAlignedHitmark)
		c.SetCDWithDelay(action.ActionSkill, skillCD, 22)
		c1()
		if cons >= 2 {
			c.AddStatus(c2K, c2Dur, true)
			st.c2 = 5
		}
		if cons >= 6 {
			st.c6 = c6Limit
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := aiSkill
	aiBurst.Abil, aiBurst.AttackTag, aiBurst.Mult = "Scoring Cuts", attacks.AttackTagElementalBurst, burst[c.TalentBurst()]
	aiBurst.ICDTag, aiBurst.ICDGroup = attacks.ICDTagNone, attacks.ICDGroupDefault
	aiBurst.Durability = 50
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 7))
	burstHit := flat.Fn(func(int) { s.QueueAttack(&aiBurst, 0, 0, a4) })
	burstHeal := flat.Fn(func(int) {
		s.Heal(c.Index, -1, burstHealFlat[c.TalentBurst()]+burstHealPer[c.TalentBurst()]*c.TotalAtk(), c.Stat(attributes.Heal))
	})
	c4 := cons >= 4 && asc >= 1
	diet := flat.Fn(func(src int) {
		if st.a1Src != src {
			return
		}
		scale := a1Scaling
		if c4 && st.c4 > 0 && s.Rand.Float64() <= c.Stat(attributes.CR) {
			c.AddEnergy(c4Regen)
			st.c4--
			scale += c4ExtraScaling
		}
		s.Heal(c.Index, s.Active(), scale*c.TotalAtk(), c.Stat(attributes.Heal))
	})
	meals := a1Count
	if c4 {
		meals += c4Extra
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(burstHit, 0, hitmark)
		c.QueueTask(burstHeal, 0, initialHeal)
		if asc >= 1 {
			st.a1Src = s.F
			if c4 {
				st.c4 = c4Limit
			}
			for i := range meals {
				c.QueueTask(diet, s.F, a1FirstTick+ceil(a1Interval*float64(i)))
			}
			c.AddStatus(a1K, a1FirstTick+ceil(float64(meals-1)*a1Interval), true)
		}
		c.SetCD(action.ActionBurst, burstCD*60)
		c.ConsumeEnergy(5)
		c1()
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if c1On {
			s.OnStellarContribution(func(h *flat.Hit) {
				if s.Chars[h.ActorIndex].AttackModIsActive(c1K) {
					h.Stats[attributes.CD] += 0.60
				}
			})
		}
		if cons >= 2 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index || h.ActorIndex != s.Active() || st.c2 <= 0 || h.Element != attributes.Cryo || !c.StatusIsActive(c2K) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
					attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
					h.FlatDmg += c.TotalAtk() * c2Per
					st.c2--
				}
			})
		}
		if cons >= 6 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() || st.c6 <= 0 || !c.StatusIsActive(skillK) || c.StatusIsActive(c6IK) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
					c.AddStatus(c6IK, c6ICD, true)
					s.QueueAttack(&aiC6, 0, st.travel, a4)
					st.c6--
				}
			})
		}
	}
}
