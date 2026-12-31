package zibai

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

func init() { flat.RegisterChar(keys.Zibai, newFlat, "932ddfa30f263033") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 18, 7
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	st := flat.Keep(s, &struct {
		radiance, elevation float64
		skillSrc, used      int
	}{})
	var (
		skillOn = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
		hitICD  = s.Key(radianceNAICDKey)
		moonICD = s.Key(radianceLCrICDKey)
		a1K     = s.Key(a1Key)
		c1K     = s.Key(c1Key)
		c4K     = s.Key(c4Key)
		c6K     = s.Key(c6Key)
	)
	shifted := func() bool { return c.StatusIsActive(skillOn) }
	c.Mixed = map[string]func() (float64, bool){"radiance": func() (float64, bool) {
		if shifted() {
			return st.radiance, false
		}
		return 0, true
	}}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && shifted() && st.radiance >= 70 }
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && shifted() && st.radiance < 70 }
	c.KeepsNormals = func() bool { return cons >= 4 && shifted() }

	gain := 1.0
	if cons >= 6 {
		gain = 1.5
	}
	addRadiance := func(amt float64) { st.radiance = min(st.radiance+amt*gain, maxRadiance) }
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) || s.Rand.Float64() > 0.67 {
			return
		}
		c.AddStatus(partICD, 2*60, true)
		s.QueueParticle(1, attributes.Geo, c.ParticleDelay)
	}
	shine := func(*flat.Hit) {
		if !c.StatusIsActive(hitICD) {
			c.AddStatus(hitICD, 0.5*60, true)
			addRadiance(5)
		}
	}
	circle := func(y, r float64) *flat.Pattern {
		return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: y}, r))
	}

	// attack
	var normals, shiftNormals [normalHitNum][]flat.Info
	for n := range normals {
		for i := range attackHitmarks[n] {
			box := attackHitboxes[n]
			at := circle(attackOffsets[n][i], box[0])
			if n == 1 || n == 2 {
				at = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n][i]}, box[0], box[1]))
			}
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
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at,
			}
			normals[n] = append(normals[n], ai)
			ai.StrikeType, ai.PoiseDMG = attacks.StrikeTypeBlunt, attackPoiseDmg[n][i]
			ai.Element, ai.IgnoreInfusion, ai.UseDef = attributes.Geo, true, true
			ai.Mult = skillAttack[n][i][c.TalentSkill()]
			ai.HitlagHaltFrames = skillAttackHitlagHaltFrame[n][i] * 60
			shiftNormals[n] = append(shiftNormals[n], ai)
		}
	}
	aiLast := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Normal 4" + lunarCrystallizeAbil,
		AttackTag:        attacks.AttackTagDirectLunarCrystallize,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Geo,
		IgnoreInfusion:   true,
		Durability:       25,
		UseDef:           true,
		IgnoreDefPercent: 1,
		At:               circle(2.5, 4),
	}
	last := flat.Fn(func(int) {
		more := 0.0
		if cons >= 4 && c.StatusIsActive(c4K) {
			c.DeleteStatus(c4K)
			more = 2.5 - 1.0
		}
		aiLast.Mult = skillLastAttackBonus[c.TalentSkill()] * (1 + more)
		s.QueueAttack(&aiLast, 0, 0, particle, shine)
	})
	normal := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	shiftNormal := flat.Fn(func(x int) {
		s.QueueAttack(&shiftNormals[x>>1][x&1], 0, 0, particle, shine)
		if x>>1 == 3 && full {
			c.QueueTask(last, 0, 20)
		}
	})
	c.Attack = func(flat.Params) flat.Anim {
		n, hit := c.NormalCounter, normal
		if shifted() {
			hit = shiftNormal
		}
		for i, h := range attackHitmarks[n] {
			c.QueueTask(hit, n<<1|i, h)
		}
		a := c.NormalAnim(attackFrames, attackFrames[n][action.ActionDash])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges, shiftCharges [2]flat.Info
	for i := range charges {
		ai := flat.Info{
			Abil:               "Charge",
			ActorIndex:         c.Index,
			AttackTag:          attacks.AttackTagExtra,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               charge[i][c.TalentAttack()],
			HitlagFactor:       chargeHitHaltTime[i],
			HitlagHaltFrames:   chargeHitHaltTime[i] * 60,
			CanBeDefenseHalted: chargeCanBeDefHalt[i],
			At:                 circle(chargeOffsets[i], chargeRadius[i]),
		}
		charges[i] = ai
		ai.StrikeType, ai.PoiseDMG = attacks.StrikeTypeBlunt, 60
		ai.Element, ai.IgnoreInfusion, ai.UseDef = attributes.Geo, true, true
		ai.Mult = skillCharge[i][c.TalentSkill()]
		shiftCharges[i] = ai
	}
	c.Charge = func(flat.Params) flat.Anim {
		hits := &charges
		if shifted() {
			hits = &shiftCharges
		}
		for i := range hits {
			s.QueueAttack(&hits[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	aiShift := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lunar Phase Shift (0 dmg)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		At:         circle(1.3, 3.1),
	}
	var ticker flat.Fn
	ticker = func(src int) {
		if st.skillSrc == src && shifted() {
			addRadiance(1)
			s.After(ticker, src, 6)
		}
	}
	shift := flat.Fn(func(int) {
		ticker(st.skillSrc)
		if asc >= 1 {
			c.AddStatus(a1K, 4*60, true)
		}
		if cons >= 1 {
			addRadiance(100)
			c.AddStatus(c1K, 15*60, true)
		}
	})
	var strides [2]flat.Info
	for i := range strides {
		strides[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             skillAbil1,
			AttackTag:        attacks.AttackTagElementalArt,
			StrikeType:       attacks.StrikeTypeBlunt,
			PoiseDMG:         75,
			Element:          attributes.Geo,
			UseDef:           true,
			Durability:       25,
			Mult:             skillStride[i][c.TalentSkill()],
			HitlagHaltFrames: 0.02 * 60,
			HitlagFactor:     0.01,
			At:               circle(2.5, 3.5),
		}
	}
	moon := &strides[1]
	moon.Abil, moon.AttackTag = skillAbil2, attacks.AttackTagDirectLunarCrystallize
	moon.Durability, moon.IgnoreDefPercent, moon.PoiseDMG = 0, 1, 50
	descent := 0.6
	if cons >= 2 && full {
		descent += c2Mult - a4Mult
	}
	var splendor flat.CB
	if cons >= 4 {
		splendor = func(*flat.Hit) { c.AddStatus(c4K, 30*60, false) }
	}
	stride := flat.Fn(func(i int) {
		if i == 1 {
			moon.FlatDmg = 0
			if asc >= 1 && c.StatusIsActive(a1K) {
				moon.FlatDmg = descent * c.TotalDef()
			}
		}
		s.QueueAttack(&strides[i], 0, 0, particle, splendor)
	})
	strideMax := 4
	if cons >= 1 {
		strideMax = 5
	}
	c.Skill = func(flat.Params) flat.Anim {
		if shifted() {
			for i, h := range skillStrideHitmark {
				c.QueueTask(stride, i, h)
			}
			c.DeleteStatus(moonICD)
			st.used++
			if cons < 6 {
				st.radiance = max(st.radiance-70, 0)
			} else {
				st.elevation = max((st.radiance-70)*0.016, 0)
				c.AddStatus(c6K, 3*60, true)
				st.radiance = 0
			}
			if st.used >= strideMax {
				c.DeleteStatus(skillOn)
			}
			return flat.AbilAnim(skillSkillFrames, skillSkillFrames[action.ActionDash], action.SkillState)
		}
		s.QueueAttack(&aiShift, skillHitmark, skillHitmark)
		c.AddStatus(skillOn, 15*60+skillHitmark, true)
		c.SetCDWithDelay(action.ActionSkill, 18*60, skillHitmark)
		st.used = 0
		st.skillSrc = s.F
		c.QueueTask(shift, 0, skillHitmark)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	var bursts [2]flat.Info
	for i := range bursts {
		bursts[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Burst",
			AttackTag:  attacks.AttackTagElementalBurst,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   75,
			Element:    attributes.Geo,
			Durability: 25,
			Mult:       burst[i][c.TalentBurst()],
			UseDef:     true,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.7)),
		}
	}
	second := &bursts[1]
	second.Abil += lunarCrystallizeAbil
	second.AttackTag = attacks.AttackTagDirectLunarCrystallize
	second.Durability, second.IgnoreDefPercent, second.PoiseDMG = 0, 1, 100
	c.Burst = func(flat.Params) flat.Anim {
		for i, h := range burstHitmarks {
			s.QueueAttack(&bursts[i], h, h)
		}
		c.ExtendStatus(skillOn, 1.7*60)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev != c.Index {
				return
			}
			c.DeleteStatus(skillOn)
			if cons >= 4 {
				c.DeleteStatus(c4K)
				c.NormalCounter = 0
			}
		})
		s.OnReact(func(*flat.Hit) {
			if shifted() && !c.StatusIsActive(moonICD) {
				c.AddStatus(moonICD, 4*60, true)
				addRadiance(35)
			}
		}, flat.LunarCrystallize)
		if asc >= 1 {
			s.OnHarmony(func(*flat.Hit) { c.AddStatus(a1K, 4*60, true) })
		}
		if asc >= 4 {
			hydros, geos := 0, 0
			for _, x := range s.Chars {
				switch {
				case x == c:
				case x.Base.Element == attributes.Hydro:
					hydros++
				case x.Base.Element == attributes.Geo:
					geos++
				}
			}
			v := [...]float64{0.15 * float64(geos), 60.0 * float64(hydros)}
			s.StatMods(a4Key, -1, false, []attributes.Stat{attributes.DEFP, attributes.EM}, func(i int) float64 { return v[i] })(c)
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
			spent := flat.Fn(func(int) { c.DeleteStatus(c1K) })
			c.AddReactBonusMod(s.Key(c1Key+"-buff"), -1, false, func(ai *flat.Info) float64 {
				if ai.ActorIndex != c.Index || !c.StatusIsActive(c1K) || ai.Abil != skillAbil2 {
					return 0
				}
				c.QueueTask(spent, 0, 1)
				return 2.20
			})
		}
		if cons >= 2 {
			k := s.Key(c2Key + "-buff")
			for _, x := range s.Chars {
				x.AddReactBonusMod(k, -1, false, func(ai *flat.Info) float64 {
					if shifted() && (ai.AttackTag == attacks.AttackTagReactionLunarCrystallize || ai.AttackTag == attacks.AttackTagDirectLunarCrystallize) {
						return 0.3
					}
					return 0
				})
			}
		}
		if cons >= 6 {
			raise := func(tag attacks.AttackTag) func(*flat.Hit) {
				return func(h *flat.Hit) {
					if h.AttackTag == tag && c.StatusIsActive(c6K) && h.ActorIndex == c.Index {
						h.Elevation += st.elevation
					}
				}
			}
			s.OnApply(raise(attacks.AttackTagDirectLunarCrystallize))
			s.OnContribution(raise(attacks.AttackTagReactionLunarCrystallize))
		}
	}
}
