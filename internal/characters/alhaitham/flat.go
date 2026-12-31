package alhaitham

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

func init() { flat.RegisterChar(keys.Alhaitham, newFlat, "7ecb1bb748015bd9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 14, 7
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ mirrors, src, c2 int }{})
	var (
		a1ICD   = s.PublicStatus(a1IcdKey)
		projICD = s.Key(projectionICDKey)
		partICD = s.Key(particleICDKey)
		c1ICD   = s.Key(c1IcdKey)
		c6K     = s.Key(c6key)
		c6CD    = s.Key(c6key + "#" + attributes.CD.String())
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if (a != action.ActionSkill || k != "hold") && (a != action.ActionLowPlunge || k != "short") {
				flat.Refuse("alhaitham %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Infuse = func(ai *flat.Info) {
		if st.mirrors > 0 && (ai.AttackTag == attacks.AttackTagNormal || ai.AttackTag == attacks.AttackTagExtra || ai.AttackTag == attacks.AttackTagPlunge) {
			ai.Element = attributes.Dendro
		}
	}

	// mirrors
	var lose flat.Fn
	loss := func(src, n int) {
		if n <= 0 || st.src != src || st.mirrors == 0 {
			return
		}
		st.mirrors = max(st.mirrors-n, 0)
		if st.mirrors > 0 {
			s.After(lose, src, mirrorInterval)
		}
	}
	lose = func(src int) { loss(src, 1) }
	var c2 [c2MaxStacks]flat.StatMod
	for i := range c2 {
		c2[i] = flat.StatMod{Key: s.Key(c2ModName(i + 1)), Dur: 480, Hitlag: true, Stat: attributes.EM, Val: 50}
	}
	c6 := s.StatMods(c6key, 360, true, []attributes.Stat{attributes.CR, attributes.CD}, func(i int) float64 { return [...]float64{0.1, 0.7}[i] })
	gain := func(n int) {
		if n == 0 {
			return
		}
		if st.mirrors == 0 {
			st.src = s.F
			s.After(lose, s.F, mirrorInterval)
		}
		st.mirrors += n
		if cons >= 2 {
			for range n {
				c.AddStatMod(c2[st.c2])
				st.c2 = (st.c2 + 1) % c2MaxStacks
			}
		}
		if st.mirrors <= 3 {
			return
		}
		if cons >= 6 {
			for range st.mirrors - 3 {
				if c.StatModIsActive(c6K) {
					c.ExtendStatMod(c6K, 360)
					c.ExtendStatMod(c6CD, 360)
				} else {
					c6(c)
				}
			}
		}
		st.mirrors = 3
		if s.F != st.src {
			st.src = s.F
			s.After(lose, s.F, mirrorInterval)
		}
	}
	var a1 flat.CB
	if asc >= 1 {
		a1 = func(*flat.Hit) {
			if s.StatusDuration(a1ICD) == 0 {
				s.StatusAdd(a1ICD, 720)
				gain(1)
			}
		}
	}

	// projection attacks
	var projections [3]flat.Info
	for i := range projections {
		ai := flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Chisel-Light Mirror: Projection Attack %v", i+1),
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagElementalArt,
			ICDGroup:   attacks.ICDGroupAlhaithamProjectionAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       mirrorAtk[c.TalentSkill()],
		}
		switch i {
		case 0:
			ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 7, 3))
		case 1:
			ai.At = s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: -0.1}, 5.5, 180))
		case 2:
			ai.StrikeType = attacks.StrikeTypeSpear
			ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 4}, 4))
		}
		projections[i] = ai
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 1.5*60, true)
			s.QueueParticle(1, attributes.Dendro, c.ParticleDelay)
		}
	}
	var c1 flat.CB
	if cons >= 1 {
		c1 = func(*flat.Hit) {
			if !c.StatusIsActive(c1ICD) {
				c.ReduceCD(action.ActionSkill, 72)
				c.AddStatus(c1ICD, 60, true)
			}
		}
	}
	project := func(*flat.Hit) {
		if c.StatusIsActive(projICD) || s.Active() != c.Index || st.mirrors == 0 {
			return
		}
		n := st.mirrors
		ai := &projections[n-1]
		ai.FlatDmg = mirrorEm[c.TalentSkill()] * c.Stat(attributes.EM)
		marks := mirror3Hitmarks
		switch n {
		case 2:
			marks = mirror2HitmarksLeft
			if s.Rand.Float64() < 0.5 {
				marks = mirror2HitmarksRight
			}
		case 1:
			marks = mirror1HitmarkLeft
			if s.Rand.Float64() < 0.5 {
				marks = mirror1HitmarkRight
			}
		}
		for _, m := range marks {
			s.QueueAttack(ai, snapshotTimings[n-1], m, c1, particle)
		}
		c.AddStatus(projICD, 96, true)
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		strike := attacks.StrikeTypeSlash
		if n == 1 {
			strike = attacks.StrikeTypeSpear
		}
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         strike,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m, project)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagExtraAttack,
			ICDGroup:   attacks.ICDGroupAlhaithamExtraAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i], a1, project)
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// the plunge under the burst of Xianyun
	land := func(h *flat.Hit) {
		if a1 != nil {
			a1(h)
		}
		project(h)
	}
	low, high := c.Plunges(flat.AirPlunge{
		// gcsim has the frames of his own plunge for the low one
		Low:     flat.Fall{Frames: lowPlungeFramesAL, Hitmark: lowPlungeHitmarkXY, CanQueue: lowPlungeFramesAL[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFramesXY, Hitmark: highPlungeHitmarkXY, CanQueue: highPlungeFramesXY[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmarkXY,
		TouchY:  1,
		Change:  func(*flat.Info) flat.CB { return land },
	})
	c.HighPlunge = high

	// his own plunge, after a held skill only
	aiPlunge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Low Plunge Attack",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   lowPlungePoiseDMG,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       lowPlunge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3)),
	}
	const shorter = 20
	shortFrames := make([]int, len(lowPlungeFramesAL))
	for i, f := range lowPlungeFramesAL {
		shortFrames[i] = f - shorter
	}
	errPlunge := errors.New("low_plunge can only be used while airborne or after hold skill")
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if _, a := s.LastAction(); a != action.ActionSkill || s.LastParams()["hold"] != 1 {
			if c.Lands() {
				return low(p)
			}
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		m, fr := lowPlungeHitmarkAL, lowPlungeFramesAL
		if p["short"] > 0 {
			m, fr = m-shorter, shortFrames
		}
		s.QueueAttack(&aiPlunge, m, m, a1, project)
		return flat.AbilAnim(fr, fr[action.ActionDash], action.PlungeAttackState)
	}

	// skill
	aiTap := flat.Info{
		Abil:               "Universality: An Elaboration on Form",
		ActorIndex:         c.Index,
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Dendro,
		Durability:         25,
		Mult:               rushAtk[c.TalentSkill()],
		HitlagHaltFrames:   0.04 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 1}, 2.25)),
	}
	aiHold := aiTap
	aiHold.Abil += " (Hold)"
	aiHold.At = s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 2}, 2.25))
	skillGain := flat.Fn(func(int) {
		if st.mirrors == 0 {
			gain(2)
			return
		}
		gain(1)
	})
	c.Skill = func(p flat.Params) flat.Anim {
		ai, at, mark, fr, next := &aiTap, 15, skillTapHitmark, skillTapFrames, action.ActionAttack
		if p["hold"] == 1 {
			ai, at, mark, fr, next = &aiHold, 23, skillHoldHitmark, skillHoldFrames, action.ActionLowPlunge
		}
		s.After(skillGain, 0, at)
		ai.FlatDmg = rushEm[c.TalentSkill()] * c.Stat(attributes.EM)
		s.QueueAttack(ai, mark, mark)
		c.SetCDWithDelay(action.ActionSkill, 18*60, at)
		return flat.AbilAnim(fr, fr[next], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		Abil:       "Particular Field: Fetters of Phenomena",
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burstAtk[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 7.1}, 6.8)),
	}
	c4Loss, c4Gain := s.Key("alhaitham-c4-loss"), s.Key("alhaitham-c4-gain")
	after := flat.Fn(func(n int) {
		if s.Active() != c.Index {
			return
		}
		gain(n)
		if cons >= 4 && n > 0 {
			c.AddStatMod(flat.StatMod{Key: c4Gain, Dur: 900, Hitlag: true, Stat: attributes.DendroP, Val: 0.1 * float64(n)})
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		used := st.mirrors
		aiBurst.FlatDmg = burstEm[c.TalentBurst()] * c.Stat(attributes.EM)
		for i := range 4 + 2*used {
			s.QueueAttack(&aiBurst, 67, burstHitmark+i*21)
		}
		c.ConsumeEnergy(6)
		c.SetCD(action.ActionBurst, 18*60)
		made := 3 - used
		if cons >= 6 {
			made = 3
		}
		loss(st.src, used)
		if cons >= 4 && used > 0 {
			for _, x := range s.Chars {
				if x != c {
					x.AddStatMod(flat.StatMod{Key: c4Loss, Dur: 900, Hitlag: true, Stat: attributes.EM, Val: 30.0 * float64(used)})
				}
			}
		}
		c.QueueTask(after, made, 184)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	c.Fields = map[string]func() int{
		"mirrors": func() int { return st.mirrors },
		"c2-stacks": func() int {
			n := 0
			for i := range c2 {
				if c.StatModIsActive(c2[i].Key) {
					n++
				}
			}
			return n
		},
	}
	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				st.src, st.mirrors = -1, 0
			}
		})
		if asc >= 4 {
			c.AddAttackMod(s.Key("alhaitham-a4"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst || h.ICDGroup == attacks.ICDGroupAlhaithamProjectionAttack {
					h.Stats[attributes.DmgP] += min(0.001*c.Stat(attributes.EM), 1)
				}
			})
		}
	}
}
