package gaming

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

func init() { flat.RegisterChar(keys.Gaming, newFlat, "c256c48c5152bf7a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 18, 18
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ walk int }{})
	var (
		q       = s.Key(burstKey)
		chai    = s.Key(manChaiKey)
		partICD = s.Key(particleICDKey)
		a1      = s.Key(a1Key)
		c4      = s.Key(c4Key)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == manChaiParam && (a == action.ActionBurst || a == action.ActionLowPlunge || a == action.ActionHighPlunge):
			case k == "collision" && (a == action.ActionLowPlunge || a == action.ActionHighPlunge):
			default:
				flat.Refuse("gaming %v[%v=%v]", a, k, v)
			}
		}
	}
	heal := func(part float64) { s.Heal(c.Index, c.Index, c.MaxHP()*part, c.Stat(attributes.Heal)) }

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	usualLow, usualHigh := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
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

	// skill
	c.Skill = func(flat.Params) flat.Anim {
		c.SetCDWithDelay(action.ActionSkill, skillCD, skillCDStart)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionLowPlunge], action.SkillState)
	}
	back := flat.Fn(func(int) {
		if s.Active() != c.Index {
			return
		}
		c.ResetCD(action.ActionSkill)
		c.DeleteStatus(chai)
		if cons >= 1 {
			heal(0.15)
		}
	})
	manChai := flat.Fn(func(int) {
		if !c.StatusIsActive(chai) {
			c.AddStatus(chai, st.walk, false)
			s.After(back, 0, st.walk)
		}
	})
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, particleICD, true)
		s.QueueParticle(2, attributes.Pyro, c.ParticleDelay)
	}
	var onA1, onC4 flat.CB
	if asc >= 1 {
		var dance flat.Fn
		dance = func(int) {
			if c.StatusIsActive(a1) {
				heal(0.015)
				c.QueueTask(dance, 0, 12)
			}
		}
		onA1 = func(*flat.Hit) {
			if !c.StatusIsActive(a1) {
				c.AddStatus(a1, 48, true)
				c.QueueTask(dance, 0, 12)
			}
		}
	}
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if !c.StatusIsActive(c4) {
				c.AddStatus(c4, 12, true)
				c.AddEnergy(2)
			}
		}
	}
	r := 4.0
	if cons >= 6 {
		r = 6
	}
	aiPlunge := flat.Info{
		ActorIndex:     c.Index,
		Abil:           specialPlungeKey,
		AttackTag:      attacks.AttackTagPlunge,
		StrikeType:     attacks.StrikeTypeBlunt,
		PoiseDMG:       lowPlungePoiseDMG,
		Element:        attributes.Pyro,
		Durability:     25,
		Mult:           skill[c.TalentSkill()],
		IgnoreInfusion: true,
		At:             s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, r)),
	}
	after := flat.Fn(func(int) {
		if c.StatusIsActive(q) && c.HPRatio() > 0.5 {
			manChai(0)
		}
		if c.HPRatio() > hpDrainThreshold {
			hp, most := c.HP(), c.MaxHP()
			drain := 0.15 * most
			if (hp-drain)/most <= hpDrainThreshold {
				drain = hp - hpDrainThreshold*most
			}
			s.Drain(c.Index, drain)
		}
	})
	walk := func(p flat.Params, usual int) {
		st.walk = usual
		if v := p[manChaiParam]; v > 0 {
			st.walk = v
		}
	}
	plunge := func(usual func(flat.Params) flat.Anim) func(flat.Params) flat.Anim {
		return func(p flat.Params) flat.Anim {
			if _, last := s.LastAction(); last != action.ActionSkill {
				return usual(p)
			}
			walk(p, 92)
			s.QueueAttack(&aiPlunge, specialPlungeHitmark, specialPlungeHitmark, particle, onA1, onC4)
			s.After(after, 0, specialPlungeHitmark+1)
			return flat.AbilAnim(specialPlungeFrames, specialPlungeFrames[action.ActionDash], action.PlungeAttackState)
		}
	}
	c.LowPlunge, c.HighPlunge = plunge(usualLow), plunge(usualHigh)

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Suanni's Gilded Dance",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	start := flat.Fn(func(int) {
		c.AddStatus(q, burstDuration, true)
		heal(0.3)
	})
	c.Burst = func(p flat.Params) flat.Anim {
		walk(p, 100)
		s.After(start, 0, burstStart)
		s.After(manChai, 0, burstHitmark+1)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(burstEnergyFrame)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("gaming-a4-heal-bonus"), Dur: -1, Stat: attributes.Heal, Fn: func() float64 {
				if c.HPRatio() >= 0.5 {
					return 0
				}
				return 0.2
			}})
			c.AddAttackMod(s.Key("gaming-a4-dmg-bonus"), -1, false, func(h *flat.Hit) {
				if c.HPRatio() >= 0.5 && h.Abil == specialPlungeKey {
					h.Stats[attributes.DmgP] += 0.2
				}
			})
		}
		if cons >= 2 {
			atk := flat.StatMod{Key: s.Key(c2Key), Dur: 300, Hitlag: true, Stat: attributes.ATKP, Val: 0.2}
			s.OnHeal(func(h flat.Healed) {
				if h.Over > 0 && h.To == c.Index {
					c.AddStatMod(atk)
				}
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key(c6Key), -1, false, func(h *flat.Hit) {
				if h.Abil == specialPlungeKey {
					h.Stats[attributes.CR] += 0.2
					h.Stats[attributes.CD] += 0.4
				}
			})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				c.DeleteStatus(q)
			}
		})
	}
}
