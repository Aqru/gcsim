package yanfei

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Yanfei, newFlat, "1b54aeb9f6e6cb73") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ seals int }{})
	var (
		seal    = s.Key(sealBuffKey)
		deal    = s.Key(burstBuffKey)
		partICD = s.Key(particleICDKey)
		a1      = s.Key("yanfei-a1")
	)
	most, cheaper := 3, 0.15
	if cons >= 1 {
		cheaper = 0.25
	}
	if cons >= 6 {
		most = 4
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && a == action.ActionAttack:
			default:
				flat.Refuse("yanfei %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	c.Fields = map[string]func() int{"seal-count": func() int { return st.seals }}
	c.Stam = func(a action.Action) float64 {
		if a != action.ActionCharge {
			return -1
		}
		if !c.StatusIsActive(seal) {
			st.seals = 0
		}
		return 50 * (1 - cheaper*float64(st.seals))
	}
	add := func(n int) {
		st.seals = min(st.seals+n, most)
		c.AddStatus(seal, 600, true)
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
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Pyro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.75)),
		}
	}
	onNormal := func(*flat.Hit) {
		if s.Active() == c.Index {
			add(1)
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travelOf(p), onNormal)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [5]flat.Info
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Charge Attack",
			AttackTag:  attacks.AttackTagExtra,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   80,
			Element:    attributes.Pyro,
			Durability: 25,
			Mult:       charge[i][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, chargeRadius[i])),
		}
	}
	aiA4 := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Blazing Eye (A4)",
		AttackTag:          attacks.AttackTagExtra,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               0.8,
		HitlagFactor:       0.05,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5)),
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(h *flat.Hit) {
			if s.Active() == c.Index && h.Crit {
				s.QueueAttack(&aiA4, 10, 10)
			}
		}
	}
	spend := flat.Fn(func(int) {
		st.seals = 0
		c.DeleteStatus(seal)
	})
	c.Charge = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(seal) {
			st.seals = 0
		}
		if asc >= 1 {
			c.AddStatMod(flat.StatMod{Key: a1, Dur: 360, Hitlag: true, Stat: attributes.PyroP, Val: float64(st.seals) * 0.05})
		}
		windup := 16
		if x := s.State(); x == action.Idle || x == action.SwapState {
			windup = 0
		}
		m := chargeHitmark - windup
		s.QueueAttack(&charges[st.seals], m, m, onA4)
		s.After(spend, 0, 1)
		a := flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump]-windup, action.ChargeAttackState)
		a.Frames, a.Fn = nil, func(next action.Action) int { return chargeFrames[next] - windup }
		a.Length -= windup
		return a
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.2*60, true)
		s.QueueParticle(3, attributes.Pyro, c.ParticleDelay)
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Signed Edict",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   120,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3.5)),
	}
	fill := func(*flat.Hit) { add(most) }
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, 0, skillHitmark, particle, fill)
		c.SetCDWithDelay(action.ActionSkill, 540, 28)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Done Deal",
		AttackTag:          attacks.AttackTagElementalBurst,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           200,
		Element:            attributes.Pyro,
		Durability:         50,
		Mult:               burst[c.TalentBurst()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5)),
	}
	onDeal := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += burstBonus[c.TalentBurst()]
		}
	}
	var every flat.Fn
	every = func(int) {
		if !c.AttackModIsActive(deal) {
			return
		}
		add(1)
		s.After(every, 0, 60)
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.AddAttackMod(deal, 15*60, true, onDeal)
		s.QueueAttack(&aiBurst, 0, burstHitmark, fill)
		s.After(every, 0, 60)
		if cons >= 4 {
			s.AddShield(flat.Shield{Type: shield.YanfeiC4, Owner: c.Index, Target: -1, Ele: attributes.Pyro, HP: c.MaxHP() * .45, Expires: s.F + 15*60})
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(5)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	return func() {
		if cons >= 2 {
			c.AddAttackMod(s.Key("yanfei-c2"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra && s.EnemyHPRatio() < .5 {
					h.Stats[attributes.CR] += 0.20
				}
			})
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				st.seals = 0
				c.DeleteStatus(seal)
				c.DeleteAttackMod(deal)
			}
		})
	}
}
