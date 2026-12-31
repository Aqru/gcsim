package yoimiya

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

func init() { flat.RegisterChar(keys.Yoimiya, newFlat, "2052f026a4e563bf") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 17
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a1    int
		blaze bool
	}{})
	var (
		skillK  = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
		a1K     = s.Key(a1Key)
		a4K     = s.Key("yoimiya-a4")
		c1K     = s.Key("yoimiya-c1")
		c2K     = s.Key("yoimiya-c2")
		ab      = s.Key(abDebuff)
		abICD   = s.Key(abIcdKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "kindling_travel" && v >= 0 || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv4):
			default:
				flat.Refuse("yoimiya %v[%v=%v]", a, k, v)
			}
		}
	}
	paramOr := func(p flat.Params, name string, usual int) int {
		if v, ok := p[name]; ok {
			return v
		}
		return usual
	}
	// normal attacks only
	c.Infuse = func(ai *flat.Info) {
		if ai.AttackTag == attacks.AttackTagNormal && c.StatusIsActive(skillK) {
			ai.Element = attributes.Pyro
			ai.Mult = skill[c.TalentSkill()] * ai.Mult
		}
	}

	// callbacks
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 2*60, true)
			s.QueueParticle(1, attributes.Pyro, c.ParticleDelay)
		}
	}
	forget := func() {
		if !c.StatModIsActive(a1K) {
			st.a1 = 0
		}
	}
	var onA1, onC2 flat.CB
	if asc >= 1 {
		m := flat.StatMod{Key: a1K, Dur: 3 * 60, Stat: attributes.PyroP, Fn: func() float64 { return float64(st.a1) * 0.02 }}
		onA1 = func(*flat.Hit) {
			if s.Active() != c.Index || !c.StatusIsActive(skillK) {
				return
			}
			forget()
			st.a1 = min(st.a1+1, 10)
			c.AddStatMod(m)
		}
	}
	if cons >= 2 {
		onC2 = func(h *flat.Hit) {
			if h.Crit && h.Element == attributes.Pyro {
				c.AddStatMod(flat.StatMod{Key: c2K, Dur: 360, Stat: attributes.PyroP, Val: 0.25})
			}
		}
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum][]flat.Info
	var kindling [normalHitNum]flat.Info
	for n := range attack {
		total := 0.0
		for _, mult := range attack[n] {
			total += mult[c.TalentAttack()]
			normals[n] = append(normals[n], flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         box,
			})
		}
		kindling[n] = normals[n][0]
		kindling[n].Abil = fmt.Sprintf("Kindling (C6) - N%v", n)
		kindling[n].ICDTag = attacks.ICDTagNormalAttack
		kindling[n].Element = attributes.Pyro
		kindling[n].Mult = total * 0.6
	}
	extra := flat.Fn(func(x int) {
		if c.StatusIsActive(skillK) {
			s.QueueAttack(&kindling[x&7], 0, x>>3+5, onA1, onC2)
		}
	})
	c.Attack = func(p flat.Params) flat.Anim {
		travel := paramOr(p, "travel", 10)
		n := c.NormalCounter
		marks := attackHitmarks[n]
		on := c.StatusIsActive(skillK)
		tag := attacks.ICDTagNone
		var onHit flat.CB
		if on {
			tag, onHit = attacks.ICDTagNormalAttack, particle
		}
		for i, m := range marks {
			ai := &normals[n][i]
			ai.ICDTag = tag // the hit takes a copy
			s.QueueAttack(ai, m, m+travel, onHit, onA1, onC2)
		}
		if cons >= 6 && on && s.Rand.Float64() < 0.5 {
			s.After(extra, travel<<3|n, marks[0])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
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
		Element:              attributes.Pyro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	var arrows [3]flat.Info
	for i := range arrows {
		arrows[i] = flat.Info{
			ActorIndex:   c.Index,
			Abil:         fmt.Sprintf("Kindling Arrow %v", i+1),
			AttackTag:    attacks.AttackTagExtra,
			ICDTag:       attacks.ICDTagExtraAttack,
			StrikeType:   attacks.StrikeTypePierce,
			Element:      attributes.Pyro,
			Durability:   25,
			Mult:         aimExtra[c.TalentAttack()],
			HitlagFactor: 0.01,
			At:           s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.6)),
		}
	}
	c.Aim = func(p flat.Params) flat.Anim {
		hold := paramOr(p, "hold", attacks.AimParamLv1)
		m := aimedHitmarks[hold]
		ai, cb := &aims[min(hold, 1)], onC2
		if hold < attacks.AimParamLv1 {
			cb = nil
		}
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(ai, m, m+paramOr(p, "travel", 10), cb)
		for i := range hold - 1 {
			s.QueueAttack(&arrows[i], m, m+paramOr(p, "kindling_travel", 30), cb)
		}
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// skill
	c.Skill = func(flat.Params) flat.Anim {
		c.AddStatus(skillK, 600+skillStart, true)
		forget()
		c.SetCDWithDelay(action.ActionSkill, 1080, 11)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Aurous Blaze (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   220,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	aiExplode := aiBurst
	aiExplode.Abil = "Aurous Blaze (Explode)"
	aiExplode.PoiseDMG = 60
	aiExplode.Durability = 25
	aiExplode.Mult = burstExplode[c.TalentBurst()]
	aiExplode.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3))
	a4 := flat.Fn(func(int) {
		m := flat.StatMod{Key: a4K, Dur: 900, Hitlag: true, Stat: attributes.ATKP, Val: 0.1 + float64(st.a1)*0.01}
		for _, x := range s.Chars {
			if x != c {
				x.AddStatMod(m)
			}
		}
	})
	dur := 600
	if cons >= 1 {
		dur = 840
	}
	apply := func(*flat.Hit) {
		if !st.blaze {
			st.blaze = true
			s.EnemyStatus(ab, dur, true)
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		forget()
		if asc >= 4 {
			s.After(a4, 0, burstHitmark)
		}
		s.QueueAttack(&aiBurst, 0, burstHitmark, apply, onC2)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(5)
		st.blaze = false
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, next int) {
			if prev == c.Index && next != c.Index {
				c.DeleteStatus(skillK)
			}
		})
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.ActorIndex == c.Index || !s.EnemyStatusIsActive(ab) || s.EnemyStatusIsActive(abICD) {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
				attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			default:
				return
			}
			s.QueueAttack(&aiExplode, 0, 1, onC2)
			s.EnemyStatus(abICD, 120, true)
			if cons >= 4 {
				c.ReduceCD(action.ActionSkill, 72)
			}
		})
		if s.ToDeath() {
			s.OnHPDrain(func(flat.Drained) {
				if c.HPRatio() <= 0 {
					s.EnemyDeleteStatus(ab)
				}
			})
		}
		if cons >= 1 {
			s.OnKill(func(*flat.Hit) {
				if s.EnemyStatusIsActive(ab) {
					c.AddStatMod(flat.StatMod{Key: c1K, Dur: 1200, Stat: attributes.ATKP, Val: 0.2})
				}
			})
		}
	}
}
