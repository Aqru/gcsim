package kuki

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

func init() { flat.RegisterChar(keys.KukiShinobu, newFlat, "c5a679b8fb76e48e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 15
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src  int
		snap attributes.Stats
	}{})
	var (
		partICD = s.Key(particleICDKey)
		ring    = s.PublicStatus(ringKey)
		c4ICD   = s.Key("kuki-c4-icd")
		c6ICD   = s.Key("kuki-c6-icd")
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("kukishinobu %v with parameters", a)
		}
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               auto[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [2]flat.Info
	for i := range charges {
		ai := normals[0]
		ai.Abil = fmt.Sprintf("Charge %v", i)
		ai.AttackTag = attacks.AttackTagExtra
		ai.Mult = charge[i][c.TalentAttack()]
		ai.HitlagHaltFrames = chargeHitlagHaltFrame[i] * 60
		ai.CanBeDefenseHalted = chargeDefHalt[i]
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.8))
		charges[i] = ai
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i, m := range chargeHitmarks {
			s.QueueAttack(&charges[i], m, m)
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, false)
		if s.Rand.Float64() < .45 {
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Sanctifying Ring",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   30,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4)),
	}
	aiBell := aiSkill
	aiBell.Abil = "Grass Ring of Sanctification"
	aiBell.StrikeType = attacks.StrikeTypeDefault
	aiBell.PoiseDMG = 0
	aiBell.Mult = skilldot[c.TalentSkill()]
	var bell flat.Fn
	bell = func(src int) {
		if src != st.src {
			return
		}
		ai, more := aiBell, 0.0
		if asc >= 4 {
			ai.FlatDmg = c.Stat(attributes.EM) * 0.25
			more = c.Stat(attributes.EM) * 0.75
		}
		s.QueueAttack(&ai, 2, 2, particle)
		s.Heal(c.Index, s.Active(), skillhealpp[c.TalentSkill()]*c.MaxHP()+skillhealflat[c.TalentSkill()]+more, c.Stat(attributes.Heal))
		if s.StatusDuration(ring) == 0 {
			return
		}
		s.After(bell, src, 90)
	}
	dur := 720
	if cons >= 2 {
		dur = 900
	}
	start := flat.Fn(func(int) {
		s.StatusAdd(ring, dur)
		st.src = s.F
		s.After(bell, s.F, 90)
	})
	c.Skill = func(flat.Params) flat.Anim {
		if c.HPRatio() > hpDrainThreshold {
			hp, most := c.HP(), c.MaxHP()
			drain := 0.3 * hp
			if (hp-drain)/most <= hpDrainThreshold {
				drain = hp - hpDrainThreshold*most
			}
			s.Drain(c.Index, drain)
		}
		ai := aiSkill
		ai.FlatDmg = c.Stat(attributes.EM) * 0.25
		s.QueueAttack(&ai, skillHitmark, skillHitmark)
		s.After(start, 0, 23)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 7)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	r := 4.0
	if cons >= 1 {
		r = 6
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Gyoei Narukami Kariyama Rite",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, r)),
	}
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.FlatDmg = c.MaxHP() * burst[c.TalentBurst()]
		c.Snapshot(&ai, &st.snap)
		count, interval := 7, 2*60/7
		if c.HPRatio() <= 0.5 {
			count = 12
		}
		for i := burstStart; i < count*interval+burstStart; i += interval {
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, i)
		}
		c.ConsumeEnergy(4)
		c.SetCD(action.ActionBurst, 900)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key("kuki-a1"), Dur: -1, Stat: attributes.Heal, Fn: func() float64 {
				if c.HPRatio() <= 0.5 {
					return .15
				}
				return 0
			}})
		}
		if cons >= 4 {
			aiMark := flat.Info{
				ActorIndex: c.Index,
				Abil:       "Thundergrass Mark (C4)",
				AttackTag:  attacks.AttackTagElementalArt,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Electro,
				Durability: 25,
				At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
			}
			s.OnEnemyDamage(func(h *flat.Hit) {
				if c.StatusIsActive(c4ICD) {
					return
				}
				if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra && h.AttackTag != attacks.AttackTagPlunge {
					return
				}
				if h.ActorIndex != s.Active() || s.StatusDuration(ring) == 0 {
					return
				}
				c.AddStatus(c4ICD, 300, true)
				ai := aiMark
				ai.FlatDmg = c.MaxHP() * 0.097
				s.QueueAttack(&ai, 5, 5, particle)
			})
		}
		if cons >= 6 {
			em := flat.StatMod{Key: s.Key("kuki-c6"), Dur: 900, Hitlag: true, Stat: attributes.EM, Val: 150}
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount <= 0 || c.StatusIsActive(c6ICD) || c.HPRatio() > 0.25 {
					return
				}
				if c.HPRatio() <= 0 {
					c.SetHP(1)
				}
				c.AddStatus(c6ICD, 3600, false)
				c.AddStatMod(em)
			})
		}
	}
}
