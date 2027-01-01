package kaveh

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

func init() { flat.RegisterChar(keys.Kaveh, newFlat, "2dd69c95f056dbca") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = len(attackHitmarks)
	c.N0Xingqiu, c.N0Yelan = 25, 23
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ a4 int }{})
	var (
		q       = s.Key(burstKey)
		bonusK  = s.Key(burstDmgBonusKey)
		partICD = s.Key(particleICDKey)
		a1ICD   = s.Key(a1ICDKey)
		a4K     = s.Key(a4Key)
		a4ICD   = s.Key(a4ICDKey)
		c2K     = s.Key(c2Key)
		c6ICD   = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("kaveh %v with parameters", a)
		}
	}
	physical := func(t attacks.AttackTag) bool {
		return t == attacks.AttackTagNormal || t == attacks.AttackTagExtra || t == attacks.AttackTagPlunge
	}
	c.Infuse = func(ai *flat.Info) {
		if physical(ai.AttackTag) && c.StatusIsActive(q) {
			ai.Element = attributes.Dendro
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
	var normals [2][]flat.Info // the second while the burst lasts
	for i := range normals {
		for n := range attackHitmarks {
			normals[i] = append(normals[i], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				PoiseDMG:           attackPoiseDMG[n],
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: attackOffsets[n]}, attackHitboxes[i][n], attackFanAngles[n])),
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n, i := c.NormalCounter, 0
		if c.StatusIsActive(q) {
			i = 1
		}
		s.QueueAttack(&normals[i][n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// skill
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	rupture := flat.Fn(func(int) { s.RuptureCores(around) })
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Artistic Ingenuity",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         around,
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, false)
			s.QueueParticle(2, attributes.Dendro, c.ParticleDelay)
		}
	}
	heal := flat.StatMod{Key: s.Key("kaveh-c1"), Dur: 180, Hitlag: true, Stat: attributes.Heal, Val: 0.25}
	c1 := flat.Fn(func(int) { c.AddStatMod(heal) })
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, 0, skillHitmark, particle)
		s.After(rupture, 0, skillHitmark+3)
		if cons >= 1 {
			s.After(c1, 0, 33)
		}
		c.SetCDWithDelay(action.ActionSkill, 360, 33)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Painted Dome",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         around,
	}
	a4 := flat.StatMod{Key: a4K, Dur: burstDuration, Hitlag: true, Stat: attributes.EM, Fn: func() float64 { return float64(25 * st.a4) }}
	c2 := flat.StatMod{Key: c2K, Dur: burstDuration, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.15}
	bloom := func(v float64) func(*flat.Info) float64 {
		return func(ai *flat.Info) float64 {
			if ai.AttackTag == attacks.AttackTagBloom {
				return v
			}
			return 0
		}
	}
	bonus := bloom(burstDmgBonus[c.TalentBurst()])
	dome := flat.Fn(func(int) {
		s.RuptureCores(around)
		c.AddStatus(q, burstDuration, true)
		c.AddStatMod(a4)
		if cons >= 2 {
			c.AddStatMod(c2)
		}
		for _, x := range s.Chars {
			x.AddReactBonusMod(bonusK, burstDuration, true, bonus)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.a4 = 0
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, 1200)
		c.ConsumeEnergy(3)
		s.After(dome, 0, burstHitmark)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 4 {
			c.AddReactBonusMod(s.Key("kaveh-c4"), -1, false, bloom(0.6))
		}
		if cons >= 6 {
			const delay = 0.3 * 60
			aiC6 := flat.Info{
				ActorIndex:       c.Index,
				Abil:             "Pairidaeza's Dreams (C6)",
				AttackTag:        attacks.AttackTagNone,
				StrikeType:       attacks.StrikeTypeDefault,
				Element:          attributes.Dendro,
				Durability:       25,
				Mult:             0.618,
				HitlagFactor:     0.01,
				HitlagHaltFrames: 0.09 * 60,
				At:               s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4)),
			}
			ruptureC6 := flat.Fn(func(int) { s.RuptureCores(aiC6.At) })
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || !physical(h.AttackTag) || !c.StatusIsActive(q) || c.StatusIsActive(c6ICD) {
					return
				}
				c.AddStatus(c6ICD, 180, false)
				s.QueueAttack(&aiC6, 0, delay)
				c.QueueTask(ruptureC6, 0, delay)
			})
		}
		if asc >= 1 {
			s.OnPlayerHit(func() {
				if s.Active() != c.Index {
					return
				}
				switch s.HurtBy() {
				case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
				default:
					return
				}
				if c.StatusIsActive(a1ICD) {
					return
				}
				c.AddStatus(a1ICD, 30, true)
				s.Heal(c.Index, c.Index, 3.0*c.Stat(attributes.EM), c.Stat(attributes.Heal))
			})
		}
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if st.a4 >= 4 || h.ActorIndex != c.Index || !physical(h.AttackTag) || !c.StatusIsActive(q) || c.StatusIsActive(a4ICD) {
					return
				}
				c.AddStatus(a4ICD, 6, true)
				st.a4++
			})
		}
		s.OnSwap(func(int, int) {
			c.DeleteStatus(q)
			c.DeleteStatMod(a4K)
			c.DeleteStatMod(c2K)
			for _, x := range s.Chars {
				x.DeleteReactBonusMod(bonusK)
			}
		})
	}
}
