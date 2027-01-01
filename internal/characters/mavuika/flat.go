package mavuika

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Mavuika, newFlat, "207971685133fad0") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 0
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 22, 22
	flat.Keep(s, &c.NormalHits)
	flat.Keep(s, &c.N0Xingqiu)
	flat.Keep(s, &c.N0Yelan)
	cons, asc := c.Cons, c.Base.Ascension
	spirit := maxFightingSpirit
	if v, ok := c.Param("start_energy"); ok {
		spirit = max(min(v, maxFightingSpirit), 0)
	}
	st := flat.Keep(s, &struct {
		spirit, stacks  float64
		soulSrc         int
		bike            bool
		ringSrc, c6Src  int
		a4Src, a4Stacks int
		saved           int // the normal attack the bike was at
		// the charged attack of the bike
		start, frames, skipped, lastHit, src int
		// and what it does to dendro cores
		hook  bool // she meets the new ones too
		cores [64]metCore
		nCore int
		alone [32]flat.Pattern
		nHit  int
	}{spirit: float64(spirit)})
	var (
		ns       = c.NewNightsoul()
		inBurst  = s.Key(burstKey)
		spiritCD = s.Key(energyNAICDKey)
		partICD  = s.Key(particleICDKey)
		recast   = s.Key(skillRecastCDKey)
		a1       = s.Key(a1Key)
		a4       = s.Key(a4Key)
		a4Buf    = s.Key(a4BufKey)
		c1       = s.Key(c1Key)
		c2       = s.Key("mavuika-c2")
		c2Atk    = s.Key("mavuika-c2-base-atk")
		c6ICD    = s.Key(c6IcdKey)
	)
	ns.Max = 80
	if cons >= 1 {
		ns.Max = 120
	}
	c.Fields = map[string]func() int{"nightsoul.state": func() int {
		if ns.HasBlessing() {
			return 1
		}
		return 0
	}}
	c.Numbers = map[string]func() float64{
		"nightsoul.points": ns.Points,
		"fightingspirit":   func() float64 { return st.spirit },
	}
	riding := func() bool { return st.bike && ns.HasBlessing() }

	// the enemy does not move, so where the bike meets it is always the same
	ref := c.Ref.Character.(*char)
	c.Check = func(a action.Action, p flat.Params) {
		if a == action.ActionLowPlunge { // her bike throws her up
			flat.Refuse("mavuika %v", a)
		}
		for k, v := range p {
			switch {
			case a == action.ActionSkill && k == "hold":
			case a == action.ActionDash && (k == "collision" || k == "travel"):
			case a == action.ActionCharge && (k == "final" || k == "hold") && v >= 0:
			default:
				flat.Refuse("mavuika %v[%v=%v]", a, k, v)
			}
		}
		if a == action.ActionCharge {
			s.NoOddGadgets("mavuika's charged attack")
		}
	}
	met, err := ref.buildValidTargetList()
	if err != nil {
		flat.Refuse("mavuika: %v", err)
	}

	// N0 of the bike has no delay for those who follow the normal attacks
	sync := func() {
		n := 22
		if riding() {
			n = 0
		}
		c.N0Xingqiu, c.N0Yelan = n, n
	}
	exitSoul := func() {
		if !ns.HasBlessing() {
			return
		}
		ns.ExitBlessing()
		ns.Clear()
		st.soulSrc = -1
		if st.bike && s.State() == action.NormalAttackState {
			c.NormalCounter = min(3, st.saved)
		} else {
			c.NormalCounter = 0
		}
		c.NormalHits = normalHitNum
		sync()
	}
	spend := func(v float64) {
		if c.StatusIsActive(inBurst) {
			return
		}
		ns.Consume(v)
		if ns.Points() < 0.001 {
			exitSoul()
		}
	}
	var drain flat.Fn
	drain = func(src int) {
		if st.soulSrc != src {
			return
		}
		v := 0.5
		if st.bike {
			v += 0.4
			if s.State() == action.ChargeAttackState {
				v += 0.2
			}
		}
		spend(v)
		c.QueueTask(drain, src, 6)
	}
	enterSoul := func(points float64) {
		if ns.HasBlessing() {
			ns.Generate(points)
			return
		}
		ns.Enter(points, -1)
		st.soulSrc = s.F
		c.QueueTask(drain, s.F, 6)
		sync()
	}

	// what the burst and C2 add to a hit
	bonus := func(per []float64, c2 float64) float64 {
		x, y := 0.0, 0.0
		if c.StatusIsActive(inBurst) {
			x = st.stacks * per[c.TalentBurst()] * c.TotalAtk()
		}
		if cons >= 2 && st.bike {
			y = c2 * c.TotalAtk()
		}
		return x + y
	}

	// rings
	ringAt := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.0}, 6))
	nearRing := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.0}, 6), nil) != nil
	aiRing := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Rings of Searing Radiance",
		AttackTag:  attacks.AttackTagElementalArt,
		ExtraTag:   attacks.AttackTagNightsoul,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skillRing[c.TalentSkill()],
		At:         ringAt,
	}
	aiC6Ring := aiRing
	aiC6Ring.Abil = "Rings of Searing Radiance (C6)"
	aiC6Ring.StrikeType = attacks.StrikeTypePierce
	aiC6Ring.Durability = 0
	aiC6Ring.Mult = 5.0
	aiC6Bike := aiC6Ring
	aiC6Bike.Abil = "Flamestrider (C6)"
	aiC6Bike.StrikeType = attacks.StrikeTypeBlunt
	aiC6Bike.PoiseDMG = 75
	aiC6Bike.Mult = 2.0
	aiC6Bike.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6))
	var onC6 flat.CB
	if cons >= 6 {
		onC6 = func(*flat.Hit) {
			if c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 0.5*60, true)
			s.QueueAttack(&aiC6Bike, 3, 3)
		}
	}
	var ring, ringC2, ringC6 flat.Fn
	ring = func(src int) {
		if st.ringSrc != src || st.bike || !ns.HasBlessing() {
			return
		}
		s.QueueAttack(&aiRing, 0, 0, onC6)
		spend(3)
		c.QueueTask(ring, src, 2*60)
	}
	ringC2 = func(int) {
		if cons < 6 && (st.bike || !ns.HasBlessing()) {
			return
		}
		if nearRing {
			s.AddDefMod(c2, 30, -0.2)
		}
		c.QueueTask(ringC2, 0, 18)
	}
	ringC6 = func(src int) {
		if st.c6Src != src || !riding() {
			return
		}
		s.QueueAttack(&aiC6Ring, 0, 0)
		c.QueueTask(ringC6, src, 180)
	}
	enterBike := func() {
		st.bike = true
		c.NormalHits = bikeHitNum
		c.NormalCounter = 0
		if cons >= 6 {
			st.c6Src = s.F
			c.QueueTask(ringC6, s.F, 180)
		}
		sync()
	}
	exitBike := func() {
		st.bike = false
		c.NormalHits = normalHitNum
		st.ringSrc = s.F
		c.QueueTask(ring, s.F, 2*60)
		if cons >= 2 {
			ringC2(0)
		}
		sync()
	}

	// attack
	at := func(y float64, box []float64) *flat.Pattern {
		if len(box) == 2 {
			return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: y}, box[0], box[1]))
		}
		return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: y}, box[0]))
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           attackPoiseDMG[n],
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 at(attackOffsets[n], attackHitboxes[n]),
		}
	}
	var rides [2][bikeHitNum]flat.Info // without and with the burst
	for b, boxes := range [][][]float64{bikeAttackHitboxes, bikeAttackBurstHitboxes} {
		for n := range rides[b] {
			rides[b][n] = flat.Info{
				ActorIndex:       c.Index,
				Abil:             fmt.Sprintf("Flamestrider Normal %v", n),
				AttackTag:        attacks.AttackTagNormal,
				ExtraTag:         attacks.AttackTagNightsoul,
				ICDTag:           attacks.ICDTagMavuikaFlamestrider,
				StrikeType:       attacks.StrikeTypeBlunt,
				PoiseDMG:         bikeAttackPoiseDMG[n],
				Element:          attributes.Pyro,
				Durability:       25,
				Mult:             skillAttack[n][c.TalentSkill()],
				HitlagFactor:     0.01,
				HitlagHaltFrames: bikeAttackHitlagHaltFrame[n] * 60,
				IgnoreInfusion:   true,
				At:               at(bikeAttackOffsets[n], boxes[n]),
			}
		}
	}
	ride := flat.Fn(func(x int) {
		ai := rides[x&1][x>>1]
		ai.FlatDmg = bonus(burstNABonus, 0.6)
		s.QueueAttack(&ai, 0, 0)
		spend(1)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		if riding() {
			x := n << 1
			if c.StatusIsActive(inBurst) {
				x |= 1
			}
			c.QueueTask(ride, x, bikeAttackHitmarks[n])
			a := c.NormalAnim(bikeAttackFrames, bikeAttackHitmarks[n])
			c.AdvanceNormal()
			st.saved = c.NormalCounter
			return a
		}
		hm := attackHitmarks[n]
		for _, m := range hm {
			s.QueueAttack(&normals[n], m, m)
		}
		a := c.NormalAnim(attackFrames, hm[len(hm)-1])
		c.AdvanceNormal()
		return a
	}

	// charge on foot
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagNormalAttack,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           120.0,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.15 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.3}, 3.3)),
	}

	// charge of the bike, ChargeState of gcsim is in st
	aiSpin := flat.Info{
		ActorIndex:     c.Index,
		Abil:           "Flamestrider Charged Attack (Cyclic)",
		AttackTag:      attacks.AttackTagExtra,
		ExtraTag:       attacks.AttackTagNightsoul,
		ICDTag:         attacks.ICDTagMavuikaFlamestrider,
		StrikeType:     attacks.StrikeTypeBlunt,
		PoiseDMG:       60.0,
		Element:        attributes.Pyro,
		Durability:     25,
		Mult:           skillCharge[c.TalentSkill()],
		HitlagFactor:   0.01,
		IsDeployable:   true,
		IgnoreInfusion: true,
	}
	var aiFinal [2]flat.Info
	for i, r := range []float64{4.0, 4.5} {
		aiFinal[i] = aiSpin
		aiFinal[i].Abil = "Flamestrider Charged Attack (Final)"
		aiFinal[i].PoiseDMG = 120.0
		aiFinal[i].Mult = skillChargeFinal[c.TalentSkill()]
		aiFinal[i].HitlagHaltFrames = 0.04 * 60
		aiFinal[i].IsDeployable = false
		aiFinal[i].At = at(2, []float64{r})
	}
	soulLeft := func() int {
		n := int(math.Ceil(ns.Points() / 1.1))
		n *= 6
		n -= (s.F - st.soulSrc) % 6
		if c.StatusIsActive(inBurst) {
			n += c.StatusDuration(inBurst)
		}
		return n
	}
	windup := func() int {
		switch x := s.State(); {
		case x == action.DashState, x == action.NormalAttackState, x == action.BurstState, x == action.ChargeAttackState && st.start == s.F:
			return maxBufferedBikeChargeFrames
		case x == action.SkillState && c.StatusIsActive(recast):
			if c.StatusDuration(recast) > 45 {
				return 13
			}
			return maxBufferedBikeChargeFrames
		}
		return 0
	}
	forget := func() { st.start, st.frames, st.skipped, st.lastHit, st.src, st.nCore = 0, 0, 0, 0, 0, 0 }
	var frs []int
	meets := func(dur int) []int {
		frs = frs[:0]
		if len(met) == 0 {
			return frs
		}
		ref.caState.StartFrame, ref.caState.cAtkFrames, ref.caState.skippedWindupF = st.start, st.frames, st.skipped
		return collisions(frs, s.F, &ref.caState, dur, met[0].CollFrames, st.lastHit)
	}
	// the dendro cores she rides over; a core that lives on, as a bountiful one, is met only once unless again is set
	facing := ref.DirectionOffsetToPrimaryTarget()
	spinCore := flat.Fn(func(i int) {
		ai := aiSpin
		ai.FlatDmg = bonus(burstCABonus, 0.9)
		ai.At = &st.alone[i]
		s.QueueAttack(&ai, 0, 0)
	})
	rideOver := func(id int, body *info.Circle, dur, skipped, lastHit int) int {
		coll := [2]int{-1, -1}
		if ok, _ := ref.BikeHitboxIntersectionAngles(onGround{body: body}, coll[:], facing); !ok {
			return -1
		}
		last := -1
		ref.caState.StartFrame, ref.caState.cAtkFrames, ref.caState.skippedWindupF = st.start, st.frames, st.skipped
		frs = collisions(frs[:0], s.F, &ref.caState, dur, coll, lastHit)
		for _, f := range frs {
			i := st.nHit % len(st.alone)
			st.nHit++
			st.alone[i] = flat.OnCoreAlone(id)
			s.After(spinCore, i, f-skipped)
			last = f
		}
		return last
	}
	metCoreOf := func(id int) *metCore {
		for i := range st.nCore {
			if st.cores[i].id == id {
				return &st.cores[i]
			}
		}
		if st.nCore == len(st.cores) {
			panic("mavuika: too many dendro cores in one charged attack")
		}
		st.cores[st.nCore] = metCore{id: id}
		st.nCore++
		return &st.cores[st.nCore-1]
	}
	around := info.NewCircle(s.Player().Pos(), 8, info.DefaultDirection(), 360)
	rideCores := func(dur, skipped int, again bool) {
		s.Cores(func(id int, body *info.Circle) {
			if !around.PointInShape(body.Pos()) {
				return
			}
			m := metCoreOf(id)
			if m.last > 0 && !again {
				return
			}
			if f := rideOver(id, body, dur, skipped, m.last); f >= 0 {
				m.last += f + (st.frames - m.last)
			}
		})
	}
	s.OnCore(func() {
		if !st.hook || !st.bike && !ns.HasBlessing() {
			return
		}
		id, body := s.NewestCore()
		coll := [2]int{-1, -1}
		if ok, _ := ref.BikeHitboxIntersectionAngles(onGround{body: body}, coll[:], facing); !ok {
			return
		}
		rideOver(id, body, st.frames-(s.F-st.start), 0, 0)
		metCoreOf(id).last += s.F
	})
	unhook := flat.Fn(func(int) { st.hook = false })
	spin := flat.Fn(func(int) {
		ai := aiSpin
		ai.FlatDmg = bonus(burstCABonus, 0.9)
		s.QueueAttack(&ai, 0, 0)
	})
	hold := func(dur, skipped int, again bool) {
		last := -1
		for _, f := range meets(dur) {
			s.After(spin, 0, f-skipped)
			last = f
		}
		if last >= 0 {
			st.lastHit += last + (st.frames - st.lastHit)
		}
		rideCores(dur, skipped, again)
	}
	finish := flat.Fn(func(src int) {
		if s.Active() != c.Index || st.src != src || !st.bike {
			return
		}
		i := 0
		if c.StatusIsActive(inBurst) {
			i = 1
		}
		ai := aiFinal[i]
		ai.FlatDmg = bonus(burstCABonus, 0.9)
		s.QueueAttack(&ai, 0, 0)
		forget()
	})
	outOfSoul := flat.Fn(func(int) {
		ns.Consume(ns.Points())
		exitSoul()
	})
	final := func(fr, skipped int) flat.Anim {
		n := bikeChargeAttackMinimumDuration
		if x := st.frames + fr; x > 0 {
			n = GetCAFDelay(x % bikeChargeAttackSpinFrames)
		}
		fr += n
		hitmark := bikeChargeFinalHitmark + fr
		hold(n, skipped, false)
		c.QueueTask(finish, st.src, hitmark)
		if left := soulLeft(); left <= hitmark {
			c.QueueTask(outOfSoul, 0, left)
		}
		s.After(unhook, 0, fr)
		return flat.Anim{
			Fn:       func(next action.Action) int { return bikeChargeFinalFrames[next] + fr },
			Length:   bikeChargeFinalFrames[action.InvalidAction] + fr,
			CanQueue: bikeChargeFinalFrames[action.ActionDash] + fr,
			State:    action.ChargeAttackState,
		}
	}
	runOut := flat.Fn(func(src int) {
		if st.src == src {
			final(0, 0)
		}
	})
	removed := func(next action.AnimationState) {
		if next != action.ChargeAttackState {
			forget()
			st.hook = false
		}
	}
	c.Charge = func(p flat.Params) flat.Anim {
		if !riding() {
			s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
			return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
		}
		dur := p["hold"]
		skipped := 0
		if s.State() != action.ChargeAttackState || st.start == 0 {
			forget()
			st.start, st.hook = s.F, true
			skipped = windup()
			if skipped < 15 {
				s.StateChange(action.NormalAttackState, action.NormalAttackState)
			}
			st.skipped = skipped
		}
		st.src = s.F
		left := soulLeft()
		if p["final"] == 1 {
			return final(0, skipped)
		}
		switch {
		case dur > 0 && st.frames > 0:
			dur = min(dur, bikeChargeAttackSpinFrames, left, bikeChargeAttackMaximumDuration-st.frames)
			hold(dur, skipped, false)
		case len(met) == 0:
			dur = maxBufferedBikeChargeFrames + 2
			hold(dur, skipped, false)
		default:
			dur = min(left+skipped, bikeChargeAttackMaximumDuration-st.frames)
			if st.start == s.F {
				dur = max(bikeChargeAttackMinimumDuration, dur)
			}
			if x := meets(dur); len(x) > 0 {
				dur = x[0]
			}
			hold(dur, skipped, true)
		}
		st.frames += dur
		dur -= skipped
		if dur >= left || st.frames >= bikeChargeAttackMaximumDuration {
			return final(dur, skipped)
		}
		n := dur + GetCAFDelay(st.frames%bikeChargeAttackSpinFrames)
		c.QueueTask(runOut, st.src, dur+1)
		return flat.Anim{
			Fn: func(next action.Action) int {
				if bikeChargeFrames[next] == 0 {
					return dur
				}
				return n + bikeChargeFinalFrames[next]
			},
			Length:    n + bikeChargeFinalFrames[action.InvalidAction],
			CanQueue:  dur,
			State:     action.ChargeAttackState,
			OnRemoved: removed,
		}
	}
	c.Stam = func(a action.Action) float64 {
		switch {
		case (a == action.ActionCharge || a == action.ActionDash) && riding():
			return 0
		case a == action.ActionCharge:
			return 50
		}
		return -1
	}
	c.Blocked = func(a action.Action) bool {
		switch a {
		case action.ActionBurst:
			return st.spirit < 100
		case action.ActionCharge:

			if riding() && (s.State() != action.ChargeAttackState || st.start == 0) {
				return soulLeft() < maxBufferedBikeChargeFrames-windup()
			}
		}
		return false
	}

	// dash
	aiDash := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Flamestrider Sprint",
		AttackTag:    attacks.AttackTagNone,
		ICDTag:       attacks.ICDTagMavuikaFlamestrider,
		ExtraTag:     attacks.AttackTagNightsoul,
		StrikeType:   attacks.StrikeTypeBlunt,
		PoiseDMG:     75.0,
		Element:      attributes.Pyro,
		Durability:   25,
		Mult:         skillDash[c.TalentSkill()],
		IsDeployable: true,
		At:           at(1, []float64{1.2}),
	}
	sprint := flat.Fn(func(int) { s.QueueAttack(&aiDash, 0, 0) })
	onFoot := c.Dash
	var dashFrames [25][]int // by travel
	for i := range dashFrames {
		dashFrames[i] = frames.InitAbilSlice(24)
		for _, a := range []action.Action{action.ActionCharge, action.ActionSkill, action.ActionBurst} {
			dashFrames[i][a] = max(20, i)
		}
		dashFrames[i][action.ActionAttack] = max(18, i)
		dashFrames[i][action.ActionSwap] = i
		dashFrames[i][action.ActionJump] = i
	}
	// a jump of the bike in motion; the plunge after it is refused with all plunges of hers
	jump := c.Jump
	c.Jump = func(p flat.Params) flat.Anim {
		if riding() && s.State() == action.WalkState && !c.Lifted() {
			return flat.AbilAnim(bikeJumpFrames, bikeJumpFrames[action.ActionLowPlunge], action.JumpState)
		}
		return jump(p)
	}
	c.Dash = func(p flat.Params) flat.Anim {
		if !riding() {
			return onFoot(p)
		}
		travel, ok := p["travel"]
		if !ok {
			travel = 6
		}
		travel = max(min(travel, 24), 2)
		if x, ok := p["collision"]; ok && x == 0 {
			travel = 2
		} else {
			c.QueueTask(sprint, 0, travel)
		}
		spend(10)
		if s.State() == action.NormalAttackState {
			st.saved = c.NormalCounter
		}
		s.DashCD()
		return flat.AbilAnim(dashFrames[travel], travel, action.DashState)
	}

	// skill
	aiSkill := aiRing
	aiSkill.Abil = "The Named Moment"
	aiSkill.Mult = skill[c.TalentSkill()]
	aiSkill.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 5))
	aiSkillBike := aiSkill
	aiSkillBike.Abil = "The Named Moment (Flamestrider)"
	aiSkillBike.StrikeType = attacks.StrikeTypeBlunt
	aiSkillBike.PoiseDMG = 75
	aiSkillBike.HitlagFactor = 0.05
	aiSkillBike.At = ringAt
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.5*60, true)
		s.QueueParticle(5, attributes.Pyro, c.ParticleDelay)
	}
	recastCD := flat.Fn(func(int) { c.AddStatus(recast, skillRecastCD, false) })
	c.Skill = func(p flat.Params) flat.Anim {
		var a flat.Anim
		switch {
		case riding():
			s.QueueAttack(&aiSkillBike, skillHitmark, skillHitmark, particle)
			c.SetCDWithDelay(action.ActionSkill, 15*60, 18)
			recastCD(0)
			a = flat.AbilAnim(skillBikeRefreshFrames, skillBikeRefreshFrames[action.ActionSwap], action.SkillState)
		case p["hold"] > 0:
			s.QueueAttack(&aiSkillBike, skillHitmark, skillHitmark, particle)
			enterBike()
			c.SetCDWithDelay(action.ActionSkill, 15*60, 18)
			s.After(recastCD, 0, 24)
			a = flat.AbilAnim(skillFramesHold, skillFramesHold[action.ActionSwap], action.SkillState)
		default:
			s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
			exitBike()
			c.SetCDWithDelay(action.ActionSkill, 15*60, 18)
			a = flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
		}
		enterSoul(ns.Max)
		return a
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Sunfell Slice",
		AttackTag:    attacks.AttackTagElementalBurst,
		ExtraTag:     attacks.AttackTagNightsoul,
		StrikeType:   attacks.StrikeTypeBlunt,
		PoiseDMG:     150,
		Element:      attributes.Pyro,
		Durability:   25,
		Mult:         burst[c.TalentBurst()],
		HitlagFactor: 0.01,
		At:           at(2.5, []float64{7}),
	}
	decayRate := 1
	if cons >= 4 {
		decayRate = 0
	}
	var decay flat.Fn
	decay = func(src int) {
		if st.a4Src != src || !c.StatusIsActive(a4) || st.a4Stacks <= 0 {
			return
		}
		st.a4Stacks -= decayRate
		c.QueueTask(decay, src, 60)
	}
	soul := flat.Fn(func(int) { enterSoul(10) })
	begin := flat.Fn(func(int) { c.AddStatus(inBurst, burstDuration, true) })
	slice := flat.Fn(func(int) {
		if asc >= 4 {
			c.AddStatus(a4, a4Dur, true)
			st.a4Stacks = 20
			st.a4Src = s.F
			c.QueueTask(decay, s.F, 60)
		}
		ai := aiBurst
		ai.FlatDmg = bonus(burstQBonus, 1.2)
		s.QueueAttack(&ai, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.stacks = st.spirit
		st.spirit = 0
		enterBike()
		c.QueueTask(soul, 0, 87)
		c.QueueTask(begin, 0, burstHitmark-1)
		c.QueueTask(slice, 0, burstHitmark)
		c.SetCD(action.ActionBurst, 18*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	gain := func(v float64) {
		if cons >= 1 {
			v *= 1.25
		}
		st.spirit = min(st.spirit+v, maxFightingSpirit)
		if cons >= 1 {
			c.AddStatMod(flat.StatMod{Key: c1, Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.4})
		}
	}
	return func() {
		s.OnSwap(func(_, _ int) {
			c.DeleteStatus(inBurst)
			if riding() {
				exitBike()
			}
		})
		s.OnNightsoulConsume(func(_ int, points float64) {
			if points >= 0.0000001 {
				gain(points)
			}
		})
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal || c.StatusIsActive(spiritCD) {
				return
			}
			c.AddStatus(spiritCD, 0.1*60, true)
			gain(1.5)
		})
		if asc >= 1 {
			s.OnNightsoulBurst(func(*flat.Hit) {
				c.AddStatMod(flat.StatMod{Key: a1, Dur: 10 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.3})
			})
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: c2Atk, Dur: -1, Stat: attributes.BaseATK, Fn: func() float64 {
				if ns.HasBlessing() {
					return 200
				}
				return 0
			}})
		}
		if asc >= 4 {
			extra := 0.0
			if cons >= 4 {
				extra = 0.1
			}
			for _, x := range s.Chars {
				x.AddAttackMod(a4Buf, -1, false, func(h *flat.Hit) {
					if s.Active() != x.Index || !c.StatusIsActive(a4) {
						return
					}
					dmg := st.stacks*0.002 + extra
					dmg *= float64(st.a4Stacks) / 20.0
					h.Stats[attributes.DmgP] += dmg
				})
			}
		}
	}
}

