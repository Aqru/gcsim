package amber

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

func init() { flat.RegisterChar(keys.Amber, newFlat, "02703d437ac7f7b2") }

const flatArrows = 5 + 3 + 10 // of one Fiery Rain

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 8
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 4 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	st := flat.Keep(s, &struct {
		made    int
		bunnies [4]struct { // the last ones
			id   int // 0 for one that has exploded
			snap attributes.Stats
		}
		rain attributes.Stats
	}{})
	a4K, c6K := s.Key("amber-a4"), s.Key("amber-c6")
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionSkill && k == "hold" && v >= 0:
			case a == action.ActionAim && (k == "weakspot" || k == "bunny" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("amber %v[%v=%v]", a, k, v)
			}
		}
		if a == action.ActionSkill {
			// the bunny can carry cryo and nothing else, and then it reacts; without cryo no hit does anything to it
			for _, x := range s.Ref.Player.Chars() {
				if x.Base.Element == attributes.Cryo {
					flat.Refuse("amber's bunny beside cryo")
				}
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
			ICDGroup:   attacks.ICDGroupAmber,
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

	// skill
	aiBunny := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Baron Bunny",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   260,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       bunnyExplode[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiManual := aiBunny
	aiManual.Abil = manualExplosionAbil
	particle := func(*flat.Hit) { s.QueueParticle(4, attributes.Pyro, c.ParticleDelay) }
	explode := func(id int, ai *flat.Info) {
		b := &st.bunnies[id%len(st.bunnies)]
		if b.id == id && id != 0 {
			b.id = 0
			s.QueueAttackWithSnap(ai, &b.snap, c.Base.Level, 1, particle)
		}
	}
	expire := flat.Fn(func(id int) { explode(id, &aiBunny) })
	put := flat.Fn(func(int) {
		st.made++
		b := &st.bunnies[st.made%len(st.bunnies)]
		b.id = st.made
		ai := aiBunny
		c.Snapshot(&ai, &b.snap)
		s.QueueGadgetTask(expire, st.made, 484)
	})
	c.Skill = func(p flat.Params) flat.Anim {
		hold := p["hold"]
		s.After(put, 0, bunnyLand+hold)
		cd := 900
		if cons >= 4 {
			cd = 720
		}
		c.SetCDWithDelay(action.ActionSkill, cd, skillStart+hold)
		return flat.Anim{
			Fn:     func(next action.Action) int { return skillFrames[next] + hold },
			Length: skillFrames[action.InvalidAction] + hold, CanQueue: skillStart + hold, State: action.SkillState,
		}
	}

	// aim
	var aims, seconds [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fully-Charged Aimed Shot",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupAmber,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Pyro,
		Durability: 50,
		Mult:       fullaim[c.TalentAttack()],
		At:         box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	for i := range aims {
		seconds[i] = aims[i]
		seconds[i].Abil, seconds[i].Mult = "Aimed Shot (C1)", .2*aims[i].Mult
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(h *flat.Hit) {
			if h.HitWeakPoint {
				c.AddStatMod(flat.StatMod{Key: a4K, Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.15})
			}
		}
	}
	manual := flat.Fn(func(int) { // the oldest one
		for id := max(st.made-len(st.bunnies)+1, 1); id <= st.made; id++ {
			if st.bunnies[id%len(st.bunnies)].id == id {
				explode(id, &aiManual)
				return
			}
		}
	})
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		m, travel := aimedHitmarks[hold], travelOf(p)
		if cons >= 2 && p["bunny"] != 0 && hold == attacks.AimParamLv1 {
			s.After(manual, 0, m+travel) // it hits the bunny only
		} else {
			ai := aims[hold]
			ai.HitWeakPoint = p["weakspot"] == 1
			s.QueueAttack(&ai, m, m+travel, onA4)
			if cons >= 1 {
				ai = seconds[hold]
				ai.HitWeakPoint = p["weakspot"] == 1
				s.QueueAttack(&ai, m+c1Delay, m+c1Delay+travel)
			}
		}
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// burst
	radius := 2.0
	if asc >= 1 {
		radius *= 1.3
	}
	center := s.Target().Pos()
	var rain [flatArrows]flat.Info
	for i := range rain {
		rain[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       "Fiery Rain",
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			ICDGroup:   attacks.ICDGroupAmber,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Pyro,
			Durability: 25,
			Mult:       burstTick[c.TalentBurst()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(center, nil, radius)),
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.Snapshot(&rain[0], &st.rain)
		n := 0
		drops := func(every int, least float64) {
			for i := every; i <= 120; i += every {
				ai := &rain[n]
				n++
				s.MovePattern(ai.At, info.CalcRandomPointFromCenter(center, least, radius, s.Rand))
				s.QueueAttackWithSnap(ai, &st.rain, c.Base.Level, burstStart+i)
			}
		}
		drops(24, radius)
		drops(36, radius)
		drops(12, 0.1)
		if cons >= 6 {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c6K, Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.15})
			}
		}
		c.SetCDWithDelay(action.ActionBurst, 720, 56)
		c.ConsumeEnergy(59)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			c.AddAttackMod(s.Key("amber-a1"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.CR] += .1
				}
			})
		}
		if cons < 2 {
			return
		}
		c.AddAttackMod(s.Key("amber-c2"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalArt && h.Abil == manualExplosionAbil {
				h.Stats[attributes.DmgP] += 2
			}
		})
		// an overload of her aimed shot sets off the bunnies near the enemy
		pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1.4}, s.Player().Direction())
		near := info.NewCircle(center, 3, info.DefaultDirection(), 360).PointInShape(pos)
		s.OnReact(func(h *flat.Hit) {
			if !near || h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagExtra {
				return
			}
			for id := max(st.made-len(st.bunnies)+1, 1); id <= st.made; id++ {
				explode(id, &aiManual)
			}
		}, flat.Overload)
	}
}
