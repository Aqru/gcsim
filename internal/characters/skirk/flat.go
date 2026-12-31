package skirk

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Skirk, newFlat, "dc136db1306f354e") }

// lastThree is RingQueue of gcsim: the three newest frames, the oldest first.
type lastThree struct {
	at [3]int
	n  int
}

func (l *lastThree) push(f int) {
	if l.n == len(l.at) {
		l.pop()
	}
	l.at[l.n] = f
	l.n++
}

func (l *lastThree) pop() int {
	f := l.at[0]
	copy(l.at[:], l.at[1:])
	l.n--
	return f
}

func (l *lastThree) since(f int) int {
	n := 0
	for _, x := range l.at[:l.n] {
		if x >= f {
			n++
		}
	}
	return n
}

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 0
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	c.FreeCharge = true
	cons, asc := c.Cons, c.Base.Ascension
	points := maxSerpentsSubtlety
	if v, ok := c.Param("start_serpents_subtlety"); ok {
		points = v
	}
	if v, ok := c.Param("start_energy"); ok {
		points = v
	}
	st := flat.Keep(s, &struct {
		points       float64 // serpent's subtlety
		src          int     // of the skill
		inSkill      bool    // the last normal attack was one of the skill
		count, voids int     // of the burst
		rifts, c6    lastThree
		pause        int
	}{points: float64(max(min(points, maxSerpentsSubtlety), 0))})
	var (
		flash    = s.Key(skillKey)
		partICD  = s.Key(particleICDKey)
		holding  = s.Key(skillAbsorbRiftAnimKey)
		bursting = s.Key(burstAbsorbRiftAnimKey)
		extinct  = s.Key(burstExtinctKey)
		extICD   = s.Key(burstICDKey)
		a1ICD    = s.Key(a1IcdKey)
		a1Pause  = s.Key(a1SSPauseKey)
		c2       = s.Key(c2Key)
		c6ICD    = s.Key(c6IcdKey)
		a4       = make([]flat.Key, len(s.Ref.Player.Chars()))
	)
	for i := range a4 {
		a4[i] = s.Key(getA4StackName(i))
	}
	stacks := func() int {
		n := 0
		for _, k := range a4 {
			if c.StatusIsActive(k) {
				n++
			}
		}
		return n
	}
	c.Numbers = map[string]func() float64{"serpents_subtlety": func() float64 { return st.points }}
	c.Fields = map[string]func() int{
		"void_rifts": func() int { return st.rifts.since(s.F - a1Dur) },
		"a4_stacks":  stacks,
		"c6_stacks":  func() int { return st.c6.since(c.TimePassed() - c6Dur) },
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("skirk %v[%v]", a, k)
			}
		}
	}
	c.Blocked = func(a action.Action) bool {
		switch a {
		case action.ActionBurst:
			return !c.StatusIsActive(flash) && st.points < 50
		case action.ActionSkill:
			return c.StatusIsActive(flash)
		}
		return false
	}
	errSkill := errors.New("skirk: cannot use skill in seven-phase flash")
	c.Invalid = func(a action.Action) error {
		if a == action.ActionSkill && c.StatusIsActive(flash) {
			return errSkill
		}
		return nil
	}
	gain := func(v float64) { st.points = min(max(st.points+v, 0), maxSerpentsSubtlety) }
	hit := func(abil string, tag attacks.AttackTag, icd attacks.ICDTag, strike attacks.StrikeType, mult float64, at info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			ICDTag:     icd,
			StrikeType: strike,
			Element:    attributes.Cryo,
			Durability: 25,
			Mult:       mult,
			At:         s.Pattern(at),
		}
	}

	// void rifts
	aiC1 := hit("Far to Fall (C1)", attacks.AttackTagExtra, attacks.ICDTagSkirkCons, attacks.StrikeTypeDefault, 5,
		combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -3}, 4, 8))
	var pause flat.Fn
	pause = func(int) {
		if st.pause--; st.pause == 0 {
			c.DeleteStatus(a1Pause)
			return
		}
		s.After(pause, 0, 0.15*60)
	}
	onAbsorb := func(n int) {
		if n <= 0 {
			return
		}
		gain(float64(n) * 8.0)
		c.AddStatus(a1Pause, -1, false)
		if st.pause == 0 {
			s.After(pause, 0, 0.15*60)
		}
		st.pause = min(st.pause+n*2, 6)
		for range n {
			if cons >= 1 {
				s.QueueAttack(&aiC1, 3, 3)
			}
			if cons >= 6 {
				st.c6.push(c.TimePassed())
			}
		}
	}
	absorb := func() int {
		n := st.rifts.since(s.F - a1Dur)
		st.rifts.n = 0
		onAbsorb(n)
		return n
	}
	onCharge := func(*flat.Hit) { absorb() }
	rift := func(*flat.Hit) {
		if c.StatusIsActive(a1ICD) {
			return
		}
		c.AddStatus(a1ICD, 2.5*60, true)
		switch {
		case c.StatusIsActive(holding):
			onAbsorb(1)
		case c.StatusIsActive(bursting):
			onAbsorb(1)
			st.voids = min(st.voids+1, 3)
		default:
			st.rifts.push(s.F)
		}
	}

	// attack
	var normals, slashes [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			box, off := attackHitboxes[n][i], info.Point{Y: attackOffsets[n][i]}
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 2 || n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			ai := hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeSlash, mult[c.TalentAttack()], ap)
			ai.Element = attributes.Physical
			ai.HitlagFactor = attackHitlagFactor[n][i]
			ai.HitlagHaltFrames = attackHitlagHaltFrame[n][i] * 60
			normals[n] = append(normals[n], ai)
		}
		for i, mult := range skillAttack[n] {
			box := attackSkillHitboxes[n][i]
			ai := hit(fmt.Sprintf("Normal (Skill) %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeSlash, mult[c.TalentSkill()],
				combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackSkillOffsets[n][i]}, box[0], box[1]))
			ai.HitlagFactor = attackSkillHitlagFactor[n][i]
			ai.HitlagHaltFrames = attackSkillHitlagHaltFrame[n][i] * 60
			ai.IgnoreInfusion = true
			slashes[n] = append(slashes[n], ai)
		}
	}
	around := combat.NewCircleHitOnTarget(s.Player(), nil, 5)
	aiSever := hit("Havoc: Sever (Normal)", attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeSlash, 1.8, around)
	var onC6 flat.CB
	if cons >= 6 {
		onC6 = func(*flat.Hit) {
			has := false
			for st.c6.n > 0 && !has {
				has = st.c6.pop()+c6Dur >= c.TimePassed()
			}
			if !has || c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, c6Icd, true)
			ai := aiSever
			ai.Mult *= a4MultAttack[stacks()]
			for i := 1; i <= 3; i++ {
				s.QueueAttack(&ai, i*3, i*3)
			}
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	slash := flat.Fn(func(x int) {
		n := x >> 1 & 7
		ai := slashes[n][x&1]
		ai.Mult *= a4MultAttack[x>>4]
		cb := onC6
		if n != 2 && n != 4 {
			cb = nil
		}
		s.QueueAttack(&ai, 0, 0, cb)
	})
	// by the attack and by whether its windup is left out
	speedUp := func(all [][]int) (r [normalHitNum][2]func(action.Action) int) { //nolint:nonamedreturns // short
		for n := range r {
			for w := range r[n] {
				r[n][w] = func(next action.Action) int { return frames.AtkSpdAdjust(all[n][next], c.AttackSpeed()) - w*windup }
			}
		}
		return r
	}
	afterNormal, afterSlash := speedUp(attackFrames), speedUp(attackSkillFrames)
	c.Attack = func(flat.Params) flat.Anim {
		n, w := c.NormalCounter, 0
		x := s.State()
		st.inSkill = c.StatusIsActive(flash)
		if n == 0 && (x == action.NormalAttackState || x == action.BurstState && !st.inSkill) {
			w = 1
		}
		fr, marks, after := attackFrames[n], attackHitmarks[n], afterNormal[n][w]
		if st.inSkill {
			fr, marks, after = attackSkillFrames[n], attackSkillHitmarks[n], afterSlash[n][w]
			k := stacks()
			for i, m := range marks {
				c.QueueTask(slash, k<<4|n<<1|i, m-w*windup)
			}
		} else {
			for i, m := range marks {
				c.QueueTask(strike, n<<1|i, m-windup)
			}
		}
		c.AdvanceNormal()
		return flat.Anim{
			Fn:       after,
			Length:   fr[action.InvalidAction] - w*windup,
			CanQueue: marks[len(marks)-1] - w*windup,
			State:    action.NormalAttackState,
		}
	}

	// charge
	var charges [2]flat.Info
	for i := range charges {
		charges[i] = hit(fmt.Sprintf("Charge %v", i), attacks.AttackTagExtra, attacks.ICDTagExtraAttack, attacks.StrikeTypeSlash, charge[i][c.TalentAttack()],
			combat.NewCircleHitOnTarget(s.Target(), nil, 2.8))
		charges[i].Element = attributes.Physical
	}
	var skillCharges [3]flat.Info
	for i := range skillCharges {
		skillCharges[i] = hit(fmt.Sprintf("Charge (Skill) %v", i), attacks.AttackTagExtra, attacks.ICDTagExtraAttack, attacks.StrikeTypeSlash, skillCharge[i][c.TalentSkill()],
			combat.NewCircleHitOnTarget(s.Player(), nil, 3.3))
		skillCharges[i].IgnoreInfusion = true
	}
	c.Charge = func(flat.Params) flat.Anim {
		if c.StatusIsActive(flash) || s.State() == action.NormalAttackState && c.NormalCounter > 0 && st.inSkill {
			for i := range skillCharges {
				s.QueueAttack(&skillCharges[i], chargeSkillHitmarks[i], chargeSkillHitmarks[i], onCharge)
			}
			return flat.AbilAnim(chargeSkillFrames, chargeSkillFrames[action.ActionDash], action.ChargeAttackState)
		}
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// dash
	usual := c.Dash
	skillDash := frames.InitAbilSlice(skillDashLength)
	skillDash[action.ActionJump] = c.DashJump()
	c.Dash = func(p flat.Params) flat.Anim {
		if !c.StatusIsActive(flash) {
			return usual(p)
		}
		s.DashCD()
		c.DashStamIn(skillDashLength)
		return flat.AbilAnim(skillDash, c.DashJump(), action.DashState)
	}

	// skill
	exit := func(src int) {
		if st.src != src {
			return
		}
		st.src = -1
		c.DeleteStatMod(c2)
		c.DeleteStatus(flash)
		c.DeleteStatus(extinct)
		c.SetCD(action.ActionSkill, 8*60)
		st.points = 0
	}
	exitTask := flat.Fn(exit)
	var reduce flat.Fn
	reduce = func(src int) {
		if st.src != src {
			return
		}
		if st.pause == 0 {
			gain(-1.4)
			if st.points == 0 && c.StatusIsActive(flash) {
				exit(src)
			}
		}
		s.After(reduce, src, 12)
	}
	enter := flat.Fn(func(int) {
		st.src = s.F
		c.AddStatus(flash, skillDur, false)
		gain(45.0)
		if cons >= 2 {
			gain(10)
		}
		s.After(reduce, s.F, 12)
		s.After(exitTask, s.F, skillDur)
	})
	held := flat.Fn(func(int) {
		gain(45.0)
		if cons >= 2 {
			gain(10)
		}
		absorb()
	})
	c.Skill = func(p flat.Params) flat.Anim {
		h := p["hold"]
		if h <= 0 {
			c.QueueTask(enter, 0, skillDelay)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
		}
		more := min(h, 184) - 1
		c.QueueTask(held, 0, skillHoldGainSS)
		c.AddStatus(holding, more, true)
		c.SetCDWithDelay(action.ActionSkill, 8*60, more+skillHoldGainSS)
		return flat.Anim{
			Fn:       func(next action.Action) int { return skillHoldFrames[next] + more },
			Length:   skillHoldFrames[action.InvalidAction] + more,
			CanQueue: skillHoldFrames[action.ActionSwap] + more,
			State:    action.SkillState,
		}
	}

	// burst
	wide := combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -5}, 14, 12)
	aiDot := hit("Havoc: Ruin (DoT)", attacks.AttackTagElementalBurst, attacks.ICDTagElementalBurst, attacks.StrikeTypeDefault, 0, wide)
	aiFinal := hit("Havoc: Ruin (Final)", attacks.AttackTagElementalBurst, attacks.ICDTagElementalBurst, attacks.StrikeTypeDefault, 0, wide)
	aiSeverQ := hit("Havoc: Sever (Burst)", attacks.AttackTagElementalBurst, attacks.ICDTagElementalBurst, attacks.StrikeTypeDefault, 0, around)
	most := 12.0
	if cons >= 2 {
		most += 10
	}
	drain := flat.Fn(func(int) { st.points = 0 })
	lvl := c.TalentBurst()
	c2Atk := func() float64 {
		if c.StatusIsActive(flash) {
			return 0.7
		}
		return 0
	}
	giveC2 := flat.Fn(func(int) {
		c.AddStatMod(flat.StatMod{Key: c2, Dur: 12.5 * 60, Stat: attributes.ATKP, Fn: c2Atk})
	})
	removed := func(action.AnimationState) { c.DeleteStatus(bursting) }
	c.Burst = func(flat.Params) flat.Anim {
		if c.StatusIsActive(flash) {
			c.AddStatus(extinct, 12.5*60, false)
			st.count = 10
			st.voids = absorb()
			c.AddStatus(bursting, burstSkillFrames[action.InvalidAction], true)
			if cons >= 2 {
				c.QueueTask(giveC2, 0, 39)
			}
			c.SetCD(action.ActionBurst, 15*60)
			a := flat.AbilAnim(burstSkillFrames, burstSkillFrames[action.ActionAttack], action.BurstState)
			a.OnRemoved = removed
			return a
		}
		bonus := max(min(st.points-50.0, most), 0)
		mult := a4MultBurst[stacks()]
		ai := aiDot
		ai.Mult = (burstDoT[lvl] + bonus*burstBonus[lvl]) * mult
		for _, m := range burstHitmarks {
			s.QueueAttack(&ai, m, m)
		}
		ai = aiFinal
		ai.Mult = (burstFinal[lvl] + bonus*burstBonus[lvl]) * mult
		s.QueueAttack(&ai, burstHitmarkFinal, burstHitmarkFinal)
		if cons >= 6 {
			ai = aiSeverQ
			ai.Mult = 7.5 * mult
			n := st.c6.since(c.TimePassed() - c6Dur)
			st.c6.n = 0
			for range n {
				s.QueueAttack(&ai, 0.2*60, 0.2*60)
			}
		}
		s.After(drain, 0, 7)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionAttack], action.BurstState)
	}

	return func() {
		s.OnSwap(func(_, _ int) {
			if c.StatusIsActive(flash) {
				exit(st.src)
			}
		})
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.ActorIndex != c.Index || h.Element != attributes.Cryo || c.StatusIsActive(partICD) {
				return
			}
			c.AddStatus(partICD, particleICD, false)
			s.QueueParticle(4, attributes.Cryo, c.ParticleDelay)
		})
		c.AddAttackMod(s.Key(burstExtinctKey+"-dmg"), -1, false, func(h *flat.Hit) {
			if st.count <= 0 || h.AttackTag != attacks.AttackTagNormal || !c.StatusIsActive(extinct) || c.StatusIsActive(extICD) {
				return
			}
			c.AddStatus(extICD, 0.1*60, true)
			if st.count--; st.count <= 0 {
				c.AddStatus(extinct, 0, false)
			}
			h.Stats[attributes.DmgP] += burstDMG[st.voids][lvl]
		})
		if asc >= 1 {
			s.OnReact(rift, flat.Freeze, flat.Superconduct, flat.StellarConduct, flat.SwirlCryo, flat.StellarSwirl, flat.CrystallizeCryo)
		}
		if asc >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				ele := s.Chars[h.ActorIndex].Base.Element
				if h.ActorIndex == c.Index || h.Element != ele || ele != attributes.Cryo && ele != attributes.Hydro {
					return
				}
				c.AddStatus(a4[h.ActorIndex], a4Dur, true)
			})
		}
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("skirk-c4"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 { return c4Atkp[stacks()] }})
		}
	}
}
