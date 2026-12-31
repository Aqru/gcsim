package qiqi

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

func init() { flat.RegisterChar(keys.Qiqi, newFlat, "c3a2a550c7b87b14") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	cons, asc := c.Cons, c.Base.Ascension
	rev := c.Switch("revelation")
	st := flat.Keep(s, &struct {
		used, c6 int
		snap     attributes.Stats // of the heals
		tick     attributes.Stats // of the damage ticks
	}{})
	var (
		talisman    = s.Key(talismanKey)
		talismanICD = s.EnemyTag(s.Key(talismanICDKey))
		herald      = s.Key(skillBuffKey)
		coordICD    = s.Key(skillICDKey)
		partICD     = s.Key(skillParticleICDKey)
		c1ICD       = s.Key(c1ICDKey)
		c6          = s.Key(c6Key)
		a4ICD       = s.Key(a4ICDKey)
		field       = s.PolestarField()
		swirl       = s.RadianceSwirl()
	)
	radiance := func() radianceState {
		if !rev {
			return radianceNone
		}
		if c.StatusIsActive(field) {
			return radianceStellarConduct
		}
		if c.StatusIsActive(swirl) {
			return radianceStellarSwirl
		}
		return radianceNone
	}
	healSnap := func(target int, per, plus []float64) {
		s.Heal(c.Index, target, plus[c.TalentSkill()]+st.snap.TotalATK()*per[c.TalentSkill()], st.snap[attributes.Heal])
	}
	onHit := func(*flat.Hit) {
		if c.StatusIsActive(herald) {
			healSnap(-1, skillHealOnHitPer, skillHealOnHitFlat)
		}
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
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			off := info.Point{Y: attackOffsets[n][i]}
			ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, attackHitboxes[n][0], attackFanAngles[n][i])
			if n == 1 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(ap),
			})
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0, onHit) })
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
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			Mult:       mult[c.TalentAttack()],
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: chargeOffsets[i]}, chargeRadius[i])),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i], onHit)
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if rev && !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 6*60, true)
			s.QueueParticle(2, attributes.Cryo, c.ParticleDelay)
		}
	}
	c1 := func(*flat.Hit) {
		if cons >= 1 && s.EnemyStatusIsActive(talisman) {
			c.AddEnergy(2)
		}
	}
	c1Glimmer := func(*flat.Hit) {
		if cons >= 1 && radiance() != radianceNone && !c.StatusIsActive(c1ICD) {
			c.AddStatus(c1ICD, 6*60, true)
			c.AddEnergy(6)
		}
	}
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Herald of Frost: Initial Damage",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagQiqiElementalArt,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Cryo,
		Durability:         25,
		Mult:               skillInitialDmg[c.TalentSkill()],
		HitlagFactor:       0.05,
		HitlagHaltFrames:   0.05 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	aiTick := aiSkill
	aiTick.Abil = "Herald of Frost: Skill Damage"
	aiTick.Mult = skillDmgCont[c.TalentSkill()]
	aiTick.IsDeployable = true
	aiCoord := aiTick
	aiCoord.Abil = "Herald of Frost: Coordinated Attack"
	aiCoord.Mult = skillCoord[c.TalentSkill()]
	aiCoord.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2))
	var healTick, dmgTick flat.Fn
	healTick = func(src int) {
		if !c.StatusIsActive(herald) || st.used > src {
			return
		}
		healSnap(s.Active(), skillHealContPer, skillHealContFlat)
		s.After(healTick, src, 4.5*60)
	}
	dmgTick = func(x int) {
		if !c.StatusIsActive(herald) || st.used > x>>1 {
			return
		}
		s.QueueAttackWithSnap(&aiTick, &st.tick, c.Base.Level, 0, particle, c1, c1Glimmer)
		next := 60
		if x&1 == 0 {
			next = 135
		}
		s.After(dmgTick, x^1, next)
	}
	cast := flat.Fn(func(src int) {
		var snap attributes.Stats
		ai := aiSkill
		c.Snapshot(&ai, &snap)
		s.Heal(c.Index, s.Active(), skillHealContFlat[c.TalentSkill()]+snap.TotalATK()*skillHealContPer[c.TalentSkill()], snap[attributes.Heal])
		st.snap = snap
		s.After(healTick, src, 4.5*60)
		c.Snapshot(&aiTick, &st.tick)
		s.After(dmgTick, src<<1, 57+7)
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 0)
	})
	setCD := flat.Fn(func(int) {
		c.SetCD(action.ActionSkill, 1800)
		if rev {
			c.ReduceCD(action.ActionSkill, 15*60)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		c.AddStatus(herald, 15*60+1, false)
		st.used = s.F
		s.After(cast, s.F, skillHitmark)
		c.QueueTask(setCD, 0, 3)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	area := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7))
	aiTalisman := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fortune-Preserving Talisman (Talisman application)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		At:         area,
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fortune-Preserving Talisman",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       burstDmg[c.TalentBurst()],
		At:         area,
	}
	aiStellar := aiBurst
	aiStellar.Abil += stellarConductText
	aiStellar.Mult = burstSSC[c.TalentBurst()]
	aiStellar.AttackTag = attacks.AttackTagDirectStellarConduct
	aiStellar.IgnoreDefPercent = 1
	aiStellar.Durability = 0
	aiStellar.ICDTag = attacks.ICDTagNone
	mark := func(*flat.Hit) { s.EnemyStatus(talisman, 15*60, true) }
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiTalisman, 40, 40, mark)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		if radiance() == radianceStellarConduct {
			s.QueueAttack(&aiStellar, burstHitmark, burstHitmark)
		}
		if rev && cons >= 6 {
			c.AddStatus(c6, 12*60, true)
			st.c6 = 4
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(8)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if !rev || s.Active() != h.ActorIndex {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagECDamage, attacks.AttackTagBurningDamage, attacks.AttackTagSwirlHydro:
				return
			}
			x := s.ActiveChar()
			if !c.StatusIsActive(herald) || x.StatusIsActive(coordICD) {
				return
			}
			x.AddStatus(coordICD, 2.2*60, true)
			s.QueueAttack(&aiCoord, 1, 1, particle, c1, c1Glimmer)
		})
		s.OnEnemyDamage(func(h *flat.Hit) {
			if !s.EnemyStatusIsActive(talisman) || int(*talismanICD) >= s.F {
				return
			}
			s.Heal(c.Index, h.ActorIndex, burstHealFlat[c.TalentBurst()]+c.TotalAtk()*burstHealPer[c.TalentBurst()], c.Stat(attributes.Heal))
			*talismanICD = int32(s.F + 60)
			if !rev || cons < 4 {
				return
			}
			who, low := c.Index, c.HPRatio()
			for i, x := range s.Chars {
				if x.HPRatio() < low {
					who, low = i, x.HPRatio()
				}
			}
			s.Heal(c.Index, who, 1.8*c.TotalAtk(), c.Stat(attributes.Heal))
		})
		for _, x := range s.Chars {
			if !rev {
				break
			}
			x.AddReactBonusMod(s.Key("qiqi-revelation-ssc"), -1, false, func(ai *flat.Info) float64 {
				switch ai.AttackTag {
				case attacks.AttackTagDirectStellarConduct, attacks.AttackTagSuperconductDamage:
					if c.StatusIsActive(herald) && radiance() == radianceStellarConduct {
						return 0.5
					}
				}
				return 0
			})
			x.AddReactBonusMod(s.Key("qiqi-revelation-ssw"), -1, false, func(ai *flat.Info) float64 {
				switch ai.AttackTag {
				case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl, attacks.AttackTagSwirlCryo:
					if c.StatusIsActive(herald) && radiance() == radianceStellarSwirl {
						return 0.5
					}
				}
				return 0
			})
		}
		if asc >= 1 {
			k := s.Key("qiqi-a1")
			bonus := func() float64 { return .2 }
			s.OnReact(func(h *flat.Hit) {
				if c.StatusIsActive(herald) && h.ActorIndex == s.Active() {
					s.ActiveChar().AddHealBonusMod(k, 8*60, true, bonus)
				}
			}, flat.AnyReaction...)
		}
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || c.StatusIsActive(a4ICD) {
					return
				}
				chance, cd := 0.5, 30*60
				if radiance() != radianceNone {
					chance, cd = 1.0, 15*60
				}
				if s.Rand.Float64() > chance {
					return
				}
				if s.EnemyStatusExpiry(talisman) < s.F+360 {
					s.EnemyStatus(talisman, 360, true)
					c.AddStatus(a4ICD, cd, true)
				}
			})
		}
		if cons >= 2 {
			c.AddAttackMod(s.Key(c2Key), -1, false, func(h *flat.Hit) {
				if (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) && s.AuraContains(attributes.Cryo, attributes.Frozen) {
					h.Stats[attributes.DmgP] += .15
				}
			})
			if !rev {
				return
			}
			c.AddStatMod(flat.StatMod{Key: s.Key(c2Key + "-radiance"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				if radiance() == radianceNone {
					return 0
				}
				return .5
			}})
		}
		if cons >= 6 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if st.c6 <= 0 || h.ActorIndex == c.Index || h.ActorIndex != s.Active() || !c.StatusIsActive(c6) {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl:
					st.c6--
					h.FlatDmg += 6 * c.TotalAtk()
				}
			})
		}
	}
}
