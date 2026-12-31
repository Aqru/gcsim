package wanderer

import (
	"errors"
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Wanderer, newFlat, "c65bb494f7694a4e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	flat.Keep(s, &c.N0Xingqiu)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		points, most int
		a4Prob       float64
		c6           int
		kinds        [4]attributes.Element // a1 can still take them
		kindN        int
		// the current animation
		windup int
		speed  float64
		frames []int
	}{most: 100, a4Prob: 0.16})
	var (
		hover    = s.Key(skillKey)
		partICD  = s.Key(particleICDKey)
		canFall  = s.Key(plungeAvailableKey)
		a4K      = s.Key(a4Key)
		a4Stop   = s.Key(a4Prevent)
		a4ICD    = s.Key(a4IcdKey)
		electro  = s.Key(a1ElectroKey)
		zapICD   = s.Key(a1ElectroIcdKey)
		pyro     = s.Key(a1PyroKey)
		cryo     = s.Key(a1CryoKey)
		c1K      = s.Key("wanderer-c1-atkspd")
		c2K      = s.Key("wanderer-c2-burstbonus")
		c6ICD    = s.Key(c6ICDKey)
		usualFor = c.DashLength()
	)
	c.Fields = map[string]func() int{"skydweller-points": func() int { return max(st.points, 0) }}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && a == action.ActionAttack:
			case k == "collision" && a == action.ActionLowPlunge:
			default:
				flat.Refuse("wanderer %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Stam = func(action.Action) float64 {
		if c.StatusIsActive(hover) {
			return 0
		}
		return -1
	}

	// land ends the hovering and gives the frames of the fall
	land := func() int {
		c.DeleteStatus(hover)
		s.SetSwapCD(26)
		c.DeleteStatus(a4K)
		c.DeleteStatus(a4Stop)
		st.points = 0
		st.a4Prob = 0.16
		c.SetCD(action.ActionSkill, 360)
		c.DeleteStatMod(pyro)
		c.DeleteStatMod(cryo)
		c.DeleteStatus(electro)
		c.DeleteStatMod(c1K)
		c.AddStatus(canFall, 26, true)
		return 26
	}
	checkEnd := func() int {
		if c.StatusIsActive(hover) && st.points <= 0 {
			return land()
		}
		return 0
	}
	// anim is an animation that comes windup frames later
	later := func(next action.Action) int { return st.windup + frames.AtkSpdAdjust(st.frames[next], st.speed) }
	laterPlain := func(next action.Action) int { return st.windup + st.frames[next] }
	constant := func(action.Action) int { return st.windup }
	anim := func(windup int, speed float64, fr []int, canQueue int, state action.AnimationState) flat.Anim {
		st.windup, st.speed, st.frames = windup, speed, fr
		return flat.Anim{Fn: later, Length: windup + fr[action.InvalidAction], CanQueue: windup + canQueue, State: state}
	}

	// a4
	aiA4 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Gales of Reverie",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagWandererA4,
		ICDGroup:   attacks.ICDGroupWandererA4,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
	}
	a4 := func() bool {
		if !c.StatusIsActive(a4K) || c.StatusIsActive(a4Stop) {
			return false
		}
		c.DeleteStatus(a4K)
		c.AddStatus(a4Stop, 20, true)
		aiA4.Mult = 0.35 // the hit takes a copy
		if c.StatModIsActive(c1K) {
			aiA4.Mult = 0.6
		}
		for _, r := range a4Release {
			s.QueueAttack(&aiA4, r, r+a4Hitmark)
		}
		return true
	}

	// callbacks
	var onA4, onZap, onC6 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			if !c.StatusIsActive(hover) || c.StatusIsActive(a4K) || c.StatusIsActive(a4ICD) {
				return
			}
			c.AddStatus(a4ICD, 6, true)
			if s.Rand.Float64() > st.a4Prob {
				st.a4Prob += 0.12
				return
			}
			st.a4Prob = 0.16
			c.AddStatus(a4K, 20*60, true)
			if s.State() == action.DashState {
				a4()
			}
		}
	}
	if asc >= 1 {
		onZap = func(*flat.Hit) {
			if c.StatusIsActive(electro) && !c.StatusIsActive(zapICD) {
				c.AddStatus(zapICD, 12, true)
				c.AddEnergy(0.8)
			}
		}
	}
	if cons >= 6 {
		aiC6 := flat.Info{
			ActorIndex: c.Index,
			Abil:       "Shugen: The Curtains’ Melancholic Sway",
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagWandererC6,
			ICDGroup:   attacks.ICDGroupWandererC6,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Anemo,
			Durability: 25,
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2)),
		}
		onC6 = func(h *flat.Hit) {
			if !c.StatusIsActive(hover) || st.points <= 0 {
				return
			}
			if st.c6 < 5 && !c.StatusIsActive(c6ICD) && st.points < 40 {
				c.AddStatus(c6ICD, 12, true)
				st.c6++
				st.points += 4
			}
			aiC6.Mult = h.Mult * 0.4
			s.QueueAttack(&aiC6, 8, 8)
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(hover) && !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 2*60, true)
			s.QueueParticle(1, attributes.Anemo, c.ParticleDelay)
		}
	}

	// attack
	near := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1))
	var normals, hovering [normalHitNum][]flat.Info
	for n := range attack {
		wide := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadiusE[n]))
		for _, mult := range attack[n] {
			ai := flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				ICDTag:     attacks.ICDTagNormalAttack,
				StrikeType: attacks.StrikeTypeDefault,
				Element:    attributes.Anemo,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         near,
			}
			normals[n] = append(normals[n], ai)
			ai.Abil += " (Windfavored)"
			ai.Mult = skillNABonus[c.TalentSkill()] * mult[c.TalentAttack()]
			ai.At = wide
			hovering[n] = append(hovering[n], ai)
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		windup := checkEnd()
		n := c.NormalCounter
		hits, release, fr, can := normals[n], attackReleaseNormal[n], attackFramesNormal, attackCQANormal[n]
		_, last := s.LastAction()
		if c.StatusIsActive(hover) {
			c.N0Xingqiu = 12
			hits, release, fr, can = hovering[n], attackReleaseE[n], attackFramesE, attackCQAE[n]
			switch last {
			case action.ActionDash:
				windup = -3
			case action.ActionCharge, action.ActionJump:
				windup = -2
			}
		} else {
			c.N0Xingqiu = 0
			switch last {
			case action.ActionAttack:
				if n == 0 {
					windup += 3
				}
			case action.ActionCharge, action.ActionBurst:
				windup -= 2
			}
		}
		travel, ok := p["travel"]
		if !ok {
			travel = 5
		}
		for i, r := range release {
			s.QueueAttack(&hits[i], windup+r, windup+r+travel, onA4, onZap, onC6, particle)
		}
		speed := c.NormalAnim(fr, can).AtkSpd
		c.AdvanceNormal()
		return anim(windup, speed, fr[n], can, action.NormalAttackState)
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.5)),
	}
	aiHover := aiCharge
	aiHover.Abil = "Charge Attack (Windfavored)"
	aiHover.Mult = skillCABonus[c.TalentSkill()] * charge[c.TalentAttack()]
	aiHover.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	c.Charge = func(flat.Params) flat.Anim {
		windup := checkEnd()
		ai, m, fr := &aiCharge, chargeHitmarkNormal, chargeFramesNormal
		_, last := s.LastAction()
		if c.StatusIsActive(hover) {
			ai, m, fr = &aiHover, chargeHitmarkE, chargeFramesE
			switch last {
			case action.ActionAttack:
				windup = -4
			case action.ActionCharge, action.ActionJump:
				windup = -7
			case action.ActionBurst:
				windup = -2
			case action.ActionDash:
				windup = -9
			}
		} else {
			switch last {
			case action.ActionAttack:
				windup -= 2
			case action.ActionLowPlunge:
				windup -= 4
			}
		}
		s.QueueAttack(ai, windup+m, windup+m, onA4, onZap, particle)
		return anim(windup, c.Stat(attributes.AtkSpd), fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hanega: Song of the Wind",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	var deplete flat.Fn
	deplete = func(int) {
		if c.StatusIsActive(hover) {
			st.points--
			s.After(deplete, 0, 6)
		}
	}
	take := func(e attributes.Element) {
		switch e {
		case attributes.Hydro:
			st.most += 20
			st.points += 20
		case attributes.Pyro:
			c.AddStatMod(flat.StatMod{Key: pyro, Dur: 1200, Hitlag: true, Stat: attributes.ATKP, Val: 0.3})
		case attributes.Cryo:
			c.AddStatMod(flat.StatMod{Key: cryo, Dur: 1200, Hitlag: true, Stat: attributes.CR, Val: 0.2})
		case attributes.Electro:
			c.AddStatus(electro, 1200, true)
		}
		n := 0
		for _, x := range st.kinds[:st.kindN] {
			if x != e {
				st.kinds[n] = x
				n++
			}
		}
		st.kindN = n
	}
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	fall := func(next action.Action) int {
		if next == action.ActionLowPlunge {
			return 7
		}
		return 26
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(hover) {
			return flat.Anim{Fn: fall, Length: land(), CanQueue: 7, State: action.Idle}
		}
		c.AddStatus(hover, 20*60, true)
		s.SetSwapCD(math.MaxInt16)
		st.points, st.most, st.c6 = 100, 100, 0
		s.After(deplete, 0, 6)
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark)
		if asc >= 1 {
			st.kinds = [4]attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
			st.kindN = len(st.kinds)
			for range 2 {
				if e := s.Absorb(around, st.kinds[:st.kindN]...); e != attributes.NoElement {
					take(e)
				}
			}
			if cons >= 4 && st.kindN < len(st.kinds) {
				take(st.kinds[s.Rand.Intn(st.kindN)])
			}
		}
		if cons >= 1 {
			c.AddStatMod(flat.StatMod{Key: c1K, Dur: 1200, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.1})
		}
		return flat.AbilAnim(skillFramesNormal, skillFramesNormal[action.ActionSwap], action.SkillState)
	}

	// plunge
	aiPlunge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Low Plunge Attack",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       lowPlunge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiFall := aiPlunge
	aiFall.Abil, aiFall.Durability, aiFall.Mult = "Plunge Collision", 0, plunge[c.TalentAttack()]
	aiFall.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1.5))
	errPlunge := errors.New("only plunge after skill ends")
	c.Flies = true
	c.LowPlunge = func(p flat.Params) flat.Anim {
		delay := checkEnd()
		if !c.StatusIsActive(canFall) {
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		c.DeleteStatus(canFall)
		delay = min(delay, 7)
		if p["collision"] > 0 {
			s.QueueAttack(&aiFall, lowPlungeCollisionHitmark+delay, lowPlungeCollisionHitmark+delay)
		}
		s.QueueAttack(&aiPlunge, delay+lowPlungeHitmark, delay+lowPlungeHitmark)
		return flat.AbilAnim(lowPlungeFrames, lowPlungeHitmark, action.PlungeAttackState)
	}

	// dash, jump and walk
	run := flat.Fn(func(int) {
		s.DashCD()
		c.DashStam()
	})
	c.Dash = func(flat.Params) flat.Anim {
		delay := checkEnd()
		if c.StatusIsActive(hover) {
			if !a4() {
				st.points -= 15
			}
			return flat.AbilAnim(dashFramesE, dashFramesE[action.ActionSkill], action.DashState)
		}
		s.After(run, 0, delay)
		st.windup = usualFor + delay
		return flat.Anim{Fn: constant, Length: st.windup, CanQueue: st.windup, State: action.DashState}
	}
	whole := func(delay int, a flat.Anim) flat.Anim {
		st.windup = delay + a.Length
		a.Frames, a.Fn, a.Length, a.CanQueue = nil, constant, st.windup, st.windup
		return a
	}
	jump, walk := c.Jump, c.Walk
	c.Jump = func(p flat.Params) flat.Anim {
		delay := checkEnd()
		if c.StatusIsActive(hover) {
			return flat.Anim{Frames: EJumpFrames, Length: EJumpFrames[action.ActionJump], CanQueue: EJumpFrames[action.ActionSkill], State: action.JumpState}
		}
		return whole(delay, jump(p))
	}
	c.Walk = func(p flat.Params) flat.Anim {
		delay := checkEnd()
		return whole(delay, walk(p))
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Kyougen: Five Ceremonial Plays",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5)),
	}
	aiBurstE := aiBurst
	aiBurstE.Abil += " (Windfavored)"
	removed := func(next action.AnimationState) {
		if next == action.SwapState {
			checkEnd()
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		delay := checkEnd()
		on := c.StatusIsActive(hover)
		ai := &aiBurst
		if on {
			ai = &aiBurstE
			if cons >= 2 {
				c.AddStatMod(flat.StatMod{
					Key: c2K, Dur: burstFramesE[action.InvalidAction], Hitlag: true,
					Stat: attributes.DmgP, Val: min(float64(st.most-st.points)*0.04, 2),
				})
			}
		}
		for i := range 5 {
			s.QueueAttack(ai, delay+burstSnapshotDelay, delay+burstHitmark+i*burstHitmarkDelay)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(5)
		if on {
			s.SetSwapCD(26)
			st.points = 0
			a := flat.AbilAnim(burstFramesE, burstFramesE[action.ActionWalk], action.BurstState)
			a.OnRemoved = removed
			return a
		}
		st.windup, st.frames = delay, burstFramesNormal
		return flat.Anim{
			Fn: laterPlain, Length: delay + burstFramesNormal[action.InvalidAction],
			CanQueue: delay + burstFramesNormal[action.ActionAttack], State: action.BurstState,
		}
	}
	return nil
}
