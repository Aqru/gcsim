package ineffa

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

func init() { flat.RegisterChar(keys.Ineffa, newFlat, "0104fb2328ab39ae") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		birgitta int
		c2       int // frame of the burst hit whose strike is still to come
		c2Waits  bool
	}{})
	var (
		birgitta = s.Key(birgittaKey)
		partICD  = s.Key(particleICDKey)
		a4On     = s.Key(a4Key)
		c1On     = s.Key(c1Key)
		c4ICD    = s.Key(c4IcdKey)
		c6ICD    = s.Key(c6IcdKey)
	)

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]
			var ap info.AttackPattern
			if n > 1 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			} else {
				ap = combat.NewCircleHitOnTarget(s.Player(), off, box[0])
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
			if n == 3 {
				ai.StrikeType = attacks.StrikeTypeSpear
			}
			normals[n] = append(normals[n], ai)
		}
	}
	swing := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range normals[n] {
			c.QueueTask(swing, n<<1|i, marks[i])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.06,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 2.35)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// shield
	shieldPart, shieldBase := shieldAtk[c.TalentSkill()], shieldFlat[c.TalentSkill()]
	addShield := flat.Fn(func(int) {
		s.AddShield(flat.Shield{
			Type:    shield.IneffaSkill,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Electro,
			HP:      shieldPart*c.TotalAtk() + shieldBase,
			Expires: s.F + 20*60,
		})
		if cons >= 1 {
			c.AddStatus(c1On, 20*60, true)
		}
	})

	// Birgitta
	lunar := func(abil string, mult float64, at info.AttackPattern) *flat.Info {
		return &flat.Info{
			ActorIndex:       c.Index,
			Abil:             abil,
			AttackTag:        attacks.AttackTagDirectLunarCharged,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Electro,
			Mult:             mult,
			IgnoreDefPercent: 1,
			At:               s.Pattern(at),
		}
	}
	aiA1 := lunar("Birgitta (A1)", 0.65, combat.NewCircleHitOnTarget(s.Target(), nil, 4))
	a1 := flat.Fn(func(int) { s.QueueAttack(aiA1, 0, 0) })
	aiTick := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Birgitta",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillDoT[c.TalentSkill()],
		At:         aiA1.At,
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		if s.Rand.Float64() < 0.66 {
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	var discharge flat.Fn
	discharge = func(src int) {
		if st.birgitta != src || !c.StatusIsActive(birgitta) {
			return
		}
		s.QueueAttack(&aiTick, 0, 0, particle)
		if asc >= 1 && s.ThunderCloud() {
			s.After(a1, 0, 38)
		}
		s.After(discharge, src, 119)
	}
	summon := flat.Fn(func(int) {
		st.birgitta = s.F
		c.AddStatus(birgitta, 20*60, false)
		s.After(discharge, s.F, 42)
	})

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Cleaning Mode: Carrier Frequency",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillInitial[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark)
		c.QueueTask(addShield, 0, 4)
		c.QueueTask(summon, 0, skillHitmark+42)
		c.SetCDWithDelay(action.ActionSkill, 16*60, 1)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst; its hit of C2 comes with the next hit on the enemy, or after a second
	aiC2 := lunar("Punishment Edit (C2)", 3, combat.NewCircleHitOnTarget(s.Target(), nil, 6))
	c2 := flat.Fn(func(src int) {
		if st.c2 == src {
			st.c2 = 0
			s.QueueAttack(aiC2, 0, 0)
		}
	})
	var c2CB flat.CB
	if cons >= 2 {
		c2CB = func(*flat.Hit) {
			st.c2, st.c2Waits = s.F, true
			c.QueueTask(c2, s.F, 60)
		}
		s.OnReady(func() { // gcsim listens only after the burst has hit: behind everybody else
			s.OnEnemyHit(func(*flat.Hit) {
				if st.c2Waits {
					if st.c2 != 0 {
						c2(st.c2)
					}
					st.c2Waits = false
				}
			})
		})
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Supreme Instruction: Cyclonic Exterminator",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	strike := flat.Fn(func(int) { s.QueueAttack(&aiBurst, 0, 0, c2CB) })
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(strike, 0, hitmark)
		if asc >= 4 {
			c.AddStatus(a4On, 20*60, true)
		}
		if cons >= 2 {
			c.QueueTask(addShield, 0, 37)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.DeleteStatus(birgitta)
		c.QueueTask(summon, 0, hitmark)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: s.Key(a4Key + "-buff"), Dur: -1, Hitlag: true, Stat: attributes.EM, Extra: true, Fn: func() float64 {
					if s.Active() != x.Index && c != x || !c.StatusIsActive(a4On) {
						return 0
					}
					return c.NonExtraAtk() * 0.06
				}})
			}
		}
		base := func() float64 { return min(c.TotalAtk()/100.0*0.007, 0.14) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectLunarCharged {
				h.BaseDmgBonus += base()
			}
		})
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagReactionLunarCharge {
				h.BaseDmgBonus += base()
			}
		})
		if cons >= 1 {
			raise := func(ai *flat.Info) float64 {
				if !c.StatusIsActive(c1On) || ai.AttackTag != attacks.AttackTagReactionLunarCharge && ai.AttackTag != attacks.AttackTagDirectLunarCharged {
					return 0
				}
				return min(c.TotalAtk()/100*0.025, 0.50)
			}
			for _, x := range s.Chars {
				x.AddReactBonusMod(s.Key(c1Key+"-buff"), -1, false, raise)
			}
		}
		if cons >= 4 {
			s.OnReact(func(*flat.Hit) {
				if c.StatusIsActive(c4ICD) {
					return
				}
				c.AddEnergy(5)
				c.AddStatus(c4ICD, 4*60, true)
			}, flat.LunarCharged)
		}
		if cons >= 6 {
			aiC6 := lunar("A Dawning Morn for You (C6)", 1.35, combat.NewCircleHitOnTarget(s.Player(), nil, 3))
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagReactionLunarCharge || !c.StatusIsActive(c1On) || c.StatusIsActive(c6ICD) {
					return
				}
				c.AddStatus(c6ICD, 3.5*60, true)
				s.QueueAttack(aiC6, 10, 10)
			})
		}
	}
}
