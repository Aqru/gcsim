package chasca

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

func init() { flat.RegisterChar(keys.Chasca, newFlat, "5d1a93c38329b8ad") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 12, 5
	flat.Keep(s, &c.NormalHits)
	flat.Keep(s, &c.N0Xingqiu)
	flat.Keep(s, &c.N0Yelan)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src        int // of the nightsoul's blessing
		speed      float64
		begin, end int // of the animation, in her own time; the end is where the blessing was over
		charge     int // frames until the volley

		fire, next [6]attributes.Element // bullets of this volley and of the one after it
		pool       [info.MaxChars]attributes.Element
		left       int // in the pool
		charged    int
		aim        int
		particles  bool
		c6         bool // the volley of now is one of C6

		volley       int
		fired        [4]int // when the last volleys were
		c2, c4, last int
		order        [2 * info.MaxChars]attributes.Element
		snap         attributes.Stats
	}{})
	var (
		ns      = c.NewNightsoul()
		falling = s.Key(plungeAvailableKey)
		c6      = s.Key(c6key)
		c6ICD   = s.Key(c6IcdKey)
	)
	// her elements: of everybody, and each once
	var all, kinds []attributes.Element
	seen := map[attributes.Element]bool{}
	for _, x := range s.Ref.Player.Chars() {
		switch e := x.Base.Element; e {
		case attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro:
			if !seen[e] {
				kinds = append(kinds, e)
			}
			seen[e] = true
			all = append(all, e)
		}
	}
	c.Fields = map[string]func() int{}
	for i := range st.next {
		c.Fields[fmt.Sprintf("bullet%v", i+1)] = func() int { return int(st.next[i]) }
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "bullets" && v > 0 && v <= 6 || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			case a == action.ActionLowPlunge && k == "collision":
			default:
				flat.Refuse("chasca %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSwap && ns.Points() > 0 }
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	shell := func(abil string, tag attacks.AttackTag, icd attacks.ICDTag, group attacks.ICDGroup, ele attributes.Element, mult float64, at *flat.Pattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			ExtraTag:   attacks.AttackTagNightsoul,
			ICDTag:     icd,
			ICDGroup:   group,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    ele,
			Durability: 25,
			Mult:       mult,
			At:         at,
		}
	}

	// bullets
	fromPool := func() attributes.Element {
		if st.left == 0 {
			st.left = copy(st.pool[:], all)
		}
		i := s.Rand.Intn(st.left)
		e := st.pool[i]
		st.left--
		st.pool[i] = st.pool[st.left]
		return e
	}
	load := func() {
		st.fire = st.next
		st.left = copy(st.pool[:], all)
		b := &st.next
		*b = [6]attributes.Element{attributes.Anemo, attributes.Anemo, attributes.Anemo, attributes.Anemo, attributes.Anemo, attributes.Anemo}
		if asc >= 1 && len(kinds) > 0 {
			chance := a1ConversionChance[len(kinds)]
			if cons >= 1 {
				chance += 0.333
			}
			if s.Rand.Float64() <= chance {
				b[2] = kinds[s.Rand.Intn(len(kinds))]
				if cons >= 1 {
					b[1] = kinds[s.Rand.Intn(len(kinds))]
				}
			}
		}
		for i := 3; i < 6; i++ {
			if len(all) >= 6-i {
				b[i] = fromPool()
			}
		}
	}

	// the end of the blessing drops her from the sky: whatever she does then ends as skillCancelFrames say
	falls := func(f func(next action.Action) int, extra int) func(action.Action) int {
		return func(next action.Action) int {
			if ns.HasBlessing() {
				return f(next)
			}
			if st.end < 0 {
				st.end = c.TimePassed()
			}
			return st.end - st.begin + skillCancelFrames[next] + extra
		}
	}
	flies := func() { st.begin, st.end = c.TimePassed(), -1 }

	particle := func(*flat.Hit) {
		if !st.particles {
			st.particles = true
			s.QueueParticle(5, attributes.Anemo, c.ParticleDelay)
		}
	}
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	aiC2 := shell("Shining Shadowhunt Shell (C2)", attacks.AttackTagExtra, attacks.ICDTagNone, attacks.ICDGroupDefault, attributes.Anemo, 4, around)
	aiC4 := shell("Radiant Shadowhunt Shell (C4)", attacks.AttackTagExtra, attacks.ICDTagNone, attacks.ICDGroupDefault, attributes.Anemo, 4, around)
	var onC2 [4]flat.CB // by the volley
	if cons >= 2 {
		for i := range onC2 {
			onC2[i] = func(h *flat.Hit) {
				if st.c2 == st.fired[i] {
					return
				}
				st.c2 = st.fired[i]
				ai := aiC2
				ai.Element = h.Element
				s.QueueAttack(&ai, 0, 1)
			}
		}
	}
	var shells [16]flat.Info // by the element
	shells[attributes.Anemo] = shell("Shadowhunt Shell", attacks.AttackTagExtra, attacks.ICDTagChascaShadowhunt, attacks.ICDGroupChascaShadowhunt, attributes.Anemo, skillShadowhunt[c.TalentSkill()], nil)
	for _, e := range kinds {
		shells[e] = shell(fmt.Sprintf("Shining Shadowhunt Shell (%s)", e), attacks.AttackTagExtra, attacks.ICDTagChascaShining, attacks.ICDGroupChascaShining, e, skillShining[c.TalentSkill()], nil)
	}
	for i := range shells {
		shells[i].HitlagFactor = 0.01
	}
	lvl := c.Base.Level
	bullet := flat.Fn(func(x int) {
		e := attributes.Element(x & 15)
		ai := shells[e]
		c.Snapshot(&ai, &st.snap)
		if x>>4&1 != 0 {
			st.snap[attributes.CD] += 1.20
		}
		var cb flat.CB
		if e != attributes.Anemo {
			cb = onC2[x>>5]
		}
		s.QueueAttackWithSnap(&ai, &st.snap, lvl, 0, particle, cb)
	})
	fire := func() {
		if st.aim < 0 {
			return
		}
		s.AimRelease(c.Index)
		x := 0
		if cons >= 6 && asc >= 1 && st.c6 {
			st.c6 = false
			x = 1 << 4
		}
		st.volley = (st.volley + 1) & 3
		st.fired[st.volley] = s.F
		x |= st.volley << 5
		for i := range st.charged {
			c.QueueTask(bullet, x|int(st.fire[st.charged-1-i]), skillAimHitmarks[i])
		}
		st.charged = 0
		st.aim = -1
	}
	fireLate := flat.Fn(func(int) { fire() })
	fireNow := flat.Fn(func(src int) {
		if st.aim == src {
			fire()
		}
	})
	charge := flat.Fn(func(x int) {
		i := x & 7
		if st.aim != x>>3 {
			return
		}
		st.charged++
		if i <= 3 && st.fire[i-1] != attributes.Anemo && cons >= 6 && asc >= 1 && !c.StatusIsActive(c6ICD) {
			c.AddStatus(c6ICD, 3*60, true)
			c.AddStatus(c6, 3*60, true)
		}
	})
	afterVolley := falls(func(next action.Action) int { return st.charge + skillAimFrames[next] }, skillAimFallDelay)
	volley := func(p flat.Params) flat.Anim {
		n, ok := p["bullets"]
		if !ok || c.StatusIsActive(c6) {
			n = 6
		}
		load()
		st.aim = s.F
		if cons >= 6 && asc >= 1 && c.StatusIsActive(c6) {
			st.c6 = true
			c.DeleteStatus(c6)
		}
		windup := 11
		switch s.State() {
		case action.NormalAttackState, action.AimState, action.SkillState, action.BurstState:
			windup = 0
		}
		times := cumuSkillAimLoadFrames
		if cons >= 6 {
			times = cumuSkillAimLoadFramesC6
			if st.c6 {
				times = cumuSkillAimLoadFramesC6Instant
			}
		}
		st.charged = 0
		for i := 1; i <= n; i++ {
			c.QueueTask(charge, s.F<<3|i, times[i-1]+windup)
		}
		st.charge = times[n-1] + windup
		c.QueueTask(fireNow, s.F, st.charge)
		flies()
		return flat.Anim{
			Fn:       afterVolley,
			Length:   st.charge + skillAimFrames[action.InvalidAction] + skillCancelFrames[action.InvalidAction],
			CanQueue: 1,
			State:    action.AimState,
		}
	}

	// nightsoul
	exit := func() {
		if !ns.HasBlessing() {
			return
		}
		switch s.State() {
		case action.AimState:
			c.QueueTask(fireLate, 0, skillAimChargeDelay)
		case action.Idle:
			s.SetSwapCD(37)
		}
		ns.ExitBlessing()
		ns.Clear()
		st.src = -1
		c.SetCD(action.ActionSkill, 6.5*60)
		c.NormalHits = normalHitNum
		c.NormalCounter = 0
		c.N0Xingqiu, c.N0Yelan = 12, 5
		c.AddStatus(falling, 26, true)
	}
	spend := func(v float64) {
		ns.Consume(v)
		if ns.Points() < 0.001 {
			exit()
		}
	}
	var drain flat.Fn
	drain = func(src int) {
		if st.src == src {
			spend(0.8)
			s.After(drain, src, 6)
		}
	}

	// attack
	arrow := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	var afterNormal [normalHitNum][2]func(action.Action) int // with the windup and without
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         arrow,
		}
		for w, windup := range [...]int{5, 0} {
			afterNormal[n][w] = func(next action.Action) int { return frames.AtkSpdAdjust(attackFrames[n][next], st.speed) + windup }
		}
	}
	aiTap := shell("Normal 0", attacks.AttackTagNormal, attacks.ICDTagChascaTap, attacks.ICDGroupDefault, attributes.Anemo, attack[0][c.TalentAttack()],
		s.Pattern(combat.NewCircleHitFanAngle(s.Player(), s.Target(), info.Point{Y: -3.0}, 8.0, 120)))
	tap := flat.Fn(func(int) {
		if ns.HasBlessing() {
			s.QueueAttack(&aiTap, 0, 0)
		}
	})
	afterTap := falls(func(next action.Action) int { return frames.AtkSpdAdjust(attackSkillTapFrames[next], c.AttackSpeed()) }, 0)
	c.Attack = func(p flat.Params) flat.Anim {
		before := s.State()
		if ns.HasBlessing() {
			windup := 7
			if before == action.NormalAttackState {
				windup = 0
			}
			c.QueueTask(tap, 0, windup+attackSkillTapHitmark)
			c.AdvanceNormal()
			flies()
			return flat.Anim{Fn: afterTap, Length: attackSkillTapFrames[action.InvalidAction], CanQueue: 1, State: action.NormalAttackState}
		}
		n, w, windup := c.NormalCounter, 0, 5
		if before == action.NormalAttackState || before == action.AimState {
			w, windup = 1, 0
		}
		marks := attackHitmarks[n]
		for i := range marks { // as in gcsim: the number of the arrow, not its hitmark
			s.QueueAttack(&normals[n], windup+i, windup+i+travelOf(p))
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1]+windup)
		st.speed = a.AtkSpd
		a.Fn = afterNormal[n][w]
		a.Length += windup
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
		Element:              attributes.Anemo,
		Durability:           25,
		Mult:                 fullAim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   arrow,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			return volley(p)
		}
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travelOf(p))
		return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
	}

	// dash, jump
	onFoot := c.Dash
	var dashFrames []int // always the same
	afterDash := falls(func(next action.Action) int { return dashFrames[next] }, 0)
	c.Dash = func(p flat.Params) flat.Anim {
		if !ns.HasBlessing() {
			return onFoot(p)
		}
		spend(13.3)
		a := onFoot(p)
		dashFrames = a.Frames
		a.Fn = afterDash
		a.CanQueue = 1
		flies()
		return a
	}
	jump := c.Jump
	errJump := errors.New("chasca jump in nightsoul blessing not implemented")
	c.Jump = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			s.Fail(errJump)
			return flat.Anim{}
		}
		return jump(p)
	}

	// plunge
	aiPlunge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Low Plunge Attack",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       lowPlunge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	aiFall := aiPlunge
	aiFall.Abil = "Plunge Collision"
	aiFall.Durability = 0
	aiFall.Mult = plunge[c.TalentAttack()]
	aiFall.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1.5))
	errPlunge := errors.New("only plunge after skill ends")
	c.Flies = true // no plunge under the burst of Xianyun either
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if !c.StatusIsActive(falling) {
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		c.DeleteStatus(falling)
		if p["collision"] > 0 {
			s.QueueAttack(&aiFall, collisionHitmark, collisionHitmark)
		}
		s.QueueAttack(&aiPlunge, lowPlungeHitmark, lowPlungeHitmark)
		return flat.AbilAnim(lowPlungeFrames, lowPlungeHitmark, action.PlungeAttackState)
	}

	// skill
	aiSkill := shell("Spirit Reins, Shadow Hunt", attacks.AttackTagElementalArt, attacks.ICDTagNone, attacks.ICDGroupDefault, attributes.Anemo, skillResonance[c.TalentSkill()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5.5)))
	afterSkill := falls(func(next action.Action) int { return skillFrames[next] }, 0)
	c.Skill = func(flat.Params) flat.Anim {
		if ns.HasBlessing() {
			exit()
			return flat.AbilAnim(skillCancelFrames, skillCancelFrames[action.ActionLowPlunge], action.SkillState)
		}
		s.QueueAttack(&aiSkill, skillHitmarks, skillHitmarks)
		ns.Enter(80, -1)
		st.src = s.F
		s.After(drain, s.F, 6)
		c.NormalHits = 1
		c.NormalCounter = 0
		c.N0Xingqiu, c.N0Yelan = 5, 0
		st.particles, st.c6 = false, false
		flies()
		a := flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
		a.Fn = afterSkill
		return a
	}

	// burst
	aiBurst := shell("Galesplitting Soulseeker Shell", attacks.AttackTagElementalBurst, attacks.ICDTagNone, attacks.ICDGroupDefault, attributes.Anemo, burstGalesplitting[c.TalentBurst()],
		s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.0)))
	var seekers [16]flat.Info // by the element
	seekers[attributes.Anemo] = shell("Soulseeker Shell", attacks.AttackTagElementalBurst, attacks.ICDTagChascaBurst, attacks.ICDGroupChascaBurst, attributes.Anemo, burstSoulseeker[c.TalentBurst()], nil)
	for _, e := range kinds {
		seekers[e] = shell(fmt.Sprintf("Radiant Soulseeker Shell (%s)", e), attacks.AttackTagElementalBurst, attacks.ICDTagChascaBurst, attacks.ICDGroupChascaBurst, e, burstRadiant[c.TalentBurst()], nil)
	}
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(h *flat.Hit) { // the volleys of two bursts never meet
			c.AddEnergy(1.5)
			if st.c4 == st.last {
				return
			}
			st.c4 = st.last
			ai := aiC4
			ai.Element = h.Element
			s.QueueAttack(&ai, 0, 1)
		}
	}
	swap := func(i, j int) { st.order[i], st.order[j] = st.order[j], st.order[i] }
	fall := flat.Fn(func(int) {
		if !ns.HasBlessing() {
			c.AddStatus(falling, 26, true)
		}
	})
	afterBurst := falls(func(next action.Action) int { return burstFramesNS[next] }, 0)
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		n := copy(st.order[:], all)
		n += copy(st.order[n:], all)
		s.Rand.Shuffle(n, swap)
		st.last = s.F
		for i, m := range burstSecondaryHitmark {
			if i < n {
				s.QueueAttack(&seekers[st.order[i]], m, m, onC4)
			} else {
				s.QueueAttack(&seekers[attributes.Anemo], m, m)
			}
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(3)
		c.QueueTask(fall, 0, burstNSFall)
		if ns.HasBlessing() {
			flies()
			a := flat.AbilAnim(burstFramesNS, burstNSFall, action.BurstState)
			a.Fn = afterBurst
			return a
		}
		return flat.AbilAnim(burstFramesGrounded, burstFramesGrounded[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnStart(load)
		if asc >= 1 {
			n := len(kinds)
			if cons >= 2 {
				n++
			}
			c.AddAttackMod(s.Key("chasca-a1"), -1, false, func(h *flat.Hit) {
				if h.ICDTag == attacks.ICDTagChascaShining {
					h.Stats[attributes.DmgP] += a1DMGBuff[n]
				}
			})
		}
		if asc >= 4 {
			var shots [16]flat.Info
			shots[attributes.Anemo] = shell("Burning Shadowhunt Shell", attacks.AttackTagExtra, attacks.ICDTagNone, attacks.ICDGroupDefault, attributes.Anemo, 1.5*skillShadowhunt[c.TalentSkill()], nil)
			for _, e := range kinds {
				shots[e] = shell(fmt.Sprintf("Burning Shadowhunt Shell (%s)", e), attacks.AttackTagExtra, attacks.ICDTagNone, attacks.ICDGroupDefault, e, 1.5*skillShining[c.TalentSkill()], nil)
			}
			for i := range shots {
				shots[i].IsDeployable = true
			}
			s.OnNightsoulBurst(func(*flat.Hit) {
				e := attributes.Anemo
				if len(kinds) > 0 {
					e = kinds[s.Rand.Intn(len(kinds))]
				}
				s.QueueAttack(&shots[e], 0, 60)
			})
		}
	}
}
