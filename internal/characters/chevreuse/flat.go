package chevreuse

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

func init() { flat.RegisterChar(keys.Chevreuse, newFlat, "6bb35eaa4b841bf3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		ball, c6Queued bool
		c4Shots        int
		c6             [info.MaxChars]int
		a4             float64
	}{})
	var (
		a1Pyro    = s.Key("chev-a1-pyro")
		a1Electro = s.Key("chev-a1-electro")
		a4        = s.Key("chev-a4")
		healing   = s.Key(skillHealKey)
		partICD   = s.Key(particleICDKey)
		arkheICD  = s.Key(arkheICDKey)
		c1ICD     = s.Key(c1ICDKey)
		c2ICD     = s.Key(c2ICDKey)
		c4        = s.Key(c4StatusKey)
	)
	c.Fields = map[string]func() int{"overcharged-ball": func() int {
		if st.ball {
			return 1
		}
		return 0
	}}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("chevreuse %v[%v]", a, k)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 0 || n == 2 && i == 0 || n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attackStrikeTypes[n][i],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		hm := attackHitmarks[n]
		for i, m := range hm {
			s.QueueAttack(&normals[n][i], m, m)
		}
		a := c.NormalAnim(attackFrames, hm[len(hm)-1])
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

	// what the skill does besides
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Short-Range Rapid Interdiction Fire",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skillPress[c.TalentSkill()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Target(), info.Point{Y: -0.5}, 2, 6)),
	}
	aiHold, aiBall, aiArkhe := aiPress, aiPress, aiPress
	aiHold.Abil = "Short-Range Rapid Interdiction Fire [Hold]"
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewBoxHitOnTarget(s.Target(), info.Point{Y: -0.5}, 3, 7))
	aiBall.Abil = "Short-Range Rapid Interdiction Fire [Overcharged]"
	aiBall.StrikeType = attacks.StrikeTypeBlunt
	aiBall.PoiseDMG = 125
	aiBall.Mult = skillOvercharged[c.TalentSkill()]
	aiBall.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	aiArkhe.Abil = "Surging Blade (" + c.Base.Key.String() + ")"
	aiArkhe.Durability = 0
	aiArkhe.Mult = arkhe[c.TalentSkill()]
	aiArkhe.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2))
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 10*60, false)
		s.QueueParticle(4, attributes.Pyro, c.ParticleDelay)
	}
	blade := func(delay int) flat.CB {
		return func(*flat.Hit) {
			if c.StatusIsActive(arkheICD) {
				return
			}
			c.AddStatus(arkheICD, 10*60, true)
			s.QueueAttack(&aiArkhe, delay, delay)
		}
	}
	bladePress := blade(skillPressArkheHitmark - skillPressHitmark)
	bladeHold := blade(skillHoldArkheHitmark - skillHoldHitmark)
	var onC2 flat.CB
	if cons >= 2 {
		bomb := func(x float64) flat.Info {
			ai := aiPress
			ai.Abil = "Sniper Induced Explosion (C2)"
			ai.ICDTag = attacks.ICDTagElementalArt
			ai.StrikeType = attacks.StrikeTypeBlunt
			ai.PoiseDMG = 25
			ai.Mult = 1.2
			ai.At = s.Pattern(combat.NewCircleHitOnTarget(info.CalcOffsetPoint(s.Target().Pos(), info.Point{X: x}, s.Player().Direction()), nil, 3))
			return ai
		}
		left, right := bomb(-1.5), bomb(1.5)
		delay := func() int { return int(60 * (0.6 + s.Rand.Float64()*(1-0.6))) }
		onC2 = func(*flat.Hit) {
			if c.StatusIsActive(c2ICD) {
				return
			}
			c.AddStatus(c2ICD, 10*60, true)
			d1, d2 := delay(), delay()
			s.QueueAttack(&left, d1, d1)
			s.QueueAttack(&right, d2, d2)
		}
	}
	var c6Stack [3]func(*flat.Char)
	for i := range c6Stack {
		c6Stack[i] = s.StatMods(fmt.Sprintf("chev-c6-%v-stack", i+1), 8*60, true, []attributes.Stat{attributes.PyroP, attributes.ElectroP}, func(int) float64 { return 0.20 })
	}
	c6 := func(x *flat.Char) {
		if cons < 6 {
			return
		}
		n := &st.c6[x.Index]
		c6Stack[*n](x)
		*n = (*n + 1) % 3
	}
	c6Heal := flat.Fn(func(int) {
		if cons < 6 {
			return
		}
		st.c6Queued = false
		for _, x := range s.Chars {
			c6(x)
		}
		s.Heal(c.Index, -1, 0.1*c.MaxHP(), c.Stat(attributes.Heal))
	})
	var heal flat.Fn
	heal = func(int) {
		if !c.StatusIsActive(healing) {
			return
		}
		s.Heal(c.Index, s.Active(), skillHpRegen[c.TalentSkill()]*c.MaxHP()+skillHpFlat[c.TalentSkill()], c.Stat(attributes.Heal))
		c6(s.ActiveChar())
		s.After(heal, 0, skillHealInterval)
	}
	startHeal := flat.Fn(func(int) {
		on := c.StatusIsActive(healing)
		c.AddStatus(healing, 12*60+1, false)
		if on {
			return
		}
		s.After(heal, 0, skillHealInterval)
		if st.c6Queued {
			return
		}
		st.c6Queued = true
		s.After(c6Heal, 0, 12*60)
	})
	a4Atk := func() float64 { return st.a4 }
	a4Buff := flat.Fn(func(int) {
		if asc < 4 {
			return
		}
		st.a4 = min(c.MaxHP()/1000*0.01, 0.4)
		for _, x := range s.Chars {
			if x.Base.Element == attributes.Pyro || x.Base.Element == attributes.Electro {
				x.AddStatMod(flat.StatMod{Key: a4, Dur: 30 * 60, Hitlag: true, Stat: attributes.ATKP, Fn: a4Atk})
			}
		}
	})

	// skill
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] == 0 {
			s.QueueAttack(&aiPress, skillPressHitmark, skillPressHitmark, particle, bladePress)
			s.After(startHeal, 0, skillPressCDStart)
			c.SetCDWithDelay(action.ActionSkill, 15*60, skillPressCDStart)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionDash], action.SkillState)
		}
		hold := min(max(p["hold"], 1), 301) - 1
		cd := hold + skillHoldCDStart
		ai := &aiHold
		if st.ball {
			ai = &aiBall
			st.ball = false
			s.After(a4Buff, 0, cd)
		}
		if c.StatusIsActive(c4) {
			if st.c4Shots--; st.c4Shots == 0 {
				c.DeleteStatus(c4)
			}
		} else {
			c.SetCDWithDelay(action.ActionSkill, 15*60, cd)
		}
		s.QueueAttack(ai, hold+skillHoldHitmark, hold+skillHoldHitmark, particle, onC2, bladeHold)
		s.After(startHeal, 0, cd)
		a := flat.AbilAnim(skillHoldFrames, hold+skillHoldFrames[action.ActionDash], action.SkillState)
		if hold != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return hold + skillHoldFrames[next] }
			a.Length += hold
		}
		return a
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Explosive Grenade",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		Element:    attributes.Pyro,
		PoiseDMG:   100,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 6)),
	}
	type mine struct {
		ai flat.Info
		at int
	}
	var mines []mine
	for i, steps := range [][]float64{{0}, {45, 315}, {90, 270}, {135, 225}, {180}} {
		for _, deg := range steps {
			ap := info.AttackPattern{Shape: info.NewCircle(s.Target().Pos(), 6, info.DegreesToDirection(deg).Rotate(s.Player().Direction()), 60)}
			ap.SkipTargets[info.TargettablePlayer] = true
			ai := aiBurst
			ai.Abil = "Secondary Explosive Shell"
			ai.ICDTag = attacks.ICDTagElementalBurst
			ai.ICDGroup = attacks.ICDGroupChevreuseBurstMines
			ai.PoiseDMG = 25
			ai.Durability = 25
			ai.Mult = burstSecondary[c.TalentBurst()]
			ai.At = s.Pattern(ap)
			mines = append(mines, mine{ai, burstHitmark + 24 + 9*i})
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, snapshotDelay, burstHitmark)
		for i := range mines {
			s.QueueAttack(&mines[i].ai, snapshotDelay, mines[i].at)
		}
		if cons >= 4 {
			c.AddStatus(c4, 6*60, true)
			st.c4Shots = 2
		}
		c.ConsumeEnergy(4)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnReact(func(*flat.Hit) { st.ball = true }, flat.Overload)
		s.UtilityDash(c)
		pyro, electro := 0, 0
		for _, x := range s.Chars {
			switch x.Base.Element {
			case attributes.Pyro:
				pyro++
			case attributes.Electro:
				electro++
			}
		}
		if asc < 1 || pyro == 0 || electro == 0 || pyro+electro != len(s.Chars) {
			return
		}
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagOverloadDamage {
				s.AddResistMod(a1Pyro, 6*60, attributes.Pyro, -0.40)
				s.AddResistMod(a1Electro, 6*60, attributes.Electro, -0.40)
			}
		})
		if cons >= 1 {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex == c.Index || h.ActorIndex != s.Active() || c.StatusIsActive(c1ICD) {
					return
				}
				c.AddStatus(c1ICD, 10*60, true)
				s.ActiveChar().AddEnergy(6)
			}, flat.Overload)
		}
	}
}
