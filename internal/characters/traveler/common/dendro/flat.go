package dendro

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is the dendro Traveler on the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	for _, x := range s.Chars {
		if x.Base.Element == attributes.Cryo {
			flat.Refuse("the lamp of the dendro traveler beside cryo") // the only element that stays on it
		}
	}
	c.EnergyMax = 80
	c.Flies = true // gcsim has no plunge of theirs
	common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		c1       bool // the skill has its energy to give
		lamp     int  // how many there were
		light    int  // stacks of a1
		transfig attributes.Element
		snaps    [4]attributes.Stats // of the last lamps
	}{})
	var (
		inBurst = s.PublicStatus(burstKey)
		partICD = s.Key(particleICDKey)
		a1K     = s.Key(a1Key)
		c6K     = s.Key("dmc-c6")
		c6Other = s.Key("dmc-c6 second element")
	)

	common.FlatTraveler(s, c, gender, common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	})

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Razorgrass Blade",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: -0.3}, 6.5, 130)),
	}
	var onC1 flat.CB
	if cons >= 1 {
		onC1 = func(*flat.Hit) {
			if st.c1 {
				c.AddEnergy(3.5)
				st.c1 = false
			}
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		n := 2.0
		if s.Rand.Float64() < 0.5 {
			n = 3
		}
		s.QueueParticle(n, attributes.Dendro, c.ParticleDelay)
	}
	c.Skill = func(flat.Params) flat.Anim {
		st.c1 = true
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, onC1, particle)
		c.SetCDWithDelay(action.ActionSkill, 8*60, cdStart)
		return flat.AbilAnim(skillFrames[gender], skillFrames[gender][action.ActionDash], action.SkillState)
	}

	// the lamp
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1}, s.Player().Direction())
	aiLamp := flat.Info{
		ActorIndex: c.Index,
		Abil:       burstAbil,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burstTick[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
	}
	aiWide := aiLamp // after a bloom
	aiWide.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4))
	aiExplosion := aiLamp
	aiExplosion.Abil, aiExplosion.ICDTag, aiExplosion.Durability = burstExplosionAbil, attacks.ICDTagNone, 50
	aiExplosion.Mult = burstExplode[c.TalentBurst()]
	aiExplosion.At = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 6.5))
	sees := func(r float64) bool {
		return s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(pos, nil, r), nil) != nil
	}
	near, nearWide := sees(8), sees(12)
	if !sees(13.5) {
		flat.Refuse("the lamp of the dendro traveler so far from the enemy") // a hyperbloom of its cores looks 15 m around
	}
	shoot := func(ai *flat.Info, sees bool, delay int) {
		if sees {
			s.Rand.Intn(1) // which enemy
			s.QueueAttackWithSnap(ai, &st.snaps[st.lamp%len(st.snaps)], c.Base.Level, delay)
		}
	}
	life := 12 * 60
	if cons >= 2 {
		life += 3 * 60
	}
	var lamp *flat.Decoy
	explode := flat.Fn(func(n int) {
		s.QueueAttackWithSnap(&aiExplosion, &st.snaps[n%len(st.snaps)], c.Base.Level, 0)
		s.StatusDelete(inBurst)
	})
	lamp = s.AddDecoy(flat.Decoy{
		Body: info.NewCircle(pos, 1, info.DefaultDirection(), 360),
		Hit: func(h *flat.Hit, ele attributes.Element) {
			left := life - lamp.Ticks()
			switch ele {
			case attributes.Electro:
				lamp.Quicken(h)
				for t := 15; t <= left; t += 54 {
					shoot(&aiLamp, near, t)
				}
			case attributes.Hydro:
				lamp.Bloom(h)
				for t := 15; t <= left; t += 90 {
					shoot(&aiWide, nearWide, t)
				}
			case attributes.Pyro:
				lamp.Burn(h)
				s.After(explode, st.lamp, 60)
			default:
				return
			}
			st.transfig = ele
			if cons >= 4 {
				st.light = min(st.light+5, 10)
			}
			lamp.Remove()
		},
	})
	alive := func(n int) bool { return n == st.lamp && lamp.Alive() }
	var tick flat.Fn
	tick = func(n int) {
		if alive(n) {
			shoot(&aiLamp, near, 0)
			lamp.OnTick(tick, n, 90)
		}
	}
	end := flat.Fn(func(n int) {
		if alive(n) {
			lamp.Remove()
		}
	})
	stack := flat.Fn(func(int) {
		if s.StatusDuration(inBurst) > 0 && st.light < 10 {
			st.light++
		}
	})
	bloomy := flat.Fn(func(int) {
		if s.StatusDuration(inBurst) > 0 {
			s.ActiveChar().AddStatMod(flat.StatMod{Key: a1K, Dur: 60, Hitlag: true, Stat: attributes.EM, Val: float64(6 * st.light)})
		}
	})
	dmg := flat.Fn(func(int) {
		if s.StatusDuration(inBurst) <= 0 {
			return
		}
		second := flat.StatMod{Key: c6Other, Dur: 60, Hitlag: true, Stat: attributes.HydroP, Val: 0.12}
		switch st.transfig {
		case attributes.Electro:
			second.Stat = attributes.ElectroP
		case attributes.Pyro:
			second.Stat = attributes.PyroP
		case attributes.NoElement:
			second.Val = 0
		}
		x := s.ActiveChar()
		x.AddStatMod(flat.StatMod{Key: c6K, Dur: 60, Hitlag: true, Stat: attributes.DendroP, Val: 0.12})
		x.AddStatMod(second)
	})
	light := flat.Fn(func(int) {
		s.StatusAdd(inBurst, life)
		st.lamp++
		s.After(tick, st.lamp, burstHitmark-leaLotusAppear)
		st.transfig = attributes.NoElement
		st.light = 0
		c.Snapshot(&aiLamp, &st.snaps[st.lamp%len(st.snaps)])
		if asc >= 1 {
			for t := 0; t <= life; t += 60 {
				s.After(stack, 0, t)
			}
			for t := 0; t <= life; t += 0.3 * 60 {
				s.After(bloomy, 0, t)
			}
		}
		if cons >= 6 {
			for t := 0; t <= life; t += 0.3 * 60 {
				s.After(dmg, 0, t)
			}
		}
		lamp.Put()
		lamp.OnTick(end, st.lamp, life)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.SetCD(action.ActionBurst, 1200)
		c.ConsumeEnergy(2)
		s.After(light, 0, leaLotusAppear)
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.OnSwap(func(prev, _ int) { s.Chars[prev].DeleteStatMod(a1K) })
		}
		if asc >= 4 {
			c.AddAttackMod(s.Key("dmc-a4"), -1, false, func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagElementalArt:
					h.Stats[attributes.DmgP] += c.Stat(attributes.EM) * 0.0015
				case attacks.AttackTagElementalBurst:
					h.Stats[attributes.DmgP] += c.Stat(attributes.EM) * 0.001
				}
			})
		}
		if cons >= 6 {
			s.OnSwap(func(prev, _ int) {
				s.Chars[prev].DeleteStatMod(c6K)
				s.Chars[prev].DeleteStatMod(c6Other)
			})
		}
	}
}
