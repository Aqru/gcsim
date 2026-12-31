package ororon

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

func init() { flat.RegisterChar(keys.Ororon, newFlat, "4b2ae7d0e8c7352c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 14
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		particles  bool
		burstSrc   int
		a1, a4, c2 int
		c6         [3]struct{ id, at int }
		c6ID       int
	}{})
	var (
		ns     = c.NewNightsoul()
		a1     = s.Key(a1OnSkillKey)
		a1Gain = s.Key(a1GainIcdKey)
		a1ICD  = s.Key(a1DamageIcdKey)
		a4     = s.Key(a4Key)
		a4ICD  = s.Key(a4IcdKey)
		oculus = s.Key(burstStatus)
		c1     = s.Key(c1Key)
		c2     = s.Key(c2Key)
		c6     = s.Key(c6Key)
	)
	ns.Max = 80
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionSkill):
			case a == action.ActionAim && (k == "travel" || k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("ororon %v[%v]", a, k)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         box,
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travelOf(p))
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Electro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travelOf(p))
		return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
	}

	// hypersense
	aiSense := flat.Info{
		ActorIndex:         c.Index,
		Abil:               a1Abil,
		AttackTag:          attacks.AttackTagNone,
		ExtraTag:           attacks.AttackTagNightsoul,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Electro,
		Durability:         25,
		Mult:               1.6,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Target().Pos(), nil, 0.2, 0.2)),
	}
	aiSense6 := aiSense
	aiSense6.Abil = "Hypersense (C6)"
	aiSense6.Mult = 3.2
	c6Over := flat.Fn(func(x int) {
		if y := &st.c6[x&3]; y.id == x>>2 {
			y.id = 0
		}
	})
	c6Atk := make([]func() float64, len(s.Ref.Player.Chars()))
	for i := range c6Atk {
		c6Atk[i] = func() float64 {
			if s.Active() != i {
				return 0
			}
			n := 0
			for _, y := range st.c6 {
				if y.id != 0 {
					n++
				}
			}
			return float64(n) * 0.1
		}
	}
	sense := func(ai *flat.Info) {
		s.QueueAttack(ai, 12, 12)
		if cons < 6 || asc < 1 {
			return
		}
		i := 0
		for j := range st.c6 {
			if st.c6[j].id == 0 {
				i = j
				break
			}
			if st.c6[j].at < st.c6[i].at {
				i = j
			}
		}
		st.c6ID++
		st.c6[i].id, st.c6[i].at = st.c6ID, s.F
		c.QueueTask(c6Over, st.c6ID<<2|i, 9*60)
		for _, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: c6, Dur: 9 * 60, Hitlag: true, Stat: attributes.ATKP, Fn: c6Atk[x.Index]})
		}
	}
	exit := flat.Fn(func(int) { ns.ExitBlessing() })
	soulAttack := func(*flat.Hit) {
		if ns.Points() < 10 || c.StatusIsActive(a1ICD) {
			return
		}
		c.AddStatus(a1ICD, 1.8*60, true)
		if !ns.HasBlessing() {
			ns.Enter(ns.Points(), -1)
			c.QueueTask(exit, 0, 6*60)
		}
		ns.Consume(10)
		sense(&aiSense)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Spirit Orb DMG",
		AttackTag:    attacks.AttackTagElementalArt,
		ExtraTag:     attacks.AttackTagNightsoul,
		ICDTag:       attacks.ICDTagElementalArt,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Electro,
		Durability:   25,
		Mult:         spiritOrb[c.TalentSkill()],
		HitlagFactor: 0.05,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.6)),
	}
	particle := func(*flat.Hit) {
		if !st.particles {
			st.particles = true
			s.QueueParticle(3, attributes.Electro, c.ParticleDelay)
		}
	}
	var onA4, onC1, onC2 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			c.AddStatus(a4, 15*60, true)
			st.a4 = 0
		}
	}
	if cons >= 1 && asc >= 1 {
		onC1 = func(*flat.Hit) { s.EnemyStatus(c1, 12*60, true) }
	}
	if cons >= 2 {
		onC2 = func(*flat.Hit) { st.c2++ }
	}
	c.Skill = func(p flat.Params) flat.Anim {
		st.particles = false
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark+travelOf(p), particle, onA4, onC1)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 14)
		if asc >= 1 {
			c.AddStatus(a1, 15*60, true)
			st.a1 = 0
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := aiSkill
	aiBurst.Abil = "Ritual DMG"
	aiBurst.AttackTag = attacks.AttackTagElementalBurst
	aiBurst.ICDTag = attacks.ICDTagNone
	aiBurst.Mult = burst[c.TalentBurst()]
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2.3}, 6.5))
	aiWave := aiBurst
	aiWave.Abil = "Soundwave Collision DMG"
	aiWave.ICDTag = attacks.ICDTagOroronElmentalBurst
	aiWave.ICDGroup = attacks.ICDGroupOroronElementalBurst
	aiWave.Mult = soundwave[c.TalentBurst()]
	aiWave.HitlagFactor = 0.02
	tick := burstTickHitmark
	if cons >= 4 {
		tick = int(float64(burstTickHitmark) * 0.75)
	}
	var wave flat.Fn
	wave = func(src int) {
		if st.burstSrc != src || !c.StatusIsActive(oculus) {
			return
		}
		s.QueueAttack(&aiWave, 0, 0, onC2)
		s.After(wave, src, tick)
	}
	c4Energy := flat.Fn(func(int) {
		if cons >= 4 {
			c.AddEnergy(8)
		}
	})
	c2Bonus := func() float64 { return min(0.08*float64(st.c2), 0.32) }
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark, onC2)
		c.QueueTask(c4Energy, 0, burstHitmark)
		st.burstSrc = s.F
		c.AddStatus(oculus, 9*60, false)
		s.After(wave, s.F, tick)
		if cons >= 2 {
			st.c2 = 1
			c.AddStatMod(flat.StatMod{Key: c2, Dur: 9 * 60, Hitlag: true, Stat: attributes.ElectroP, Fn: c2Bonus})
		}
		if cons >= 6 && asc >= 1 {
			sense(&aiSense6)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(22)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.OnNightsoulBurst(func(*flat.Hit) { ns.Generate(40) })
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index || h.Element != attributes.Hydro && h.Element != attributes.Electro {
					return
				}
				if !c.StatusIsActive(a1) || c.StatusIsActive(a1Gain) {
					return
				}
				c.AddStatus(a1Gain, 0.3*60, true)
				ns.Generate(5)
				if st.a1++; st.a1 >= 10 {
					c.DeleteStatus(a1)
				}
			})
			s.OnReact(soulAttack, flat.ElectroCharged, flat.LunarCharged)
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.ActorIndex != c.Index && h.ExtraTag == attacks.AttackTagNightsoul {
					soulAttack(h)
				}
			})
		}
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != s.Active() {
					return
				}
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				default:
					return
				}
				if !c.StatusIsActive(a4) || c.StatusIsActive(a4ICD) {
					return
				}
				c.AddStatus(a4ICD, 60, true)
				x := s.ActiveChar()
				x.AddEnergy(3)
				if x != c {
					c.AddEnergy(3)
				}
				if st.a4++; st.a4 >= 3 {
					c.DeleteStatus(a4)
				}
			})
		}
		if cons >= 1 {
			c.AddAttackMod(c1, -1, false, func(h *flat.Hit) {
				if h.Abil == a1Abil && s.EnemyStatusIsActive(c1) {
					h.Stats[attributes.DmgP] += 0.5
				}
			})
		}
	}
}
