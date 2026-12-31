package mualani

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

func init() { flat.RegisterChar(keys.Mualani, newFlat, "c0564a99185cca31") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	type wave struct { // a burst on its way
		snap   attributes.Stats
		stacks int
	}
	st := flat.Keep(s, &struct {
		src      int // of the drain of the points
		momentum int
		a1, a4   int
		c1Done   bool
		bursts   int
		waves    [4]wave
	}{})
	var (
		ns       = c.NewNightsoul()
		partICD  = s.Key(particleICDKey)
		waveICD  = s.Key(momentumIcdKey)
		surfing  = s.Key(surfingKey)
		prey     = s.Key(markedAsPreyKey)
		a4       = s.Key(a4Key)
		blessed  = ns.HasBlessing
		inMotion = func() bool {
			if s.Active() != c.Index || !blessed() || !c.StatusIsActive(surfing) {
				return false
			}
			switch s.State() {
			case action.DashState, action.JumpState, action.WalkState:
				return true
			}
			return false
		}
	)
	ns.Max = 60
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if k != "travel" || v < 0 || a != action.ActionAttack && a != action.ActionBurst {
				flat.Refuse("mualani %v[%v=%v]", a, k, v)
			}
		}
	}
	c.N0 = func() {
		c.N0Xingqiu, c.N0Yelan = 11, 11
		if blessed() {
			c.N0Yelan = 9
			if st.momentum >= 3 {
				c.N0Xingqiu, c.N0Yelan = 44, 37
			}
		}
	}
	c.Fields = map[string]func() int{
		"momentum": func() int { return st.momentum },
		"nightsoul.state": func() int {
			if blessed() {
				return 1
			}
			return 0
		},
		"nightsoul.duration": ns.Duration,
	}
	c.Numbers = map[string]func() float64{"nightsoul.points": ns.Points}
	c.Blocked = func(a action.Action) bool {
		return a == action.ActionAttack && blessed() && c.Charges(a) <= 0
	}
	c.Stam = func(action.Action) float64 {
		if blessed() {
			return 0
		}
		return -1
	}
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && blessed() {
			return player.ErrInvalidChargeAction
		}
		return nil
	}

	cancel := func() {
		ns.ExitBlessing()
		c.SetCD(action.ActionSkill, 6*60)
		c.ResetCD(action.ActionAttack)
		c.DeleteStatus(surfing)
		st.momentum = 0
		st.src = -1
	}
	spend := func(v float64) {
		ns.Consume(v)
		if ns.Points() <= 0.00001 {
			cancel()
		}
	}
	var drain flat.Fn
	drain = func(src int) {
		if st.src != src || !blessed() {
			return
		}
		spend(1)
		c.QueueTask(drain, src, 6)
	}

	// attack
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
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.7)),
		}
	}

	// bite
	var bites [4]flat.Info // by momentum
	for n := range bites {
		bites[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Sharky's Bite (%v momentum)", n),
			AttackTag:  attacks.AttackTagNormal,
			ExtraTag:   attacks.AttackTagNightsoul,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
		}
	}
	bites[3].Abil = "Sharky's Surging Bite"
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, particleICD, true)
		n := 4.0
		if s.Rand.Float64() < .5 {
			n = 5
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	unmark := func(*flat.Hit) { s.EnemyDeleteStatus(prey) }
	c2Point := flat.Fn(func(int) { ns.Generate(1) })
	puffer := flat.Fn(func(int) {
		if !blessed() {
			return
		}
		ns.Generate(20)
		if cons >= 2 {
			st.momentum = min(st.momentum+1, 3)
			if st.a1 == 2 {
				for i := range 12 {
					c.QueueTask(c2Point, 0, i*10+10)
				}
			}
		}
		if cons >= 4 {
			c.AddEnergy(8)
		}
	})
	var onA1 flat.CB
	if asc >= 1 {
		onA1 = func(*flat.Hit) {
			if st.a1 < 2 {
				st.a1++
				c.QueueTask(puffer, 0, a1Delay)
			}
		}
	}
	chomp := flat.Fn(func(n int) {
		st.momentum = 0
		mult := bite[c.TalentSkill()] + momentumBonus[c.TalentSkill()]*float64(n)
		if n >= 3 {
			c1 := 0.0
			if cons >= 1 && !st.c1Done {
				st.c1Done = cons < 6
				c1 = 0.66
			}
			mult += surgingBite[c.TalentSkill()] + c1
		}
		ai := bites[n]
		ai.FlatDmg = mult * c.MaxHP()
		s.QueueAttack(&ai, 0, 0, particle, unmark, onA1)
		c.SetCD(action.ActionAttack, 1.8*60)
	})
	c.Attack = func(flat.Params) flat.Anim {
		if blessed() {
			c.NormalCounter = 0
			n := st.momentum
			c.QueueTask(chomp, n, sharkBiteHitmarks[n])
			first := action.ActionWalk
			if n >= 3 {
				first = action.ActionDash
			}
			return flat.AbilAnim(sharkBiteFrames[n], sharkBiteFrames[n][first], action.NormalAttackState)
		}
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m)
		a := c.NormalAnim(attackFrames, attackCQA[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3.5)),
	}
	var charges [2]flat.Anim
	for i, windup := range [2]int{0, 13} {
		charges[i] = flat.Anim{
			Fn:       func(next action.Action) int { return windup + chargeFrames[next] },
			Length:   windup + chargeFrames[action.InvalidAction],
			CanQueue: windup + chargeFrames[action.ActionSwap],
			State:    action.ChargeAttackState,
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		i, m := 0, shortChargeHitmark
		switch s.State() {
		case action.Idle, action.DashState, action.JumpState, action.WalkState, action.SwapState:
			i, m = 1, m+13
		}
		s.QueueAttack(&aiCharge, m, m)
		return charges[i]
	}

	// dash and jump on the shark
	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		if !blessed() {
			return dash(p)
		}
		spend(10)
		return flat.AbilAnim(skillDashFrames, skillDashFrames[action.ActionSwap], action.DashState)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		if !blessed() {
			return jump(p)
		}
		if _, last := s.LastAction(); last == action.ActionDash {
			spend(14)
		} else {
			spend(2)
		}
		return flat.AbilAnim(skillJumpFrames, skillJumpFrames[action.ActionAttack], action.JumpState)
	}

	// skill
	surf := flat.Fn(func(int) {
		c.AddStatus(surfing, -1, false)
		drain(st.src)
	})
	enter := flat.Fn(func(int) {
		ns.Enter(60, -1)
		c.DeleteStatus(partICD)
		st.a1 = 0
		st.c1Done = false
		if cons >= 2 {
			st.momentum = 2
		}
		st.src = s.F
		c.QueueTask(surf, 0, 6)
	})
	walking := func(next action.Action) int {
		if next == action.ActionWalk {
			return skillDelay
		}
		return skillFrames[next]
	}
	c.Skill = func(flat.Params) flat.Anim {
		if blessed() {
			cancel()
			return flat.AbilAnim(skillCancelFrames, skillCancelFrames[action.ActionBurst], action.SkillState)
		}
		c.QueueTask(enter, 0, skillDelay)
		if s.State() == action.WalkState {
			return flat.Anim{Fn: walking, Length: skillFrames[action.InvalidAction], CanQueue: skillDelay, State: action.SkillState}
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
	}
	aiSurf := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Surfing Hit",
		AttackTag:          attacks.AttackTagNone,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         100,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: 0.9}, 0, 1)),
	}
	bumps, _ := s.Target().AttackWillLand(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: 0.9}, 0, 1))
	onSurf := func(*flat.Hit) {
		if s.EnemyStatusIsActive(waveICD) {
			return
		}
		s.EnemyStatus(prey, markedAsPreyDur, true)
		s.EnemyStatus(waveICD, momentumIcd, false)
		st.momentum = min(st.momentum+1, 3)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Boomsharka-laka",
		AttackTag:  attacks.AttackTagElementalBurst,
		ExtraTag:   attacks.AttackTagNightsoul,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5)),
	}
	splash := flat.Fn(func(i int) {
		w := &st.waves[i]
		hp := c.MaxHP()
		ai := aiBurst
		ai.FlatDmg = burst[c.TalentBurst()] * hp
		if asc >= 4 {
			ai.FlatDmg += 0.15 * float64(w.stacks) * hp
		}
		s.QueueAttackWithSnap(&ai, &w.snap, c.Base.Level, 0)
	})
	launch := flat.Fn(func(x int) {
		c.Snapshot(&aiBurst, &st.waves[x&3].snap)
		s.After(splash, x&3, x>>2)
	})
	c.Burst = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 70
		}
		i := st.bursts & 3
		st.bursts++
		st.waves[i].stacks = 0
		if c.StatusIsActive(a4) {
			st.waves[i].stacks = st.a4
		}
		st.a4 = 0
		c.QueueTask(launch, travel<<2|i, burstHitmarks)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(11)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) {
				if !c.StatusIsActive(a4) {
					st.a4 = 0
				}
				st.a4 = min(st.a4+1, 3)
				c.AddStatus(a4, 20*60, true)
			})
		}
		if cons >= 4 {
			c.AddAttackMod(s.Key(c4key), -1, true, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += 0.75
				}
			})
		}
		s.OnSwap(func(_, _ int) {
			if blessed() {
				cancel()
			}
		})
		if bumps {
			s.OnTick(inMotion, func() {
				if inMotion() && !s.EnemyStatusIsActive(waveICD) {
					s.QueueAttack(&aiSurf, 0, 0, onSurf)
				}
			})
		}
	}
}
