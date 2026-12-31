package odette

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Odette, newFlat, "d0a1b37472e14399") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	s.StellarReactions(true, true)
	st := flat.Keep(s, &struct {
		danceSrc, a1Src, c2Src int
		next                   danceDoubleAttackType
		self, others           int // stacks of a1
		frac                   float64
	}{})
	var (
		dance   = s.Key(danceDoubleKey)
		upgrade = s.Key(danceDoubleUpgradeKey)
		recast  = s.Key(skillRecastKey)
		partICD = s.Key(particleICDKey)
		c4ICD   = s.Key(c4ICDKey)
		dream   = s.Key(swansDreamKey)
		field   = s.PolestarField()
		swirl   = s.RadianceSwirl()
	)
	radiance := func() radianceState {
		if c.StatusIsActive(field) {
			return radianceStellarConduct
		}
		if c.StatusIsActive(swirl) {
			return radianceStellarSwirl
		}
		return radianceNone
	}
	special := func() bool { return c.StatusIsActive(dance) && c.StatusIsActive(recast) }
	c.Alias = func(a action.Action) action.Action {
		if a == action.ActionSkill && special() {
			return flat.SpecialSkill
		}
		return a
	}
	stacks := func(x *int) func() int {
		return func() int {
			if !c.StatusIsActive(dance) {
				return 0
			}
			return *x
		}
	}
	c.Fields = map[string]func() int{"a1-stacks-self": stacks(&st.self), "a1-stacks-other": stacks(&st.others)}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("odette %v[%v]", a, k)
			}
		}
	}
	isStellar := func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagDirectStellarConduct || t == attacks.AttackTagDirectStellarSwirl || t == attacks.AttackTagReactionStellarSwirl
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			ap := combat.NewCircleHitOnTarget(s.Player(), attackOffsets[n], attackHitboxes[n][0])
			if n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), attackOffsets[n], attackHitboxes[n][0], attackHitboxes[n][1])
			}
			normals[n] = append(normals[n], flat.Info{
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
			})
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(strike, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNormalAttack,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{X: -0.2, Y: -0.6}, 3.3, 4.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// a1, a4
	maxStacks, drop := 4, 1
	if cons >= 1 {
		maxStacks, drop = 6, 2
	}
	var a1Tick flat.Fn
	a1Tick = func(src int) {
		if st.a1Src != src || st.self == 0 || st.others == maxStacks || !c.StatusIsActive(dance) {
			return
		}
		delay, m := math.Modf(a1TickRate)
		extra, left := math.Modf(st.frac + m)
		st.frac = left
		c.QueueTask(a1Tick, src, int(delay+extra))
		if s.Active() == c.Index {
			return
		}
		n := min(drop, st.self)
		if cons < 6 {
			st.self -= n
		}
		st.others = min(st.others+n, maxStacks)
	}
	a4 := func() float64 {
		if asc < 4 {
			return 1
		}
		return 1.0 + min(max(c.TotalAtk()-1000, 0)/100*0.015, 0.3)
	}
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	c2Cryo, c2Electro, c2Anemo := s.Key(c2Key+"-"+attributes.Cryo.String()), s.Key(c2Key+"-"+attributes.Electro.String()), s.Key(c2Key+"-"+attributes.Anemo.String())
	var c2Tick flat.Fn
	c2Tick = func(src int) {
		if !c.StatusIsActive(dance) || st.c2Src != src {
			return
		}
		c.QueueTask(c2Tick, src, 60)
		k, ele := c2Electro, attributes.Electro
		switch radiance() {
		case radianceStellarConduct:
		case radianceStellarSwirl:
			k, ele = c2Anemo, attributes.Anemo
		default:
			return
		}
		if near {
			s.AddResistMod(c2Cryo, 2*60, attributes.Cryo, -0.20)
			s.AddResistMod(k, 2*60, ele, -0.20)
		}
	}

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 12*60, true)
			s.QueueParticle(5, attributes.Cryo, c.ParticleDelay)
		}
	}
	base := flat.Info{
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
	}
	lvl := c.TalentSkill()
	var moves [2]flat.Info
	var stellarMoves [2][3]flat.Info
	for t := range moves {
		name, mult, ssc, ssw, off := "\"Plume\" Dance Move", plume, plumeSSC, plumeSSw, info.Point{}
		if t == int(danceDoubleWing) {
			name, mult, ssc, ssw, off = "\"Wing\" Dance Move", wing, wingSSC, wingSSw, info.Point{Y: 1}
		}
		moves[t] = base
		moves[t].Abil = name
		moves[t].Mult = mult[lvl]
		moves[t].At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), off, 4))
		x := moves[t]
		x.Durability = 0
		x.IgnoreDefPercent = 1
		x.AttackTag, x.Abil, x.Mult = attacks.AttackTagDirectStellarConduct, name+stellarConductText, ssc[lvl]
		stellarMoves[t][radianceStellarConduct] = x
		x.AttackTag, x.Abil, x.Mult = attacks.AttackTagDirectStellarSwirl, name+stellarSwirlText, ssw[lvl]
		stellarMoves[t][radianceStellarSwirl] = x
	}
	var tick flat.Fn
	tick = func(x int) {
		src, t := x>>1, x&1
		if st.danceSrc != src || !c.StatusIsActive(dance) {
			return
		}
		s.QueueAttack(&moves[t], 0, 0)
		st.next = danceDoubleAttackType(t ^ 1)
		s.After(tick, x^1, skillTickDelay[t])
		if !c.StatusIsActive(upgrade) {
			return
		}
		r := radiance()
		if r == radianceNone {
			return
		}
		ai := stellarMoves[t][r]
		ai.Mult *= a4()
		s.QueueAttack(&ai, 0, 0)
	}
	start := func(first danceDoubleAttackType, delay int, refresh bool) {
		st.danceSrc = s.F
		c.AddStatus(dance, 1262, false)
		s.After(tick, s.F<<1|int(first), delay)
		if !refresh && asc >= 1 {
			st.self, st.others = maxStacks, 0
			st.a1Src, st.frac = s.F, 0
			a1Tick(s.F)
		}
		if cons >= 2 && asc >= 1 {
			st.c2Src = s.F
			c2Tick(s.F)
		}
	}
	startSkill := flat.Fn(func(int) { start(danceDoublePlume, skillFirstTickDelay, false) })
	startBurst := flat.Fn(func(x int) { start(danceDoubleAttackType(x&1), burstFirstTickDelay, x>>1 != 0) })
	aiSkill := base
	aiSkill.Abil = "Adagio: Phantom Night Dancers"
	aiSkill.Mult = skill[lvl]
	aiSkill.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4))
	aiCoda := base
	aiCoda.Abil = "Coda at Dawn's Tolling"
	aiCoda.ICDTag = attacks.ICDTagOdetteDanceDuo
	aiCoda.ICDGroup = attacks.ICDGroupOdetteDanceDuo
	aiCoda.Mult = codaDoT[lvl]
	aiCoda.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 4.2))
	aiFinal := base
	aiFinal.Durability = 0
	aiFinal.IgnoreDefPercent = 1
	aiC1 := aiFinal
	aiC1.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.5))
	aiFinal.HitlagHaltFrames = 0.04 * 60
	aiFinal.HitlagFactor = 0.01
	aiFinal.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.6))
	final := flat.Fn(func(int) {
		ai, c1 := aiFinal, aiC1
		if radiance() == radianceStellarSwirl {
			ai.Abil, ai.AttackTag, ai.Mult = "Coda at Dawn's Tolling"+stellarSwirlText, attacks.AttackTagDirectStellarSwirl, codaSSw[lvl]*a4()
			c1.Abil, c1.Mult = "Daybreak Finale (C1)"+stellarSwirlText, 4.5
		} else {
			ai.Abil, ai.AttackTag, ai.Mult = "Coda at Dawn's Tolling"+stellarConductText, attacks.AttackTagDirectStellarConduct, codaSSC[lvl]*a4()
			c1.Abil, c1.Mult = "Daybreak Finale (C1)"+stellarConductText, 3
		}
		s.QueueAttack(&ai, 0, 0, particle)
		c.AddStatus(upgrade, 20*60, false)
		if cons >= 1 {
			c1.AttackTag = ai.AttackTag
			c1.Mult *= a4()
			s.QueueAttack(&c1, 0, 0, particle)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		if !special() {
			s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
			c.QueueTask(startSkill, 0, 23)
			c.AddStatus(recast, 394, true)
			c.SetCDWithDelay(action.ActionSkill, 15*60, 14)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
		}
		for _, m := range skillRecastDoTHitmarks {
			s.QueueAttack(&aiCoda, m, m, particle)
		}
		c.QueueTask(final, 0, skillRecastFinalHitmark)
		st.danceSrc = s.F
		s.After(tick, s.F<<1, skillRecastFinalHitmark+skillRecastFirstTickDelay)
		c.SetCD(flat.SpecialSkill, 15*60)
		c.DeleteStatus(recast)
		return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiSlash := base
	aiSlash.Abil = "Presto: Bluebird Finale (Slash)"
	aiSlash.AttackTag = attacks.AttackTagElementalBurst
	aiSlash.ICDTag = attacks.ICDTagElementalBurst
	aiSlash.Mult = burst[c.TalentBurst()]
	aiSlash.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7))
	aiFirst := aiSlash
	aiFirst.StrikeType = attacks.StrikeTypeBlunt
	aiFirst.PoiseDMG = 30
	aiLast := aiSlash
	aiLast.Abil = "Presto: Bluebird Finale (Final)"
	aiLast.Mult = burstFinal[c.TalentBurst()]
	slashes := [...]*flat.Info{&aiFirst, &aiSlash, &aiSlash}
	slash := flat.Fn(func(i int) { s.QueueAttack(slashes[i], 0, 0) })
	buff := burstBuff[c.TalentBurst()]
	own := func(ai *flat.Info) float64 {
		if isStellar(ai.AttackTag) {
			return buff
		}
		return 0
	}
	others := func(ai *flat.Info) float64 { return own(ai) * 0.5 }
	last := flat.Fn(func(int) {
		s.QueueAttack(&aiLast, 0, 0)
		c.AddReactBonusMod(dream, 20*60, true, own)
		if cons >= 4 {
			for i, x := range s.Chars {
				if i != c.Index {
					x.AddReactBonusMod(dream, 20*60, true, others)
				}
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		for i, m := range burstHitmarks {
			c.QueueTask(slash, i, m)
		}
		c.QueueTask(last, 0, finalHitmark)
		x := 0
		if c.StatusIsActive(dance) {
			x = 2 | int(st.next)
		}
		c.QueueTask(startBurst, x, burstSummonFrame)
		c.AddStatus(recast, 6*60+burstSummonFrame, false)
		c.ConsumeEnergy(7)
		c.SetCDWithDelay(action.ActionBurst, 15*60, 0)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectStellarConduct || h.AttackTag == attacks.AttackTagDirectStellarSwirl {
				h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14)
			}
		})
		s.OnStellarContribution(func(h *flat.Hit) { h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14) })
		of := func(i int) *int {
			if i == c.Index {
				return &st.self
			}
			return &st.others
		}
		if asc >= 1 {
			for i, x := range s.Chars {
				n := of(i)
				x.AddReactBonusMod(s.Key(a1Key+"-buff"), -1, false, func(ai *flat.Info) float64 {
					if !isStellar(ai.AttackTag) || !c.StatusIsActive(dance) {
						return 0
					}
					return float64(*n) * 0.15
				})
			}
		}
		if cons >= 2 && asc >= 1 {
			for i, x := range s.Chars {
				n := of(i)
				x.AddStatMod(flat.StatMod{Key: s.Key(c2Key), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
					if !c.StatusIsActive(dance) {
						return 0
					}
					return float64(*n) * 0.07
				}})
			}
		}
		if cons >= 4 {
			aiC4 := base
			aiC4.Durability = 0
			aiC4.IgnoreDefPercent = 1
			aiC4.HitlagHaltFrames = 0.04 * 60
			aiC4.HitlagFactor = 0.01
			aiC4.IsDeployable = true
			aiC4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3))
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !isStellar(h.AttackTag) || c.StatusIsActive(c4ICD) {
					return
				}
				c.AddStatus(c4ICD, 3.5*60, true)
				ai := aiC4
				if radiance() == radianceStellarSwirl {
					ai.Abil, ai.AttackTag, ai.Mult = "Odette C4"+stellarSwirlText, attacks.AttackTagDirectStellarSwirl, 0.99
				} else {
					ai.Abil, ai.AttackTag, ai.Mult = "Odette C4"+stellarConductText, attacks.AttackTagDirectStellarConduct, 0.66
				}
				s.QueueAttack(&ai, 5, 5)
			})
		}
		if cons >= 6 {
			raise := func(h *flat.Hit) {
				if !c.StatusIsActive(dance) {
					return
				}
				if h.ActorIndex == c.Index {
					if st.self > 0 {
						h.Elevation += 0.45
					}
				} else if st.others > 0 {
					h.Elevation += 0.25
				}
			}
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarConduct || h.AttackTag == attacks.AttackTagDirectStellarSwirl {
					raise(h)
				}
			})
			s.OnStellarContribution(raise)
		}
	}
}
