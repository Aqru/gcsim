package barbara

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Barbara, newFlat, "7c63335f461f34de") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src, extended, a1Until, c6ICD int
		heal, bonus                   float64
		snap                          attributes.Stats
	}{})
	show, c2 := s.PublicStatus(barbSkillKey), s.Key("barbara-c2")
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("barbara %v with parameters", a)
		}
	}
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && c.NormalCounter == 0 {
			if _, last := s.LastAction(); last == action.ActionAttack {
				return player.ErrInvalidChargeAction
			}
		}
		return nil
	}
	// what Stats of gcsim gives, which also forgets the buffs that are over
	healBonus := func() float64 {
		c.Snapshot(&flat.Info{ActorIndex: c.Index}, &st.snap)
		return st.snap[attributes.Heal]
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	melody := func(times float64) flat.CB {
		return func(*flat.Hit) {
			if s.StatusDuration(show) > 0 {
				s.Heal(c.Index, -1, times*(prochpp[c.TalentSkill()]*c.MaxHP()+prochp[c.TalentSkill()]), c.Stat(attributes.Heal))
			}
		}
	}
	onNormal, onCharge := melody(1), melody(4)
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n], onNormal)
		a := c.NormalAnim(attackFrames, attackFrames[n][action.ActionDash])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := normals[0]
	aiCharge.Abil = "Charge Attack"
	aiCharge.AttackTag = attacks.AttackTagExtra
	aiCharge.ICDTag = attacks.ICDTagNone
	aiCharge.Mult = charge[c.TalentAttack()]
	aiCharge.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 5}, 3))
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if s.StatusDuration(show) > 0 {
				c.AddEnergy(1)
			}
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		windup := 0
		if s.State() == action.NormalAttackState {
			windup = 14
		}
		m := chargeHitmark - windup
		s.QueueAttack(&aiCharge, m, m, onCharge, onC4)
		a := flat.AbilAnim(chargeFrames, m, action.ChargeAttackState)
		a.Frames, a.Fn = nil, func(next action.Action) int { return chargeFrames[next] - windup }
		a.Length -= windup
		return a
	}
	usual := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		usual(p)
		return flat.AbilAnim(dashFrames, dashFrames[action.ActionBurst], action.DashState)
	}

	// skill
	aiDrop := normals[0]
	aiDrop.Abil = "Let the Show Begin♪ (Droplet)"
	aiDrop.AttackTag = attacks.AttackTagElementalArt
	aiDrop.ICDTag = attacks.ICDTagElementalArt
	aiDrop.Mult = skill[c.TalentSkill()]
	aiDrop.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3))
	aiLoop := aiDrop
	aiLoop.Abil = "Let the Show Begin♪ (Melody Loop)"
	aiLoop.AttackTag = attacks.AttackTagNone
	aiLoop.Mult = 0
	aiLoop.HitlagFactor = 0.05
	aiLoop.HitlagHaltFrames = 0.05 * 60
	aiLoop.CanBeDefenseHalted = true
	aiLoop.IsDeployable = true
	aiLoop.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1))
	var selfTick, loopTick flat.Fn
	selfTick = func(src int) {
		if st.src != src || s.StatusDuration(show) == 0 {
			return
		}
		s.Heal(c.Index, s.Active(), st.heal, st.bonus)
		s.ApplySelfInfusion(attributes.Hydro, 25, 0.3*60)
		s.After(selfTick, src, 5*60)
	}
	loopTick = func(src int) {
		if st.src != src || s.StatusDuration(show) == 0 {
			return
		}
		s.QueueAttack(&aiLoop, -1, 0)
		s.After(loopTick, src, 1.5*60)
	}
	start := flat.Fn(func(src int) {
		s.StatusAdd(show, skillDuration)
		st.a1Until = s.F + skillDuration
		selfTick(src)
		loopTick(src)
	})
	cd := 32 * 60
	if cons >= 2 {
		cd = 32 * 60 * 0.85
	}
	c.Skill = func(flat.Params) flat.Anim {
		st.extended = 0
		for _, m := range skillHitmarks {
			s.QueueAttack(&aiDrop, 5, m)
		}
		st.src = s.F
		st.bonus = healBonus()
		st.heal = skillhp[c.TalentSkill()] + skillhpp[c.TalentSkill()]*c.MaxHP()
		s.After(start, s.F, skillCDStart)
		c.SetCDWithDelay(action.ActionSkill, cd, skillCDStart)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	bonuses := flat.Keep(s, &flat.Slots{})
	miracle := flat.Fn(func(i int) {
		s.Heal(c.Index, -1, bursthp[c.TalentBurst()]+bursthpp[c.TalentBurst()]*c.MaxHP(), bonuses.Get(i))
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.After(miracle, bonuses.Put(healBonus()), 77)
		c.ConsumeEnergy(6)
		c.SetCDWithDelay(action.ActionBurst, 20*60, 1)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionCharge], action.BurstState)
	}

	var c1 flat.Fn
	c1 = func(int) {
		c.AddEnergy(1)
		s.After(c1, 0, 10*60)
	}
	return func() {
		if asc >= 1 {
			s.AddStamPercentMod(func(action.Action) float64 {
				if st.a1Until > s.F {
					return -0.12
				}
				return 0
			})
		}
		if asc >= 4 {
			s.OnParticle(func() {
				if s.StatusDuration(show) == 0 || st.extended == 5 {
					return
				}
				st.extended++
				s.StatusExtend(show, 60)
			})
		}
		if cons >= 6 {
			s.OnHPDrain(func(d flat.Drained) { // whoever has fallen stands up again
				if a := s.ActiveChar(); d.Amount > 0 && a != c && s.F >= st.c6ICD && a.HPRatio() <= 0 {
					a.SetHP(a.MaxHP())
					st.c6ICD = s.F + 60*60*15
				}
			})
		}
		if cons >= 1 {
			s.After(c1, 0, 1+10*60)
		}
		if cons >= 2 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c2, Dur: -1, Stat: attributes.HydroP, Fn: func() float64 {
					if s.StatusDuration(show) == 0 || s.Active() != x.Index {
						return 0
					}
					return 0.15
				}})
			}
		}
	}
}
