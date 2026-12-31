package vodyanitsa

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Vodyanitsa, newFlat, "b09b15fb7a005873") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 5, 5
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		skillSrc            int
		wandering           bool // what the vortex on the field is
		recent              int  // until when one that has exploded counts
		lead, chorus        int
		byActive, byOffside bool
		c4                  int
	}{})
	var (
		skillK  = s.Key(skillKey)
		partICD = s.Key(particleICDKey)
		hydroK  = s.Key(skillKey + "-hydro")
		cryoK   = s.Key(skillKey + "-cryo")
		a1K     = s.Key(a1Key)
		a4K     = s.Key(a4Key)
		c2K     = s.Key(c2Key)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if k != "travel" || a != action.ActionAttack && a != action.ActionCharge {
				flat.Refuse("vodyanitsa %v[%v]", a, k)
			}
		}
	}
	stacks := func(p *int) func() int {
		return func() int {
			if !c.StatusIsActive(a4K) {
				return 0
			}
			return *p
		}
	}
	c.Fields = map[string]func() int{"lead-vocal": stacks(&st.lead), "chorus": stacks(&st.chorus)}
	travelOf := func(p flat.Params) int {
		if x, ok := p["travel"]; ok {
			return x
		}
		return 10
	}
	recentWandering := func() bool { return s.F < st.recent || st.wandering }
	hit := func(name string, tag attacks.AttackTag, mult float64) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       name,
			AttackTag:  tag,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       mult,
		}
	}

	// attack
	var normals [normalHitNum]flat.Info
	afterNormal := map[int]func(action.Action) int{}
	speed := flat.Keep(s, new(float64))
	for n := range normals {
		normals[n] = hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attack[n][c.TalentAttack()])
		normals[n].ICDTag = attacks.ICDTagNormalAttack
		if n == 3 {
			normals[n].At = s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, attackSize[n][0], attackSize[n][1]))
		} else {
			normals[n].At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackSize[n][0]))
		}
	}
	for _, w := range []int{2, 9} {
		afterNormal[w] = func(next action.Action) int {
			return frames.AtkSpdAdjust(attackFrames[0][next], *speed) + w
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n, windup := c.NormalCounter, 0
		if n == 0 {
			switch s.State() {
			case action.ChargeAttackState, action.NormalAttackState, action.SkillState:
				windup = 9
			case action.BurstState:
				windup = 2
			}
		}
		at := attackHitmarks[n] + windup
		s.QueueAttack(&normals[n], at, at+travelOf(p))
		a := c.NormalAnim(attackFrames, at)
		if windup != 0 {
			*speed = a.AtkSpd
			a.Frames, a.Fn = nil, afterNormal[windup]
			a.Length += windup
		}
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := hit("Charge Attack", attacks.AttackTagExtra, charge[c.TalentAttack()])
	aiCharge.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2))
	afterCharge := map[int]func(action.Action) int{}
	for _, w := range []int{0, idleWindup, burstWindup + 2, 32} {
		afterCharge[w] = func(next action.Action) int { return chargeFrames[next] + w }
	}
	c.Charge = func(p flat.Params) flat.Anim {
		windup := 0
		switch s.State() {
		case action.Idle:
			windup = idleWindup
		case action.BurstState:
			windup = burstWindup
		case action.SkillState:
			windup = 17
		case action.ChargeAttackState:
			windup = 32
		}
		at := chargeHitmark + windup
		s.QueueAttack(&aiCharge, at, at+travelOf(p))
		return flat.Anim{Fn: afterCharge[windup], Length: chargeFrames[action.InvalidAction] + windup, CanQueue: at, State: action.ChargeAttackState}
	}

	// a1
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	a1Shred := func() {
		if near {
			s.AddResistMod(a1K, 6*60, attributes.Anemo, -0.35)
		}
	}
	dur := skillDur
	if cons >= 2 {
		dur += 9 * 60
	}
	usualRadiance := flat.Fn(func(src int) {
		if st.skillSrc == src {
			s.LongerRadiance(0)
		}
	})

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, true)
			s.QueueParticle(1, attributes.Hydro, c.ParticleDelay)
		}
	}
	shred := func(*flat.Hit) {
		s.AddResistMod(hydroK, 6*60, attributes.Hydro, -skillShred[c.TalentSkill()])
		s.AddResistMod(cryoK, 6*60, attributes.Cryo, -skillShred[c.TalentSkill()])
	}
	aiSkill := hit("Rechitativ: Sonorous Dawn", attacks.AttackTagElementalArt, skill[c.TalentSkill()])
	aiSkill.ICDTag = attacks.ICDTagElementalArt
	aiSkill.UseHP = true
	aiSkill.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5.5))
	aiHorn := aiSkill
	aiHorn.Abil = "Horn of Spring's Call"
	aiHorn.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3))
	c2 := func(h *flat.Hit) {
		if cons < 6 && h.ActorIndex != s.Active() {
			return
		}
		if recentWandering() {
			if h.AttackTag == attacks.AttackTagDirectStellarSwirl {
				h.Stats[attributes.CD] += 0.6
			}
		} else if h.Element == attributes.Cryo || h.Element == attributes.Hydro {
			h.Stats[attributes.CD] += 0.5
		}
	}
	on := func(src int) bool { return c.StatusIsActive(skillK) && st.skillSrc == src }
	var horn, heal flat.Fn
	horn = func(src int) {
		if !on(src) {
			return
		}
		s.QueueAttack(&aiHorn, 0, 0, particle, shred)
		if cons >= 2 {
			for _, x := range s.Chars {
				x.AddAttackMod(c2K, 5*60, false, c2)
			}
		}
		s.After(horn, src, 176)
	}
	c1 := flat.StatMod{Key: s.Key(c1Key), Dur: 5 * 60, Hitlag: true, Stat: attributes.ATK, Fn: func() float64 { return c.MaxHP() * 0.008 }}
	c4 := flat.StatMod{Key: s.Key(c4Key), Dur: c4Dur, Hitlag: true, Stat: attributes.HPP, Fn: func() float64 { return min(float64(st.c4), 3) * 0.2 }}
	c4Over := flat.Fn(func(int) { st.c4-- })
	heal = func(src int) {
		if !on(src) {
			return
		}
		hp, bonus := c.MaxHP(), 0.0
		if cons >= 4 {
			if s.ActiveChar().HPRatio() < 0.4 {
				bonus = 0.5
			} else {
				st.c4++
				c.QueueTask(c4Over, 0, 6*60)
				c.AddStatMod(c4)
			}
		}
		s.Heal(c.Index, s.Active(), skillHealRatio[c.TalentSkill()]*hp+skillHealFlat[c.TalentSkill()], c.Stat(attributes.Heal)+bonus)
		if cons >= 1 {
			for _, x := range s.Chars {
				x.AddStatMod(c1)
			}
		}
		s.After(heal, src, 88)
	}
	c6 := s.StatMods(c6Key, dur, false, []attributes.Stat{attributes.CryoP, attributes.HydroP}, func(int) float64 { return 0.6 })
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle, shred)
		st.skillSrc = s.F
		s.After(heal, s.F, skillFirstHeal)
		s.After(horn, s.F, skillHitmark+skillFirstTick)
		c.AddStatus(skillK, dur, false)
		c.SetCD(action.ActionSkill, 16*60)
		if asc >= 1 {
			if s.HasVortex() && !st.wandering {
				st.wandering = true
				a1Shred()
			}
			s.LongerRadiance(4 * 60)
			s.After(usualRadiance, s.F, dur)
		}
		if asc >= 4 {
			st.lead, st.chorus = 25, 10
			c.AddStatus(a4K, 30*60, true)
		}
		if cons >= 6 {
			for _, x := range s.Chars {
				c6(x)
			}
		}
		return flat.AbilAnim(skillFrames, skillHitmark, action.SkillState)
	}

	// burst
	aiBurst := hit("Sink With Thee", attacks.AttackTagElementalBurst, burst[c.TalentBurst()])
	aiBurst.Durability = 50
	aiBurst.UseHP = true
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		if c.StatusIsActive(skillK) {
			ai.Mult += burstBonus[c.TalentBurst()]
		}
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		c.ConsumeEnergy(8)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	stackOf := func(actor int) *int {
		if actor == s.Active() {
			return &st.lead
		}
		return &st.chorus
	}
	a4Amt := func(per, most float64) float64 { return max(min((c.MaxHP()-40000)*per/1000, most), 0) }
	return func() {
		if asc >= 1 {
			s.OnVortex(func() {
				st.wandering = c.StatusIsActive(skillK)
				if st.wandering {
					a1Shred()
				}
			})
			s.OnDetonate(func() {
				if st.wandering {
					st.wandering = false
					st.recent = s.F + 5*60
					a1Shred()
				}
			})
		}
		if asc >= 4 {
			s.OnStellarContribution(func(h *flat.Hit) {
				if !c.StatusIsActive(a4K) || *stackOf(h.ActorIndex) <= 0 || !recentWandering() {
					return
				}
				h.FlatDmg += a4Amt(260, 6500)
				if h.ActorIndex == s.Active() {
					st.byActive = true
				} else {
					st.byOffside = true
				}
			})
			s.OnEnemyHit(func(h *flat.Hit) {
				if !c.StatusIsActive(a4K) {
					return
				}
				var amt float64
				n := stackOf(h.ActorIndex)
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt,
					attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
					if h.Element != attributes.Cryo && h.Element != attributes.Hydro || recentWandering() || *n <= 0 {
						return
					}
					amt = a4Amt(140, 3500)
				case attacks.AttackTagDirectStellarSwirl:
					if !recentWandering() || *n <= 0 {
						return
					}
					amt = a4Amt(260, 6500)
				case attacks.AttackTagReactionStellarSwirl:
					if !recentWandering() {
						return
					}
					if st.byActive {
						st.lead = max(st.lead-1, 0)
					}
					if st.byOffside {
						st.chorus = max(st.chorus-1, 0)
					}
					st.byActive, st.byOffside = false, false
					return
				default:
					return
				}
				*n = max(*n-1, 0)
				h.FlatDmg += amt
			})
		}
		if cons >= 2 {
			s.OnStellarContribution(func(h *flat.Hit) {
				if cons < 6 && h.ActorIndex != s.Active() {
					return
				}
				if s.Chars[h.ActorIndex].AttackModIsActive(c2K) && recentWandering() {
					h.Stats[attributes.CD] += 0.6
				}
			})
		}
		if cons >= 6 {
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarSwirl && c.StatusIsActive(skillK) {
					h.Elevation += 0.25
				}
			})
			s.OnStellarContribution(func(h *flat.Hit) {
				if c.StatusIsActive(skillK) {
					h.Elevation += 0.25
				}
			})
		}
	}
}
