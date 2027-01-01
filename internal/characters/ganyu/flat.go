package ganyu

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

func init() { flat.RegisterChar(keys.Ganyu, newFlat, "847c47bdc3dfceda") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 2 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	st := flat.Keep(s, &struct {
		a1     int
		bursts int
		rain   [2]attributes.Stats // two bursts can overlap
		snap   attributes.Stats
	}{a1: -1})
	var (
		c1    = s.Key(c1Key)
		c4    = s.Key(c4Key)
		c6    = s.PublicStatus(c6Key)
		mark  = s.Key(burstMarkKey)
		rain  = s.PublicStatus("ganyuburst")
		field = s.Key("ganyu-field")
		c4Tag = s.EnemyTag(c4)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1 || v == attacks.AimParamLv2)):
			default:
				flat.Refuse("ganyu %v[%v=%v]", a, k, v)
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

	// aim
	aiFull := flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Cryo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     .12 * 60,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aiPhys, aiFlake := aiFull, aiFull
	aiPhys.Abil = "Aimed Shot"
	aiPhys.Element = attributes.Physical
	aiPhys.Mult = aim[c.TalentAttack()]
	aiFlake.Abil = "Frostflake Arrow"
	aiFlake.Mult = ffa[c.TalentAttack()]
	bloom := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	var onArrow, onBloom flat.CB
	if cons >= 1 {
		onBloom = func(*flat.Hit) { s.AddResistMod(c1, 360, attributes.Cryo, -0.15) }
		onArrow = func(h *flat.Hit) {
			onBloom(h)
			c.AddEnergy(2)
		}
	}
	flake := flat.Fn(func(x int) {
		ai := aiFlake
		ai.HitWeakPoint = x&1 != 0
		c.Snapshot(&ai, &st.snap)
		if asc >= 1 && s.F < st.a1 {
			st.snap[attributes.CR] += .20
		}
		s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, x>>1, onArrow)
		ai.Abil = "Frostflake Arrow Bloom"
		ai.Mult = ffb[c.TalentAttack()]
		ai.HitWeakPoint = false
		ai.At = bloom
		s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, x>>1+18, onBloom)
		st.a1 = s.F + 60*5
	})
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv2
		}
		weak := p["weakspot"] == 1
		m := aimedHitmarks[hold]
		if hold != attacks.AimParamLv2 {
			ai := aiPhys
			if hold == attacks.AimParamLv1 {
				ai = aiFull
			}
			ai.HitWeakPoint = weak
			s.QueueAttack(&ai, m, m+travelOf(p))
			return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
		}
		skip := 0
		if s.StatusDuration(c6) > 0 {
			s.StatusDelete(c6)
			skip = 83
		}
		x := travelOf(p) << 1
		if weak {
			x |= 1
		}
		s.After(flake, x, m-skip)
		a := flat.AbilAnim(aimedFrames[hold], m-skip, action.AimState)
		if skip != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return aimedFrames[hold][next] - skip }
			a.Length -= skip
		}
		return a
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Ice Lotus",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       lotus[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4)),
	}
	particle := func(*flat.Hit) { s.QueueParticle(2, attributes.Cryo, c.ParticleDelay) }
	c.Skill = func(flat.Params) flat.Anim {
		c.Snapshot(&aiSkill, &st.snap)
		s.QueueAttackWithSnap(&aiSkill, &st.snap, c.Base.Level, 13, particle)
		s.QueueAttackWithSnap(&aiSkill, &st.snap, c.Base.Level, 373, particle)
		if cons == 6 {
			s.StatusAdd(c6, 1800)
		}
		c.SetCDWithDelay(action.ActionSkill, 600, 10)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Celestial Shower",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       shower[c.TalentBurst()],
	}
	area := combat.NewCircleHitOnTarget(s.Player(), nil, 10)
	near := s.Ref.Combat.EnemiesWithinArea(area, nil) != nil
	inside := s.Ref.Combat.Player().IsWithinArea(area)
	onEnemy := s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2.5))
	drop := flat.Fn(func(x int) {
		ai := aiBurst
		if near && !s.EnemyStatusIsActive(mark) {
			s.Rand.Intn(1) // gcsim picks one of the enemies
			ai.At = onEnemy
			s.EnemyStatus(mark, 1.45*60, true)
		} else {
			ai.At = s.Pattern(combat.NewCircleHitOnTarget(info.CalcRandomPointFromCenter(area.Shape.Pos(), 0.5, 9.5, s.Rand), nil, 2.5))
		}
		s.QueueAttackWithSnap(&ai, &st.rain[x&1], c.Base.Level, 8)
		if asc >= 4 && inside {
			s.ActiveChar().AddStatMod(flat.StatMod{Key: field, Dur: 60, Hitlag: true, Stat: attributes.CryoP, Val: 0.2})
		}
		if cons >= 4 && near {
			s.EnemyStatus(c4, c4Dur, true)
			if x>>1%180 == 0 {
				*c4Tag = min(*c4Tag+1, 5)
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.bursts++
		n := st.bursts & 1
		c.Snapshot(&aiBurst, &st.rain[n])
		s.StatusAdd(rain, 15*60+burstStart)
		for i := 0; i < 15*60; i += 18 {
			s.After(drop, i<<1|n, i+burstStart)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(3)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons < 4 {
			return
		}
		for _, x := range s.Chars {
			x.AddAttackMod(c4, -1, false, func(h *flat.Hit) {
				if !s.EnemyStatusIsActive(c4) {
					*c4Tag = 0
					return
				}
				h.Stats[attributes.DmgP] += float64(*c4Tag) * 0.05
			})
		}
	}
}
