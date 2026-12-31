package klee

import (
	"fmt"
	"slices"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Klee, newFlat, "f9fbab7921677fe6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.SetNumCharges(action.ActionSkill, 2)
	cons, asc := c.Cons, c.Base.Ascension
	const casts = 4 // of the skill and of the burst that may overlap
	st := flat.Keep(s, &struct {
		c1Chance         float64
		sparks, burstSrc int
		n, travel        int // of the normal attack
		thrown, extra    bool
		bounce, mine     int // of the skill
		mineDelay        int
		snap             attributes.Stats
		ai               flat.Info
		skills, bursts   int
		particles        [casts]bool
		bounces          attributes.Stats
		waves            [casts]attributes.Stats
	}{})
	var (
		hexa   = c.Ref.IsHexerei
		hex    = hexa && s.Ref.Player.GetHexereiCount() >= 2
		status = s.PublicStatus(burstKey)
		spark  = s.Key(a1SparkKey)
		a1ICD  = s.Key(a1IcdKey)
		a4ICD  = s.Key(a4ICDKey)
		c1Atk  = s.Key(c1AtkKey)
		c2     = s.Key("kleec2")
		c6     = s.Key("klee-c6")
		badges [3]flat.Key
	)
	for i, k := range badgeKeys {
		badges[i] = s.Key(k)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && (a == action.ActionAttack || a == action.ActionCharge) && v >= 0:
			case a != action.ActionSkill:
				flat.Refuse("klee %v[%v]", a, k)
			case k == "bounce" && v >= 0 && v <= len(bounceHitmarks), k == "mine" && v >= 0 && v <= 8, k == "mine_delay" && v >= 33, k == "release":
			default:
				flat.Refuse("klee skill[%v=%v]", k, v)
			}
		}
	}
	param := func(p flat.Params, name string, or int) int {
		if v, ok := p[name]; ok {
			return v
		}
		return or
	}
	bursting := func() bool { return s.StatusDuration(status) > 0 }
	c.KeepsNormals = func() bool { return hex && bursting() }
	resetNormals := func() {
		if !c.KeepsNormals() {
			c.NormalCounter = 0
		}
	}

	// sparks
	addSpark := func() {
		if !c.StatusIsActive(spark) {
			st.sparks = 0
		}
		most := 1
		if hexa {
			most = 3
		} else if st.sparks == most {
			return
		}
		st.sparks = min(st.sparks+1, most)
		c.AddStatus(spark, a1SparkDuration, true)
	}
	castSpark := func() {
		if asc >= 1 && hexa {
			addSpark()
		}
	}
	spend := func() {
		if cons >= 6 && hex && s.Rand.Float64() < 0.5 {
			return
		}
		st.sparks--
		if st.sparks <= 0 {
			c.DeleteStatus(spark)
		}
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && c.StatusIsActive(spark) {
			return 0
		}
		return -1
	}
	var onSpark, onStrike, onNormal, onSkill, onBurst, onBounce, onMine flat.CB
	if asc >= 1 {
		onSpark = func(*flat.Hit) {
			if c.StatusIsActive(a1ICD) || s.Rand.Float64() < 0.5 {
				return
			}
			c.AddStatus(a1ICD, 60*5, true)
			addSpark()
		}
	}
	if asc >= 4 {
		onStrike = func(h *flat.Hit) {
			if !h.Crit || c.StatusIsActive(a4ICD) {
				return
			}
			c.AddStatus(a4ICD, 0.6*60, true)
			for _, x := range s.Chars {
				x.AddEnergy(2)
			}
		}
	}
	if hex {
		badge := func(k flat.Key) flat.CB { return func(*flat.Hit) { c.AddStatus(k, badgeDuration, true) } }
		onNormal, onSkill, onBurst = badge(badges[0]), badge(badges[1]), badge(badges[2])
	}
	if cons >= 2 {
		onMine = func(*flat.Hit) { s.AddDefMod(c2, 10*60, -0.233) }
		if hexa {
			onBounce = onMine
		}
	}
	// strengthen makes a charged attack one that uses a spark
	strengthen := func() {
		st.snap[attributes.DmgP] += .50
		n := 0
		for _, k := range badges {
			if c.StatusIsActive(k) {
				n++
			}
		}
		st.ai.Mult *= badgeMult[n]
	}

	// c1
	aiC1 := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Sparks'n'Splash (C1)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               1.2 * burst[c.TalentBurst()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5)),
	}
	c1 := func(delay int) {
		if cons < 1 {
			return
		}
		if s.Rand.Float64() > st.c1Chance {
			st.c1Chance += 0.08
			return
		}
		st.c1Chance = 0.1
		if hexa {
			c.AddStatMod(flat.StatMod{Key: c1Atk, Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.6})
		}
		s.QueueAttack(&aiC1, 0, delay, onBurst)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals, strikes [normalHitNum]flat.Info
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   180,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3)),
	}
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagKleeFireDamage,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   attackPoiseDMG[n],
			Element:    attributes.Pyro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
		strikes[n] = aiCharge
		strikes[n].Abil = fmt.Sprintf("Boom-Boom Strike (Normal %v)", n)
	}
	throw := func() {
		if st.thrown {
			return
		}
		s.QueueAttack(&normals[st.n], 0, st.travel, onSpark, onNormal)
		if st.extra {
			st.ai = strikes[st.n]
			c.Snapshot(&st.ai, &st.snap)
			strengthen()
			s.QueueAttackWithSnap(&st.ai, &st.snap, c.Base.Level, st.travel, onStrike)
		}
		c1(st.travel)
		st.thrown = true
	}
	// the bomb is thrown even if one of these comes before its time
	early := func(next action.AnimationState) {
		switch next {
		case action.SkillState, action.BurstState, action.DashState, action.JumpState:
			throw()
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		st.n, st.travel, st.thrown = n, param(p, "travel", 10), false
		st.extra = hex && bursting() && c.StatusIsActive(spark) && (n == normalHitNum-1 || cons >= 6 && s.Rand.Float64() < 0.4)
		if st.extra {
			spend()
		}
		fr, m := attackFrames, attackHitmarks[n]
		switch s.State() {
		case action.DashState, action.SkillState, action.BurstState:
			fr, m = attackFramesWithLag, attackHitmarksWithLag[n]
		}
		a := c.NormalAnim(fr, slices.Min(fr[n]))
		a.OnRemoved, a.Queued, a.QueuedAt = early, throw, m
		c.AdvanceNormal()
		return a
	}

	// charge
	strike := flat.Fn(func(travel int) {
		st.ai = aiCharge
		c.Snapshot(&st.ai, &st.snap)
		if c.StatusIsActive(spark) {
			strengthen()
			spend()
		}
		s.QueueAttackWithSnap(&st.ai, &st.snap, c.Base.Level, chargeHitmark-chargeSnapshot+travel, onStrike)
	})
	const windup = 14
	shorter := func(next action.Action) int { return chargeFrames[next] - windup }
	c.Charge = func(p flat.Params) flat.Anim {
		travel, less := param(p, "travel", 10), 0
		switch s.State() {
		case action.NormalAttackState:
			if c.NormalCounter == 1 || c.NormalCounter == 2 {
				less = windup
			}
		case action.SkillState:
			less = windup
		}
		s.After(strike, travel, chargeSnapshot-less)
		c1(chargeHitmark - less + travel)
		a := flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump]-less, action.ChargeAttackState)
		if less > 0 {
			a.Frames, a.Fn = nil, shorter
			a.Length -= less
		}
		return a
	}

	// skill
	aiBounce := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Jumpy Dumpty (Bounce)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagKleeFireDamage,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   40,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       jumpy[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 4)),
	}
	aiThird := aiBounce
	aiThird.Durability = 50
	aiMine := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Jumpy Dumpty (Mine)",
		AttackTag:          attacks.AttackTagElementalArt,
		ICDTag:             attacks.ICDTagKleeFireDamage,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         25,
		Mult:               mine[c.TalentSkill()],
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 2)),
	}
	var particle [casts]flat.CB
	for i := range particle {
		particle[i] = func(*flat.Hit) {
			if st.particles[i] {
				return
			}
			st.particles[i] = true
			s.QueueParticle(4, attributes.Pyro, c.ParticleDelay)
		}
	}
	const release = 33
	jump := func() {
		i := st.skills % casts
		st.skills++
		st.particles[i] = false
		for k := range st.bounce {
			ai := &aiBounce
			if k == 2 {
				ai = &aiThird
			}
			s.QueueAttackWithSnap(ai, &st.bounces, c.Base.Level, bounceHitmarks[k]-release, onSpark, particle[i], onSkill, onBounce)
		}
		for range st.mine {
			s.QueueAttackWithSnap(&aiMine, &st.bounces, c.Base.Level, st.mineDelay-release, onSpark, onSkill, onMine)
		}
		c1(bounceHitmarks[0] - release)
		c.SetCD(action.ActionSkill, 1200)
	}
	first := [2]int{slices.Min(skillCanceledFrames), slices.Min(skillFrames)}
	c.Skill = func(p flat.Params) flat.Anim {
		st.bounce, st.mine, st.mineDelay = param(p, "bounce", 1), param(p, "mine", 2), param(p, "mine_delay", 240)
		st.ai = aiBounce
		c.Snapshot(&st.ai, &st.bounces)
		a := flat.AbilAnim(skillFrames, first[1], action.SkillState)
		if param(p, "release", 1) == 0 {
			a = flat.AbilAnim(skillCanceledFrames, first[0], action.SkillState)
		} else {
			castSpark()
		}
		a.Queued, a.QueuedAt = jump, release
		return a
	}

	// burst
	aiBurst := aiC1
	aiBurst.Abil = "Sparks'n'Splash"
	aiBurst.Mult = burst[c.TalentBurst()]
	aiBurst.NoImpulse = true
	aiC4 := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Sparkly Explosion (C4)",
		AttackTag:          attacks.AttackTagNone,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Pyro,
		Durability:         50,
		Mult:               5.55,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	c4 := func(onField bool) {
		if cons < 4 {
			return
		}
		st.ai = aiC4
		c.Snapshot(&st.ai, &st.snap)
		if onField {
			st.snap[attributes.DmgP] += 1
		}
		s.QueueAttackWithSnap(&st.ai, &st.snap, c.Base.Level, 0)
	}
	look := flat.Fn(func(i int) {
		st.ai = aiBurst
		c.Snapshot(&st.ai, &st.waves[i])
	})
	wave := flat.Fn(func(i int) {
		if !bursting() {
			return
		}
		spit := func(delay int) { s.QueueAttackWithSnap(&aiBurst, &st.waves[i], c.Base.Level, delay, onBurst) }
		spit(0)
		spit(12)
		if s.Rand.Float64() < 0.3 {
			spit(12)
		}
		spit(24)
		if s.Rand.Float64() < 0.5 {
			spit(24)
		}
	})
	over := flat.Fn(func(src int) {
		if st.burstSrc != src {
			return
		}
		if s.State() != action.NormalAttackState {
			resetNormals()
		}
		if hexa {
			c4(true)
		}
	})
	charging := flat.Fn(func(int) {
		if !bursting() {
			return
		}
		for _, x := range s.Chars {
			if x != c {
				x.AddEnergy(3)
			}
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.NormalCounter = 0
		castSpark()
		s.StatusAdd(status, burstDuration)
		i := st.bursts % casts
		st.bursts++
		s.After(look, i, 100)
		for _, start := range waveHitmarks {
			s.After(wave, i, start)
		}
		st.burstSrc = s.F
		s.After(over, s.F, burstDuration)
		if cons >= 6 {
			for i := burstStart + 180; i < burstStart+600; i += 180 {
				s.After(charging, 0, i)
			}
			for _, x := range s.Chars {
				v := .1
				if x == c && hexa {
					v = .5
				}
				x.AddStatMod(flat.StatMod{Key: c6, Dur: 1500, Hitlag: true, Stat: attributes.PyroP, Val: v})
			}
		}
		c1(waveHitmarks[0])
		c.SetCDWithDelay(action.ActionBurst, 15*60, 9)
		c.ConsumeEnergy(12)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			if !bursting() {
				return
			}
			s.StatusDelete(status)
			resetNormals()
			st.burstSrc = -1
			c4(false)
		})
	}
}
