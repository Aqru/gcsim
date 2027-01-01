package ayaka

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

func init() { flat.RegisterChar(keys.KamisatoAyaka, newFlat, "a61605ef8e1933b5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ c6 bool }{cons >= 6})
	var (
		a1      = s.Key("ayaka-a1")
		a4      = s.Key("ayaka-a4")
		c1ICD   = s.Key(c1ICDKey)
		c4      = s.Key("ayaka-c4")
		c6      = s.Key("ayaka-c6")
		dash    = s.Key("ayaka-dash")
		partICD = s.Key(particleICDKey)
	)
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionDash {
			return 10
		}
		return -1
	}
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("ayaka %v with parameters", a)
		}
		if a != action.ActionCharge {
			return
		}
		s.NoOddGadgets("ayaka's charged attack")
	}

	var onC1, onC4, onC6 flat.CB
	if cons >= 1 {
		onC1 = func(h *flat.Hit) {
			if h.Element != attributes.Cryo || c.StatusIsActive(c1ICD) || s.Rand.Float64() < .5 {
				return
			}
			c.ReduceCD(action.ActionSkill, 18)
			c.AddStatus(c1ICD, 6, true)
		}
	}
	if cons >= 4 {
		onC4 = func(h *flat.Hit) {
			if h.Dmg != 0 {
				s.AddDefMod(c4, 60*6, -0.3)
			}
		}
	}
	c6Buff := func() {
		c.AddAttackMod(c6, -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagExtra {
				h.Stats[attributes.DmgP] += 2.98
			}
		})
	}
	if cons >= 6 {
		back := flat.Fn(func(int) {
			st.c6 = true
			c6Buff()
		})
		off := flat.Fn(func(int) {
			c.DeleteAttackMod(c6)
			c.QueueTask(back, 0, 600)
		})
		onC6 = func(*flat.Hit) {
			if st.c6 {
				st.c6 = false
				c.QueueTask(off, 0, 30)
			}
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionSkill], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		group, center := attacks.ICDGroupDefault, s.Player()
		if n == 4 {
			group, center = attacks.ICDGroupPoleExtraAttack, s.Target()
		}
		at := s.Pattern(combat.NewCircleHitFanAngle(s.Player(), center, info.Point{Y: attackOffsets[n]}, attackRadius[n], attackFanAngles[n]))
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           group,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				Mult:               mult[c.TalentAttack()],
				At:                 at,
			})
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0, onC1) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		hm := attackHitmarks[n]
		for i, m := range hm {
			c.QueueTask(strike, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, hm[len(hm)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		ICDGroup:   attacks.ICDGroupAyakaExtraAttack,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       ca[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 1)),
	}
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 5), nil) != nil
	cut := flat.Fn(func(int) { s.QueueAttack(&aiCharge, 0, 0, onC1, onC6) })
	// it also cuts around up to 4 dendro cores near the enemy
	var around [32]flat.Info
	for i := range around {
		around[i] = aiCharge
		around[i].At = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 1))
	}
	places := flat.Keep(s, new(struct {
		at [len(around)]info.Point
		n  int
	}))
	cutCore := flat.Fn(func(i int) {
		s.MovePattern(around[i].At, places.at[i])
		s.QueueAttack(&around[i], 0, 0, onC1, onC6)
	})
	area := info.NewCircle(s.Target().Pos(), 4, info.DefaultDirection(), 360)
	look := flat.Fn(func(int) {
		if !near {
			return
		}
		for _, m := range chargeHitmarks {
			s.After(cut, 0, m-chargeHitmarks[0]+1)
		}
		cores := 0
		s.Cores(func(_ int, body *info.Circle) {
			if cores == 4 || !area.PointInShape(body.Pos()) {
				return
			}
			cores++
			i := places.n % len(around)
			places.n++
			places.at[i] = body.Pos()
			for _, m := range chargeHitmarks {
				s.After(cutCore, i, m-chargeHitmarks[0]+1)
			}
		})
	})
	c.Charge = func(flat.Params) flat.Anim {
		s.After(look, 0, chargeHitmarks[0]-1)
		return flat.AbilAnim(chargeFrames, chargeHitmarks[2], action.ChargeAttackState)
	}

	// dash
	aiDash := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dash",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagDash,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.1}, 2)),
	}
	var onDash flat.CB
	if asc >= 4 {
		onDash = func(*flat.Hit) {
			s.RestoreStam(10)
			c.AddStatMod(flat.StatMod{Key: a4, Dur: 600, Hitlag: true, Stat: attributes.CryoP, Val: 0.18})
		}
	}
	infuse := flat.Fn(func(int) {
		c.AddInfusion(dash, attributes.Cryo, 300, true, 1<<attacks.AttackTagNormal|1<<attacks.AttackTagExtra|1<<attacks.AttackTagPlunge)
	})
	c.Dash = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiDash, dashHitmark, dashHitmark, onDash)
		s.After(infuse, 0, dashHitmark)
		c.DashStam()
		return flat.AbilAnim(dashFrames, dashFrames[action.ActionDash], action.DashState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hyouka",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.5)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, false)
		n := 4.0
		if s.Rand.Float64() < 0.5 {
			n = 5
		}
		s.QueueParticle(n, attributes.Cryo, c.ParticleDelay)
	}
	a1Buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += 0.3
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		if asc >= 1 {
			c.AddAttackMod(a1, 360, true, a1Buff)
		}
		s.QueueAttack(&aiSkill, 0, skillHitmark, particle)
		c.SetCD(action.ActionSkill, 600)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBloom := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Soumetsu (Bloom)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burstBloom[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 5)),
	}
	aiCut := aiBloom
	aiCut.Abil = "Soumetsu (Cutting)"
	aiCut.StrikeType = attacks.StrikeTypeSlash
	aiCut.Mult = burstCut[c.TalentBurst()]
	aiCut.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 0.3}, 3))
	aiMiniBloom, aiMiniCut := aiBloom, aiCut
	aiMiniBloom.Abil = "Mini-Frostflake Seki no To (Bloom) (C2)"
	aiMiniBloom.Mult = burstBloom[c.TalentBurst()] * .2
	aiMiniBloom.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3))
	aiMiniCut.Abil = "Mini-Frostflake Seki no To (Cutting) (C2)"
	aiMiniCut.Mult = burstCut[c.TalentBurst()] * .2
	aiMiniCut.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 0.3}, 1.5))
	flake := func(main, mini *flat.Info, delay int) {
		s.QueueAttack(main, burstHitmark, burstHitmark+delay, onC4)
		if cons >= 2 {
			s.QueueAttack(mini, burstHitmark, burstHitmark+delay, onC4)
			s.QueueAttack(mini, burstHitmark, burstHitmark+delay, onC4)
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		flake(&aiBloom, &aiMiniBloom, 300)
		for i := range 19 {
			flake(&aiCut, &aiMiniCut, i*15)
		}
		c.ConsumeEnergy(8)
		c.SetCD(action.ActionBurst, 20*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	return func() {
		if cons >= 6 {
			c6Buff()
		}
	}
}
