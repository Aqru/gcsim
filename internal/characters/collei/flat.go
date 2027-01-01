package collei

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

func init() { flat.RegisterChar(keys.Collei, newFlat, "4047aee7a7998187") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		casts   int
		hit     [4]bool // whether the last skills have hit
		bursts  int
		snaps   [2]attributes.Stats // of the last bursts
		extends int
		extend  bool // the sprout is to be longer
		proc    bool // there will be one
		src     int
		sprout  attributes.Stats
	}{})
	var (
		skillK  = s.Key(skillKey)
		sproutK = s.Key(sproutKey)
		burstK  = s.Key(burstKey)
		a4K     = s.Key(a4Key)
		c4K     = s.Key("collei-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("collei %v[%v=%v]", a, k, v)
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
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Dendro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		m := aimedHitmarks[hold]
		s.QueueAttack(&ai, m, m+travelOf(p))
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// sprout
	aiSprout := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Floral Sidewinder (A1)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagColleiSprout,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       0.4,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2)),
	}
	var tick flat.Fn
	tick = func(src int) {
		if src == st.src && c.StatusIsActive(sproutK) {
			s.QueueAttackWithSnap(&aiSprout, &st.sprout, c.Base.Level, 0)
			s.After(tick, src, sproutTickPeriod)
		}
	}
	grow := flat.Fn(func(int) {
		if !st.proc {
			return
		}
		st.src = s.F
		dur := 180
		if st.extend {
			dur += 180
		}
		c.AddStatus(sproutK, dur, true)
		ai := aiSprout
		c.Snapshot(&ai, &st.sprout)
		c.QueueTask(tick, s.F, sproutHitmark)
	})

	// skill
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Floral Brush",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               skill[c.TalentSkill()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2)),
	}
	aiC6 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Forest of Falling Arrows (C6)",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       2,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4)),
	}
	var onHit [len(st.hit)]flat.CB
	for i := range onHit {
		onHit[i] = func(*flat.Hit) {
			if st.hit[i] {
				return
			}
			st.hit[i] = true
			if cons >= 6 {
				s.QueueAttack(&aiC6, 0, 22)
			}
			s.QueueParticle(3, attributes.Dendro, c.ParticleDelay)
		}
	}
	flies := flat.Fn(func(int) { c.AddStatus(skillK, skillReturn-skillRelease, false) })
	c.Skill = func(flat.Params) flat.Anim {
		st.casts = (st.casts + 1) % len(st.hit)
		st.hit[st.casts] = false
		for _, m := range skillHitmarks {
			s.QueueAttack(&aiSkill, skillRelease, m, onHit[st.casts])
		}
		s.After(flies, 0, skillRelease)
		st.extend = false
		st.proc = cons >= 2 && asc >= 1
		s.After(grow, 0, skillReturn)
		c.SetCDWithDelay(action.ActionSkill, 720, 20)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionJump], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Trump-Card Kitty (Explosion)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupColleiBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burstExplosion[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 5.5)),
	}
	aiLeap := aiBurst
	aiLeap.Abil, aiLeap.Mult = "Trump-Card Kitty (Leap)", burstLeap[c.TalentBurst()]
	aiLeap.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 4))
	var leap, zone flat.Fn
	leap = func(i int) {
		if c.StatusIsActive(burstK) {
			s.QueueAttackWithSnap(&aiLeap, &st.snaps[i], c.Base.Level, 0)
			s.After(leap, i, leapTickPeriod)
		}
	}
	zone = func(int) { // the player never leaves it
		if c.StatusIsActive(burstK) {
			s.ActiveChar().AddStatus(a4K, 60, true)
			s.After(zone, 0, 30)
		}
	}
	explode := flat.Fn(func(int) {
		st.extends = 0
		c.AddStatus(burstK, 378, false)
		st.bursts ^= 1
		ai := aiBurst
		c.Snapshot(&ai, &st.snaps[st.bursts])
		s.After(leap, st.bursts, leapHitmark-explosionHitmark)
		zone(0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, explosionHitmark, explosionHitmark)
		s.After(explode, 0, explosionHitmark)
		if cons >= 4 {
			for _, x := range s.Chars {
				if x != c {
					x.AddStatMod(flat.StatMod{Key: c4K, Dur: 720, Hitlag: true, Stat: attributes.EM, Val: 60})
				}
			}
		}
		c.SetCD(action.ActionBurst, 900)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		on := func(f func(h *flat.Hit)) {
			s.OnReact(f, flat.Burning, flat.Quicken, flat.Aggravate, flat.Spread, flat.Bloom, flat.Hyperbloom, flat.Burgeon, flat.LunarBloom)
		}
		if asc >= 1 {
			on(func(*flat.Hit) {
				if c.StatusIsActive(skillK) {
					st.proc = true
				}
			})
		}
		if asc >= 4 {
			on(func(h *flat.Hit) {
				if st.extends < 3 && c.StatusIsActive(burstK) && s.Chars[h.ActorIndex].StatusIsActive(a4K) {
					c.ExtendStatus(burstK, 60)
					st.extends++
				}
			})
		}
		if cons >= 1 {
			c.AddStatMod(flat.StatMod{Key: s.Key("collei-c1"), Dur: -1, Stat: attributes.ER, Fn: func() float64 {
				if s.Active() != c.Index {
					return 0.2
				}
				return 0
			}})
		}
		if cons >= 2 && asc >= 1 {
			on(func(*flat.Hit) {
				if st.extend || !c.StatusIsActive(sproutK) && !c.StatusIsActive(skillK) {
					return
				}
				st.extend = true
				c.ExtendStatus(sproutK, 180)
			})
		}
	}
}
