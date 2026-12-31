package venti

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Venti, newFlat, "f8a4205649a48cde") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		casts     int
		snaps     [2]attributes.Stats
		absorbed  attributes.Element
		absorb    flat.Info
		absorbing attributes.Stats
	}{})
	c2Anemo, c2Phys := s.Key("venti-c2-anemo"), s.Key("venti-c2-phys")
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionSkill && k == "hold":
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("venti %v[%v=%v]", a, k, v)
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
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for _, mult := range attack[n] {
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
	}
	c.Attack = func(p flat.Params) flat.Anim {
		travel := travelOf(p)
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m+travel)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// aim
	var aims, seconds [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		ICDTag:               attacks.ICDTagExtraAttack,
		ICDGroup:             attacks.ICDGroupVenti,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Anemo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     .12 * 60,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	for i := range aims {
		seconds[i] = aims[i]
		seconds[i].Abil += " (C1)"
		seconds[i].Mult /= 3.0
	}
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		m, travel := aimedHitmarks[hold], travelOf(p)
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, m, m+travel)
		if cons >= 1 {
			ai = seconds[hold]
			ai.HitWeakPoint = p["weakspot"] == 1
			s.QueueAttack(&ai, m, m+travel)
			s.QueueAttack(&ai, m, m+travel)
		}
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// skill
	var c2 flat.CB
	if cons >= 2 {
		c2 = func(*flat.Hit) {
			s.AddResistMod(c2Anemo, 600, attributes.Anemo, -0.12)
			s.AddResistMod(c2Phys, 600, attributes.Physical, -0.12)
		}
	}
	particle := func(n float64) flat.CB {
		return func(*flat.Hit) { s.QueueParticle(n, attributes.Anemo, c.ParticleDelay) }
	}
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skyward Sonnett (Press)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Anemo,
		Durability: 50,
		Mult:       skillPress[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)),
	}
	aiHold := aiPress
	aiHold.Abil, aiHold.Mult = "Skyward Sonnett (Hold)", skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6))
	three, four := particle(3), particle(4)
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] != 0 {
			s.QueueAttack(&aiHold, 0, 74, c2, four)
			c.SetCDWithDelay(action.ActionSkill, 900, 34)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionHighPlunge], action.SkillState)
		}
		s.QueueAttack(&aiPress, 0, 51, c2, three)
		c.SetCDWithDelay(action.ActionSkill, 360, 21)
		return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionDash], action.SkillState)
	}

	// plunge
	aiPlunge := flat.Info{
		ActorIndex:     c.Index,
		Abil:           "High Plunge",
		AttackTag:      attacks.AttackTagPlunge,
		StrikeType:     attacks.StrikeTypePierce,
		Element:        attributes.Physical,
		Durability:     25,
		Mult:           highPlunge[c.TalentAttack()],
		IgnoreInfusion: true,
		At:             s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3.5)),
	}
	errPlunge := errors.New("high_plunge should be preceded by hold skill")
	c.Flies = true
	c.HighPlunge = func(flat.Params) flat.Anim {
		if char, last := s.LastAction(); char != c.Index || last != action.ActionSkill || s.LastParams()["hold"] == 0 {
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		s.QueueAttack(&aiPlunge, highPlungeHitmark, highPlungeHitmark)
		return flat.AbilAnim(highPlungeFrames, highPlungeHitmark, action.PlungeAttackState)
	}

	// burst
	kinds := [...]attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
	var absorbTag [attributes.Physical + 1]attacks.ICDTag
	absorbTag[attributes.Pyro] = attacks.ICDTagElementalBurstPyro
	absorbTag[attributes.Hydro] = attacks.ICDTagElementalBurstHydro
	absorbTag[attributes.Electro] = attacks.ICDTagElementalBurstElectro
	absorbTag[attributes.Cryo] = attacks.ICDTagElementalBurstCryo
	var onC6 [attributes.Physical + 1]flat.CB
	if cons >= 6 {
		for _, e := range append(kinds[:], attributes.Anemo) {
			k := s.Key("venti-c6-" + e.String())
			onC6[e] = func(*flat.Hit) { s.AddResistMod(k, 600, e, -0.20) }
		}
	}
	eye := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 5}, s.Player().Direction())
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Wind's Grand Ode",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurstAnemo,
		ICDGroup:   attacks.ICDGroupVenti,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstDot[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(eye, nil, 4)),
	}
	aiAbsorb := aiBurst
	aiAbsorb.Abil, aiAbsorb.Mult = "Wind's Grand Ode (Absorbed)", burstAbsorbDot[c.TalentBurst()]
	aiAbsorb.Element = attributes.NoElement
	aiAbsorb.At = s.Pattern(combat.NewCircleHitOnTarget(eye, nil, 6))
	mouth := s.Pattern(combat.NewBoxHitOnTarget(eye, info.Point{Y: -1}, 2.5, 2.5))
	snap := flat.Fn(func(i int) {
		c.Snapshot(&aiBurst, &st.snaps[i])
		c.Snapshot(&st.absorb, &st.absorbing)
	})
	tick := flat.Fn(func(i int) { s.QueueAttackWithSnap(&aiBurst, &st.snaps[i], c.Base.Level, 0, onC6[attributes.Anemo]) })
	var check flat.Fn
	check = func(n int) {
		if n == (480-24*4)/18 {
			return
		}
		st.absorbed = s.Absorb(mouth, kinds[:]...)
		if st.absorbed == attributes.NoElement {
			s.After(check, n+1, 18)
			return
		}
		st.absorb.Element, st.absorb.ICDTag = st.absorbed, absorbTag[st.absorbed]
		for i := range 15 {
			s.QueueAttackWithSnap(&st.absorb, &st.absorbing, c.Base.Level, i*24, onC6[st.absorbed])
		}
	}
	a4 := flat.Fn(func(int) {
		c.AddEnergy(15)
		if st.absorbed == attributes.NoElement {
			return
		}
		for _, x := range s.Chars {
			if x.Base.Element == st.absorbed {
				x.AddEnergy(15)
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.absorbed, st.absorb = attributes.NoElement, aiAbsorb
		st.casts++
		cast := st.casts % len(st.snaps)
		s.After(snap, cast, 104)
		for i := range 20 {
			s.After(tick, cast, 106+24*i)
		}
		s.After(check, 0, 106+24*3)
		if asc >= 4 {
			s.After(a4, 0, 480+burstStart)
		}
		c.SetCDWithDelay(action.ActionBurst, 15*60, 81)
		c.ConsumeEnergy(84)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 4 {
			k := s.Key("venti-c4")
			s.OnParticle(func() {
				if s.Active() == c.Index {
					c.AddStatMod(flat.StatMod{Key: k, Dur: 600, Hitlag: true, Stat: attributes.AnemoP, Val: 0.25})
				}
			})
		}
	}
}
