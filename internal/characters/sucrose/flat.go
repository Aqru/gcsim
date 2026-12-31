package sucrose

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

func init() { flat.RegisterChar(keys.Sucrose, newFlat, "c947904a010f4e15") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	st := flat.Keep(s, &struct {
		a1     [5]int
		a4     float64
		c4     int
		absorb attributes.Element
		snap   attributes.Stats
	}{a1: [5]int{-1, -1, -1, -1, -1}})
	var (
		hex      = c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2
		partICD  = s.Key(particleICDKey)
		a1       = s.Key("sucrose-a1")
		a4       = s.Key("sucrose-a4")
		c6       = s.Key("sucrose-c6")
		hexSkill = s.Key("sucrose-hexerei-skill")
		hexBurst = s.Key("sucrose-hexerei-burst")
		tornado  = s.PublicStatus("sucroseburst")
	)
	a4EM := func() float64 { return st.a4 }
	var onA4, onC4 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			st.a4 = c.NonExtraStat(attributes.EM) * .20
			for _, x := range s.Chars {
				if x != c {
					x.AddStatMod(flat.StatMod{Key: a4, Dur: 480, Hitlag: true, Stat: attributes.EM, Extra: true, Fn: a4EM})
				}
			}
		}
	}
	if cons >= 4 {
		onC4 = func(*flat.Hit) {
			if st.c4++; st.c4 < 7 {
				return
			}
			st.c4 = 0
			c.ReduceCD(action.ActionSkill, 60*int(s.Rand.Float64()*6+1))
		}
	}
	hexBuff := func(v float64) func(*flat.Hit) {
		return func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge, attacks.AttackTagElementalArt,
				attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
				h.Stats[attributes.DmgP] += v
			}
		}
	}
	onHexSkill, onHexBurst := hexBuff(0.0571428), hexBuff(0.0714285)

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
			Element:    attributes.Anemo,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m, onC4)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := normals[0]
	aiCharge.Abil = "Charge Attack"
	aiCharge.AttackTag = attacks.AttackTagExtra
	aiCharge.ICDTag = attacks.ICDTagNone
	aiCharge.Mult = charge[c.TalentAttack()]
	aiCharge.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.2}, 3.2, 7.5))
	c.Charge = func(flat.Params) flat.Anim {
		windup := 0
		if x := s.State(); x == action.NormalAttackState || x == action.ChargeAttackState {
			windup = 15
		}
		s.QueueAttack(&aiCharge, chargeHitmark-windup, chargeHitmark-windup, onC4)
		a := flat.AbilAnim(chargeFrames, chargeHitmark-windup, action.ChargeAttackState)
		if windup != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return chargeFrames[next] - windup }
			a.Length -= windup
		}
		return a
	}

	// dash
	usual := c.Dash
	c.Dash = func(p flat.Params) flat.Anim {
		usual(p)
		return flat.AbilAnim(dashFrames, dashFrames[action.ActionSkill], action.DashState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:  c.Index,
		Abil:        "Astable Anemohypostasis Creation-6308",
		AttackTag:   attacks.AttackTagElementalArt,
		StrikeType:  attacks.StrikeTypeDefault,
		Element:     attributes.Anemo,
		Durability:  25,
		Mult:        skill[c.TalentSkill()],
		SwirlsLures: true,
		At:          s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 5}, 6)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.4*60, false)
		s.QueueParticle(4, attributes.Anemo, c.ParticleDelay)
	}
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, 0, 42, onA4, particle)
		c.SetCDWithDelay(action.ActionSkill, 900, 9)
		if hex {
			for _, x := range s.Chars {
				x.AddAttackMod(hexSkill, 15*60, true, onHexSkill)
			}
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Forbidden Creation-Isomer 75/Type II",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstDot[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 5}, 8)),
	}
	aiAbsorb := aiBurst
	aiAbsorb.Abil = "Forbidden Creation-Isomer 75/Type II (Absorb)"
	aiAbsorb.Element = attributes.NoElement
	aiAbsorb.Mult = burstAbsorb[c.TalentBurst()]
	area := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: 4}, 2.5, 2.5))
	lvl := c.Base.Level
	absorbed := flat.Fn(func(int) {
		if st.absorb == attributes.NoElement {
			return
		}
		ai := aiAbsorb
		ai.Element = st.absorb
		s.QueueAttackWithSnap(&ai, &st.snap, lvl, 0)
	})
	dur := 360
	if cons >= 2 {
		dur = 480
	}
	var look flat.Fn
	look = func(n int) {
		if n == dur/18 {
			return
		}
		st.absorb = s.Absorb(area, attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo)
		if st.absorb == attributes.NoElement {
			s.After(look, n+1, 18)
			return
		}
		if cons < 6 {
			return
		}
		for _, x := range s.Chars {
			v := .20
			if x.Ref.IsHexerei {
				v += 0.085714
			}
			x.AddStatMod(flat.StatMod{Key: c6, Dur: 60 * 10, Hitlag: true, Stat: attributes.EleToDmgP(st.absorb), Val: v})
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		st.absorb = attributes.NoElement
		s.StatusAdd(tornado, dur)
		c.Snapshot(&aiBurst, &st.snap)
		for i := 137; i <= dur+5; i += 113 {
			s.QueueAttackWithSnap(&aiBurst, &st.snap, lvl, i, onA4)
			s.After(absorbed, 0, i)
		}
		s.After(look, 0, 136)
		c.SetCDWithDelay(action.ActionBurst, 1200, 18)
		c.ConsumeEnergy(21)
		if hex {
			for _, x := range s.Chars {
				if x.Ref.IsHexerei {
					x.AddAttackMod(hexBurst, 20*60, true, onHexBurst)
				}
			}
		}
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc < 1 {
			return
		}
		for i, r := range []struct {
			on  flat.React
			ele attributes.Element
		}{
			{flat.SwirlCryo, attributes.Cryo},
			{flat.StellarSwirl, attributes.Cryo},
			{flat.SwirlElectro, attributes.Electro},
			{flat.SwirlHydro, attributes.Hydro},
			{flat.SwirlPyro, attributes.Pyro},
		} {
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || s.F < st.a1[i] {
					return
				}
				st.a1[i] = s.F + 1
				for _, x := range s.Chars {
					if x.Base.Element == r.ele {
						x.AddStatMod(flat.StatMod{Key: a1, Dur: 480, Hitlag: true, Stat: attributes.EM, Val: 50})
					}
				}
			}, r.on)
		}
	}
}