// metCore is LastHit of a dendro core.
type metCore struct{ id, last int }

// onGround is a dendro core for BikeHitboxIntersectionAngles.
type onGround struct {
	info.Target
	body *info.Circle
}

func (g onGround) Shape() info.Shape { return g.body }
func (g onGround) Pos() info.Point   { return g.body.Pos() }

// collisions is CalculateValidCollisionFrames, F and the place for the answer apart.
func collisions(out []int, F int, st *ChargeState, dur int, coll [2]int, lastHit int) []int {
	cur := bikeChargeAttackStartupHitmark
	since := F - (st.StartFrame - st.skippedWindupF)
	if since >= cur {
		cur = since
		if n := since - lastHit; n < bikeChargeAttackICD {
			cur += bikeChargeAttackICD - n
		}
	}
	total := cur
	cur %= bikeChargeAttackSpinFrames
	from, to := coll[0], coll[1]
	for total <= dur+st.cAtkFrames {
		if from <= to {
			if cur > to {
				cur -= bikeChargeAttackSpinFrames
				total += from - cur
				cur = from
			} else if cur < from {
				total += from - cur
				cur = from
			}
		} else if cur < from && cur > to {
			total += from - cur
			cur = from
		}
		f := -1
		if from <= to && cur >= from && cur <= to || from > to && (cur >= from || cur <= to) {
			f = total - since
		}
		if F == st.StartFrame {
			f += st.skippedWindupF
		}
		if f >= 0 && f <= dur {
			out = append(out, f)
		}
		total += bikeChargeAttackICD
		cur = (cur + bikeChargeAttackICD) % bikeChargeAttackSpinFrames
	}
	return out
}
