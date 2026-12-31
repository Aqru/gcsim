package neuvillette

import (
	"errors"
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Neuvillette, newFlat, "883750758b38f848") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	const maxDrops, dropLife = 12, 878
	type drop struct {
		pos  info.Point
		over int
	}
	st := flat.Keep(s, &struct {
		lastSwap         int
		start, dur       int // of the judgement
		length, lengthC6 int // of the animation up to the next tick
		gen              int // number of the charged attack
		left             [4]int
		early            bool
		a4               float64
		drops            [maxDrops]drop
		n                int
		beam             flat.Info
		burst            [2]float64
	}{})
	var (
		aligned = s.Key(skillAlignedICDKey)
		partICD = s.Key(particleICDKey)
		c4ICD   = s.Key(c4ICDKey)
		c6ICD   = s.Key(c6ICDKey)
	)
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge {
			return 0
		}
		return -1
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionCharge || k != "ticks" && k != "short" {
				flat.Refuse("neuvillette %v[%v]", a, k)
			}
		}
	}
	errEarly := errors.New("neuvillette: cannot early cancel Equitable Judgement")

	// sourcewater droplets
	player, target := s.Player(), s.Target()
	add := func(off info.Point, from, to float64) {
		pos := info.CalcRandomPointFromCenter(info.CalcOffsetPoint(player.Pos(), off, player.Direction()), from, to, s.Rand)
		n := 0
		for _, d := range st.drops[:st.n] {
			if d.over > s.F {
				st.drops[n] = d
				n++
			}
		}
		if n == maxDrops {
			copy(st.drops[:], st.drops[1:])
			n--
		}
		st.drops[n] = drop{pos, s.F + dropLife}
		st.n = n + 1
	}
	segment := combat.NewCircleHitOnTargetFanAngle(player, nil, 14, 80).Shape
	rect := combat.NewBoxHitOnTarget(player, info.Point{Y: -7}, 8, 18).Shape
	around := combat.NewCircleHitOnTarget(player, nil, 15).Shape
	near := func(d *drop) bool {
		return d.over > s.F && (rect.PointInShape(d.pos) || segment.PointInShape(d.pos))
	}
	nearC6 := func(d *drop) bool { return d.over > s.F && around.PointInShape(d.pos) }
	count := func(ok func(*drop) bool) int {
		n := 0
		for i := range st.n {
			if ok(&st.drops[i]) {
				n++
			}
		}
		return n
	}
	c.Fields = map[string]func() int{
		"droplets":    func() int { return count(near) },
		"droplets-c6": func() int { return count(nearC6) },
	}
	dropHeal := flat.Fn(func(int) { s.Heal(c.Index, c.Index, c.MaxHP()*0.16, c.Stat(attributes.Heal)) })
	consume := func(i int) {
		st.drops[i].over = 0
		c.QueueTask(dropHeal, 0, 5)
	}
	find := func() int {
		var at [maxDrops]int
		n := 0
		for i := range st.n {
			if near(&st.drops[i]) {
				at[n] = i
				n++
			}
		}
		orbs := 0
		for _, i := range s.Rand.Perm(n) {
			consume(at[i])
			orbs++
			if orbs >= 3 {
				break
			}
		}
		return orbs
	}

	// a1
	var a1 []flat.Key
	base := 0
	if asc >= 1 {
		for _, x := range []struct {
			r    flat.React
			name string
		}{
			{flat.Bloom, "neuvillette-a1-bloom"},
			{flat.LunarBloom, "neuvillette-a1-lunarbloom"},
			{flat.CrystallizeHydro, "neuvillette-a1-crystallize-hydro"},
			{flat.ElectroCharged, "neuvillette-a1-electro-charged"},
			{flat.LunarCharged, "neuvillette-a1-lunar-charged"},
			{flat.LunarCrystallize, "neuvillette-a1-lunar-crystallize"},
			{flat.Freeze, "neuvillette-a1-frozen"},
			{flat.SwirlHydro, "neuvillette-a1-swirl-hydro"},
			{flat.Vaporize, "neuvillette-a1-vaporize"},
		} {
			k := s.Key(x.name)
			a1 = append(a1, k)
			s.OnReact(func(*flat.Hit) { c.AddStatus(k, 30*60, true) }, x.r)
		}
		if cons >= 1 {
			base = 1
		}
	}
	stacks := func() int {
		n := base
		for _, k := range a1 {
			if c.StatusIsActive(k) {
				n++
			}
			if n == 3 {
				break
			}
		}
		return n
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
			At:         s.Pattern(combat.NewCircleHitOnTarget(target, nil, attackHitboxes[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		if st.early {
			s.Fail(errEarly)
			return flat.Anim{}
		}
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackFrames[n][action.ActionSwap])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiShort := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(player, nil, 3, 8)),
	}
	aiBeam := flat.Info{
		ActorIndex: c.Index,
		Abil:       chargeJudgementName,
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagExtraAttack,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewBoxHitOnTarget(player, nil, 3.5, 15)),
	}
	aiC6 := aiBeam
	aiC6.Abil = chargeJudgementName + " (C6)"
	aiC6.ICDTag = attacks.ICDTagNeuvilletteC6
	aiC6.At = s.Pattern(combat.NewCircleHitOnTarget(target, nil, 0.5))
	var beamCB []flat.CB
	if cons >= 6 {
		beamCB = []flat.CB{func(*flat.Hit) {
			if c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 2*60, true)
			ai := aiC6
			ai.FlatDmg = 0.1 * c.MaxHP() * a1Multipliers[stacks()]
			s.QueueAttack(&ai, 29, 29)
			s.QueueAttack(&ai, 29, 29)
		}}
	}
	beam := chargeJudgement[c.TalentAttack()]
	wave := func() {
		if asc >= 1 {
			st.beam.FlatDmg = beam * c.MaxHP() * a1Multipliers[stacks()]
		}
		s.QueueAttack(&st.beam, 0, 0, beamCB...)
	}
	var tick flat.Fn
	pack := func(src, n, most int, last bool) int { // most is -1 without a limit
		x := src<<24 | n<<13 | (most+1)<<1
		if last {
			x |= 1
		}
		return x
	}
	tick = func(x int) {
		src, n, most := x>>24, x>>13&0x7ff, x>>1&0xfff-1
		if st.start != src || s.F > st.start+st.dur {
			return
		}
		if x&1 != 0 {
			if s.F == st.start+st.dur {
				wave()
				s.SetSwapCD(endLag[action.ActionSwap])
			} else {
				st.length = st.lengthC6
			}
			return
		}
		wave()
		if n == most {
			st.early = true
			return
		}
		if most == -1 || n < most {
			d := getChargeJudgementHitmarkDelay(n + 1)
			next := s.F - st.start + d
			s.After(tick, pack(src, n+1, most, false), d)
			if next > st.dur {
				s.After(tick, pack(src, n+1, most, true), st.dur-st.length)
				st.length = st.dur
				st.lengthC6 = next
			} else {
				st.length = next
			}
		}
	}
	var drain, c6Check flat.Fn
	drain = func(src int) {
		if st.start != src || s.F > st.start+st.dur {
			return
		}
		if c.HPRatio() > 0.5 {
			s.Drain(c.Index, 0.08*c.MaxHP())
		}
		c.QueueTask(drain, src, 30)
	}
	c6Check = func(src int) {
		if st.start != src || s.F > st.start+st.length {
			return
		}
		if st.start+st.dur-s.F <= 60 {
			for i := range st.n {
				if nearC6(&st.drops[i]) {
					consume(i)
					st.dur += 60
					break
				}
			}
		}
		c.QueueTask(c6Check, src, 18)
	}
	judge := flat.Fn(func(x int) {
		gen, most := x>>12&3, x&0xfff-1
		left := initialLegalEvalDur - dropletLegalEvalReduction[find()]
		st.left[gen] = left
		st.beam = aiBeam
		st.beam.FlatDmg = beam * c.MaxHP()
		st.start = s.F + left
		st.dur = 173
		if cons >= 6 {
			c.QueueTask(c6Check, st.start, left)
		}
		s.SetSwapCD(math.MaxInt16)
		s.After(tick, pack(st.start, 1, most, false), left+getChargeJudgementHitmarkDelay(1))
		c.QueueTask(drain, st.start, left+40)
	})
	short := flat.Fn(func(windup int) {
		find()
		if r := 50 * s.StamPercent(action.ActionCharge); s.Stam() > r {
			s.UseStam(r)
			s.QueueAttack(&aiShort, shortChargeHitmark+windup, shortChargeHitmark+windup)
		}
	})
	removed := func(next action.AnimationState) {
		switch next {
		case action.SkillState, action.BurstState, action.DashState, action.JumpState:
			s.SetSwapCD(max(60-(s.F-st.lastSwap), 0))
		}
	}
	var long, quick [2]flat.Anim
	for i, windup := range [2]int{0, 14} {
		long[i] = flat.Anim{
			Fn:        func(next action.Action) int { return windup + 3 + st.left[st.gen] + st.length + endLag[next] },
			Length:    1200,
			CanQueue:  windup + 3 + endLag[action.ActionDash],
			State:     action.ChargeAttackState,
			OnRemoved: removed,
		}
		quick[i] = flat.Anim{
			Fn:       func(next action.Action) int { return windup + chargeFrames[next] },
			Length:   windup + chargeFrames[action.InvalidAction],
			CanQueue: windup + chargeFrames[action.ActionDash],
			State:    action.ChargeAttackState,
		}
	}
	walk := c.Walk
	c.Walk = func(p flat.Params) flat.Anim {
		if st.early {
			s.Fail(errEarly)
			return flat.Anim{}
		}
		return walk(p)
	}
	c.Charge = func(p flat.Params) flat.Anim {
		if st.early {
			s.Fail(errEarly)
			return flat.Anim{}
		}
		i, windup := 0, 0
		switch s.State() {
		case action.Idle, action.DashState, action.JumpState, action.WalkState, action.SwapState:
			i, windup = 1, 14
		}
		if p["short"] != 0 {
			c.QueueTask(short, windup, windup+3)
			return quick[i]
		}
		st.dur = 0
		st.length = getChargeJudgementHitmarkDelay(1)
		st.gen = (st.gen + 1) & 3
		st.left[st.gen] = 0
		most, ok := p["ticks"]
		if !ok {
			most = -1
		} else {
			most = min(max(most, 1), 2000)
		}
		c.QueueTask(judge, st.gen<<12|(most+1), windup+3)
		return long[i]
	}
	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		st.early = false
		return dash(p)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		st.early = false
		return jump(p)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "O Tears, I Shall Repay",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(target.Pos(), nil, 6)),
	}
	aiThorn := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Spiritbreath Thorn (" + c.Base.Key.String() + ")",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Hydro,
		Mult:               thorn[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(target.Pos(), nil, 4.5)),
	}
	far := 2
	if target.IsWithinArea(combat.NewCircleHitOnTarget(player.Pos(), nil, 5)) {
		far = 0
	} else if target.IsWithinArea(combat.NewCircleHitOnTarget(player.Pos(), nil, 10)) {
		far = 1
	}
	drops := func(*flat.Hit) {
		for j := range 3 {
			o, r := skillDropletOffsets[far][j], skillDropletRandomRanges[far][j]
			add(info.Point{X: o[0], Y: o[1]}, r[0], r[1])
		}
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, true)
			s.QueueParticle(particleCount, attributes.Hydro, c.ParticleDelay)
		}
	}
	thornHit := flat.Fn(func(int) {
		if c.StatusIsActive(aligned) {
			return
		}
		c.AddStatus(aligned, skillAlignedICD, true)
		s.QueueAttack(&aiThorn, skillHitmarks[1]-skillHitmarks[0], skillHitmarks[1]-skillHitmarks[0])
	})
	c.Skill = func(flat.Params) flat.Anim {
		st.early = false
		ai := aiSkill
		ai.FlatDmg = skill[c.TalentSkill()] * c.MaxHP()
		s.QueueAttack(&ai, skillHitmarks[0], skillHitmarks[0], drops, particle)
		c.QueueTask(thornHit, 0, skillHitmarks[0])
		c.SetCDWithDelay(action.ActionSkill, 12*60, 20)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionCharge], action.SkillState)
	}

	// burst
	aiBurst := aiSkill
	aiBurst.Abil = "O Tides, I Have Returned: Skill DMG"
	aiBurst.AttackTag = attacks.AttackTagElementalBurst
	aiBurst.ICDTag = attacks.ICDTagElementalBurst
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(player, info.Point{Y: 1}, 8))
	aiFall := aiBurst
	aiFall.Abil = "O Tides, I Have Returned: Waterfall DMG"
	reach := target.IsWithinArea(combat.NewCircleHitOnTarget(player, nil, 10))
	falls := flat.Fn(func(i int) {
		for j := range 3 - i {
			o, r := dropletPosOffsets[i][j], dropletRandomRanges[i]
			add(info.Point{X: o[0], Y: o[1]}, r[0], r[1])
		}
		if i == 0 {
			ai := aiBurst
			ai.FlatDmg = st.burst[0]
			s.QueueAttack(&ai, 0, 0)
			return
		}
		pos := info.CalcOffsetPoint(player.Pos(), info.Point{X: defaultBurstAtkPosOffsets[i-1][0], Y: defaultBurstAtkPosOffsets[i-1][1]}, player.Direction())
		if reach {
			pos = info.CalcRandomPointFromCenter(info.CalcOffsetPoint(target.Pos(), info.Point{X: burstTickTargetXOffsets[i-1]}, target.Direction()), 0, 1.5, s.Rand)
		}
		ai := aiFall
		ai.FlatDmg = st.burst[1]
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 5))
		s.QueueAttack(&ai, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.early = false
		st.burst = [2]float64{burst[c.TalentBurst()] * c.MaxHP(), burstWaterfall[c.TalentBurst()] * c.MaxHP()}
		for i, m := range burstHitmarks {
			c.QueueTask(falls, i, m)
		}
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	s.OnSwap(func(_, next int) {
		if next == c.Index {
			st.lastSwap = s.F
		}
	})
	return func() {
		if asc >= 4 {
			update := func() { st.a4 = min(max((c.HPRatio()-0.3)*0.6, 0), 0.3) }
			c.AddStatMod(flat.StatMod{Key: s.Key("neuvillette-a4"), Dur: -1, Stat: attributes.HydroP, Extra: true, Fn: func() float64 { return st.a4 }})
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount > 0 && d.Char == c.Index {
					update()
				}
			})
			s.OnHeal(func(h flat.Healed) {
				if h.Amount > 0 && math.Abs(h.Amount-h.Over) > 1e-9 && h.Target == c.Index {
					update()
				}
			})
			s.After(func(int) { update() }, 0, 1)
		}
		if cons >= 2 && asc >= 1 {
			c.AddAttackMod(s.Key("neuvillette-c2"), -1, false, func(h *flat.Hit) {
				if h.Abil == chargeJudgementName || h.Abil == aiC6.Abil {
					h.Stats[attributes.CD] += 0.14 * float64(stacks())
				}
			})
		}
		if cons >= 4 {
			s.OnHeal(func(h flat.Healed) {
				if s.Active() != c.Index || h.Target != c.Index || c.StatusIsActive(c4ICD) {
					return
				}
				c.AddStatus(c4ICD, 4*60, true)
				add(info.Point{Y: 8}, 1.3, 3)
			})
		}
	}
}
