package linnea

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

func init() { flat.RegisterChar(keys.Linnea, newFlat, "dfafb89af3735063") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 13, 5
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	st := flat.Keep(s, &struct {
		recasts int
		recast  int // frame of the last press of the skill
		lumi    int // frame of what has summoned Lumi
		next    int // of her attacks in Super Power form
		stacks  int // of C1
		crush   flat.Hit
	}{})
	st.crush.ActorIndex = c.Index
	var (
		recastK  = s.Key(skillRecastKey)
		standard = s.Key(skillStandardPower)
		super    = s.Key(skillSuperPower)
		partICD  = s.Key(particleICDKey)
		a1K      = s.Key(a1Key)
		c1K      = s.Key(c1Key)
	)
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(recastK) }
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionAttack || k != "travel" || v < 0 {
				flat.Refuse("linnea %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack; gcsim gives an error for her aimed shots
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         box,
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travel)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// Lumi's attacks; she stands where the enemy does
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, particleICD, true)
		s.QueueParticle(particleCount, attributes.Geo, c.ParticleDelay)
	}
	at := s.Target().Pos()
	var pounds [2]flat.Info
	for i := range pounds {
		pounds[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Lumi Pound-Pound Pummeler %v", i+1),
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   35,
			Element:    attributes.Geo,
			Durability: 25,
			Mult:       skillPound[c.TalentSkill()],
			UseDef:     true,
			At:         s.Pattern(combat.NewCircleHitOnTarget(at, nil, 3)),
		}
	}
	lunar := func(abil string, poise, mult, radius float64) flat.Info {
		return flat.Info{
			ActorIndex:       c.Index,
			Abil:             abil,
			AttackTag:        attacks.AttackTagDirectLunarCrystallize,
			StrikeType:       attacks.StrikeTypeBlunt,
			PoiseDMG:         poise,
			Element:          attributes.Geo,
			Mult:             mult,
			UseDef:           true,
			IgnoreDefPercent: 1,
			At:               s.Pattern(combat.NewCircleHitOnTarget(at, nil, radius)),
		}
	}
	aiHeavy := lunar(skillOverdriveAbil, 75, skillHeavy[c.TalentSkill()], 4)
	aiMillion := lunar(skillMillionAbil, 150, skillMillion[c.TalentSkill()], 5)
	who := 0
	for _, x := range s.Ref.Player.Chars() {
		if x.Base.Element == attributes.Hydro || x.Base.Element == attributes.Geo {
			who |= 1 << x.Index()
		}
	}
	c2 := func() {
		if cons >= 2 && full {
			s.TellHarmony(&st.crush)
			s.Harmony(who, c.Index)
		}
	}
	million := flat.Fn(func(int) {
		ai := aiMillion
		var x attributes.Stats
		c.Snapshot(&ai, &x)
		if cons >= 2 {
			x[attributes.CD] += 1.5
		}
		s.QueueAttackWithSnap(&ai, &x, c.Base.Level, 0, particle)
		c2()
	})
	second := flat.Fn(func(src int) {
		if st.lumi == src {
			s.QueueAttack(&pounds[1], 0, 0, particle)
		}
	})
	pound := func(src int) {
		s.QueueAttack(&pounds[0], 0, 0, particle)
		s.After(second, src, skillPoundSecondHitDelay)
	}
	var usual, strong flat.Fn
	usual = func(src int) {
		if st.lumi != src || !c.StatusIsActive(standard) {
			return
		}
		pound(src)
		s.After(usual, src, skillStandardInterval)
	}
	advance := func() {
		if s.Moondrifts() > 0 {
			st.next = (st.next + 1) % len(skillSequence)
		}
	}
	strong = func(src int) {
		if st.lumi != src || !c.StatusIsActive(super) {
			return
		}
		if skillSequence[st.next] == skillHeavyAttack && s.Moondrifts() > 0 {
			s.QueueAttack(&aiHeavy, 0, 0, particle)
			c2()
		} else {
			pound(src)
		}
		advance()
		s.After(strong, src, skillSuperInterval[st.next])
	}

	// summons
	shred := -0.15
	if full {
		shred = -(0.15 + 0.15)
	}
	var a1 flat.Fn
	a1 = func(src int) {
		if st.lumi != src || !c.StatusIsActive(standard) && !c.StatusIsActive(super) {
			return
		}
		s.AddResistMod(a1K, 1.5*60, attributes.Geo, shred)
		s.After(a1, src, 60)
	}
	summon := func(form flat.Key, src int) {
		c.DeleteStatus(standard)
		c.DeleteStatus(super)
		c.AddStatus(form, skillDur, false)
		st.next = 0
		if form == super {
			st.next = 1
			advance()
		}
		st.lumi = src
		if asc >= 1 {
			a1(src)
		}
	}
	summonStandard := flat.Fn(func(src int) {
		summon(standard, src)
		s.After(usual, src, skillStandardStart)
	})
	summonSuper := flat.Fn(func(src int) {
		summon(super, src)
		s.After(strong, src, skillSuperInterval[1])
	})

	// skill; Lumi comes in Super Power form unless it is pressed again
	unlessRecast := flat.Fn(func(arg int) {
		if src := arg >> 3; st.recast == src && st.recasts == arg&7 {
			summonSuper(src)
		}
	})
	wait := func(n int) {
		c.AddStatus(recastK, skillRecastDur+n, true)
		st.recast = s.F
		c.QueueTask(unlessRecast, s.F<<3|st.recasts, skillRecastDur+n)
	}
	most := 6
	if cons >= 6 {
		most = 18
	}
	stack := func() {
		if !c.StatusIsActive(c1K) {
			st.stacks = 0
		}
		c.AddStatus(c1K, 10*60, true)
		st.stacks = min(st.stacks+most, 18)
	}
	c.Skill = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(recastK) {
			c.DeleteStatus(standard)
			c.DeleteStatus(super)
			st.recasts = 0
			wait(skillFrames[action.ActionSkill])
			c.SetCD(action.ActionSkill, skillCD)
			if cons >= 1 {
				stack()
			}
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
		}
		if st.recasts++; st.recasts < 4 {
			wait(skillRecastFrames[action.ActionSkill])
			return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionSwap], action.SkillState)
		}
		c.DeleteStatus(recastK)
		summon(standard, s.F)
		s.After(million, 0, skillMillionTonHitmark)
		s.After(usual, s.F, skillMillionTonHitmark+skillStandardStart)
		return flat.AbilAnim(skillMillionFrames, skillMillionFrames[action.ActionDash], action.SkillState)
	}

	// burst
	lvl := c.TalentBurst()
	heal := flat.Fn(func(int) {
		s.Heal(c.Index, -1, burstInitialFlat[lvl]+burstInitialDef[lvl]*c.TotalDef(), c.Stat(attributes.Heal))
	})
	healTick := flat.Fn(func(int) {
		s.Heal(c.Index, s.Active(), burstTickFlat[lvl]+burstTickDef[lvl]*c.TotalDef(), c.Stat(attributes.Heal))
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.lumi = s.F
		if c.StatusIsActive(standard) {
			s.After(summonStandard, s.F, firstSkillHitDelay)
		} else {
			s.After(summonSuper, s.F, firstSkillHitDelay)
		}
		c.QueueTask(heal, 0, initialHeal)
		for i := range 12 {
			c.QueueTask(healTick, 0, initialHeal+i*healInterval+60)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(energyDrainDelay)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSkill], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			em := func() float64 {
				return (c.NonExtraStat(attributes.BaseDEF)*(1+c.NonExtraStat(attributes.DEFP)) + c.NonExtraStat(attributes.DEF)) * 0.05
			}
			for _, x := range s.Chars {
				if x.Ref.Moonsign == 0 || x == c {
					continue
				}
				x.AddStatMod(flat.StatMod{Key: s.Key(a4Key), Dur: -1, Hitlag: true, Stat: attributes.EM, Fn: func() float64 {
					if s.Active() != x.Index {
						return 0
					}
					return em()
				}})
			}
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key), Dur: -1, Hitlag: true, Stat: attributes.EM, Fn: func() float64 {
				if s.Active() != c.Index && s.ActiveChar().Ref.Moonsign != 0 {
					return 0
				}
				return em()
			}})
		}
		base := func() float64 { return min(c.TotalDef()/100.0*0.007, 0.14) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectLunarCrystallize {
				h.BaseDmgBonus += base()
			}
		})
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagReactionLunarCrystallize {
				h.BaseDmgBonus += base()
			}
		})
		if cons >= 1 {
			k, scale := 1, 1.0
			if cons >= 6 {
				k, scale = 2, 1.5
			}
			has := func() bool { return st.stacks > 0 && c.StatusIsActive(c1K) }
			// spent is how many stacks a hit takes, and what each of them gives
			spent := func(h *flat.Hit) (int, float64) {
				if h.ActorIndex == c.Index && h.Abil == skillMillionAbil {
					return min(st.stacks, 5*k), 1.5 * scale
				}
				return min(st.stacks, k), 0.75 * scale
			}
			add := func(h *flat.Hit) {
				if has() {
					n, x := spent(h)
					h.FlatDmg += c.TotalDef() * x * float64(n)
				}
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagReactionLunarCrystallize:
				case attacks.AttackTagDirectLunarCrystallize:
					add(h)
				default:
					return
				}
				if has() {
					n, _ := spent(h)
					st.stacks -= n
				}
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionLunarCrystallize {
					add(h)
				}
			})
			s.OnHarmony(func(*flat.Hit) { stack() })
		}
		if cons >= 2 {
			m := flat.StatMod{Key: s.Key(c2Key), Dur: 8 * 60, Hitlag: true, Stat: attributes.CD, Val: 0.4}
			s.OnHarmony(func(*flat.Hit) {
				for i, x := range s.Chars {
					if who>>i&1 != 0 {
						x.AddStatMod(m)
					}
				}
			})
		}
		if cons >= 4 {
			own := flat.StatMod{Key: s.Key(c4KeySelf), Dur: 5 * 60, Hitlag: true, Stat: attributes.DEFP, Val: 0.25}
			var actives []flat.StatMod
			for i := range s.Chars {
				actives = append(actives, flat.StatMod{Key: s.Key(c4Key), Dur: 5 * 60, Hitlag: true, Stat: attributes.DEFP, Fn: func() float64 {
					if s.Active() != i {
						return 0
					}
					return 0.25
				}})
			}
			s.OnHarmony(func(*flat.Hit) {
				for i, x := range s.Chars {
					x.AddStatMod(actives[i])
				}
				c.AddStatMod(own)
			})
		}
		if cons >= 6 && full {
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectLunarCrystallize {
					h.Elevation += 0.25
				}
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionLunarCrystallize {
					h.Elevation += 0.25
				}
			})
		}
	}
}
