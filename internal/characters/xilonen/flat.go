package xilonen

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

func init() { flat.RegisterChar(keys.Xilonen, newFlat, "c518abec89afd6bd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	flat.Keep(s, &c.NormalHits) // one more on her skates
	c.N0Xingqiu, c.N0Yelan = 12, 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src, sample, c2 int // frames of the tasks that count
		stam            int
		c4              [info.MaxChars]int
	}{})
	var (
		ns       = c.NewNightsoul()
		recastCD = s.Key(skilRecastCD)
		partICD  = s.Key(particleICDKey)
		samplerK = s.Key(activeSamplerKey)
		a1ICD    = s.Key(a1IcdKey)
		a4ICD    = s.Key(a4IcdKey)
		c2K      = s.Key(c2key)
		c2Buff   = s.Key(c2BuffKey)
		c4K      = s.Key(c4key)
		c6K      = s.Key(c6key)
		c6ICD    = s.Key(c6IcdKey)
		a4Mod    = flat.StatMod{Key: s.Key(a4Key), Dur: 15 * 60, Hitlag: true, Stat: attributes.DEFP, Val: 0.20}
	)
	ns.Max = 90
	ns.Extend = []action.AnimationState{action.NormalAttackState, action.PlungeAttackState}
	long, cheap := 1.0, 1.0
	if cons >= 1 {
		long, cheap = 1.0+0.45, 1.0-0.3
	}
	c.Fields = map[string]func() int{"nightsoul.state": func() int {
		if ns.HasBlessing() {
			return 1
		}
		return 0
	}}
	c.Numbers = map[string]func() float64{"nightsoul.points": ns.Points}
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 && a != action.ActionWalk {
			flat.Refuse("xilonen %v%v", a, p)
		}
	}
	skating := func() bool { return ns.Points() >= 0.001 || c.AttackModIsActive(c6K) }
	c.Stam = func(action.Action) float64 {
		if skating() {
			return 0
		}
		return -1
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(recastCD) }
	errCharge := errors.New("xilonen cannot charge in nightsoul blessing")
	c.Invalid = func(next action.Action) error {
		if next == action.ActionCharge && skating() {
			return errCharge
		}
		return nil
	}

	// the samplers of the elements of the others, geo for the rest
	converted := 0
	type sampler struct {
		ele attributes.Element
		key flat.Key
	}
	geo := sampler{attributes.Geo, s.Key(fmt.Sprintf("%v-%v", samplerShredKey, attributes.Geo.String()))}
	var samplers []sampler // without geo from C2 on: it is always there
	hasGeo := len(s.Chars) < 4
	seen := map[attributes.Element]bool{}
	for _, x := range s.Chars {
		if x == c {
			continue
		}
		switch e := x.Base.Element; e {
		case attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro:
			converted++
			if !seen[e] {
				seen[e] = true
				samplers = append(samplers, sampler{e, s.Key(fmt.Sprintf("%v-%v", samplerShredKey, e.String()))})
			}
		default:
			hasGeo = true
		}
	}
	if hasGeo && cons < 2 {
		samplers = append(samplers, geo)
	}
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10), nil) != nil
	shred := func(x sampler) {
		if near {
			s.AddResistMod(x.key, 60, x.ele, -skillShred[c.TalentSkill()])
		}
	}
	var geoSampler, sample flat.Fn
	geoSampler = func(src int) {
		if converted >= 3 {
			return
		}
		if cons < 2 && (st.src != src || !ns.HasBlessing() || c.StatusIsActive(samplerK)) {
			return
		}
		shred(geo)
		c.QueueTask(geoSampler, src, samplerInterval)
	}
	sample = func(src int) {
		if st.sample != src || !c.StatusIsActive(samplerK) {
			return
		}
		for _, x := range samplers {
			shred(x)
		}
		s.ActiveChar().QueueTask(sample, src, samplerInterval)
	}

	// nightsoul's blessing
	exit := func() {
		if !ns.HasBlessing() {
			return
		}
		ns.ExitBlessing()
		ns.Clear()
		st.src = -1
		c.SetCD(action.ActionSkill, 7*60)
		c.NormalHits = normalHitNum
		c.NormalCounter = 0
		s.ResumeStam(st.stam)
		c.DeleteAttackMod(c6K)
	}
	ns.Exit = exit
	spend := func(x float64) {
		if c.AttackModIsActive(c6K) {
			return
		}
		ns.Consume(x * cheap)
		switch s.State() {
		case action.NormalAttackState, action.PlungeAttackState:
			return
		}
		if ns.Points() < 0.001 {
			exit()
		}
	}
	var wane flat.Fn
	wane = func(src int) {
		if st.src == src {
			spend(0.5)
			c.QueueTask(wane, src, 6)
		}
	}
	removed := func(action.AnimationState) {
		if !skating() {
			exit()
		}
	}

	// ascensions 1 and 4 with constellation 2: what happens with all the points
	boost := map[attributes.Element]flat.StatMod{
		attributes.Pyro:  {Key: c2Buff, Dur: 60, Hitlag: true, Stat: attributes.ATKP, Val: c2Buffs[attributes.Pyro][attributes.ATKP]},
		attributes.Hydro: {Key: c2Buff, Dur: 60, Hitlag: true, Stat: attributes.HPP, Val: c2Buffs[attributes.Hydro][attributes.HPP]},
		attributes.Cryo:  {Key: c2Buff, Dur: 60, Hitlag: true, Stat: attributes.CD, Val: c2Buffs[attributes.Cryo][attributes.CD]},
	}
	var boosts [info.MaxChars]flat.StatMod
	for i, x := range s.Chars {
		boosts[i] = boost[x.Base.Element]
	}
	var give flat.Fn
	give = func(x int) { // the frame of the start and the character
		if st.c2 != x>>3 || !c.StatusIsActive(c2K) {
			return
		}
		s.Chars[x&7].AddStatMod(boosts[x&7])
		c.QueueTask(give, x, c2Interval)
	}
	full := func(h *flat.Hit) {
		if asc >= 4 && !c.StatusIsActive(a4ICD) {
			c.AddStatus(a4ICD, 14*60, true)
			s.NightsoulBurst(h)
		}
		ns.Consume(ns.Points())
		c.AddStatus(samplerK, 15*60, false)
		if cons >= 2 {
			c.AddStatus(c2K, 15*60, true)
		}
		st.sample = s.F
		sample(s.F)
		if cons < 2 {
			return
		}
		st.c2 = s.F
		for i, x := range s.Chars {
			switch x.Base.Element {
			case attributes.Pyro, attributes.Hydro, attributes.Cryo:
				c.QueueTask(give, s.F<<3|i, c2Interval)
			case attributes.Electro:
				x.AddEnergy(25)
				x.ReduceCD(action.ActionBurst, 6*60)
			}
		}
	}
	var onRoller flat.CB
	if asc >= 1 && converted >= 2 {
		onRoller = func(h *flat.Hit) {
			if ns.Points() < 0.001 || c.StatusIsActive(a1ICD) {
				return
			}
			c.AddStatus(a1ICD, 0.1*60, true)
			ns.Generate(35)
			if ns.Points() >= ns.Max {
				full(h)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagHaltFrames:   attackHitlagHaltFrames[n] * 60,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i], attackFanAngles[n][i])),
			})
		}
	}
	var rollers [rollerHitNum]flat.Info
	for n := range rollers {
		off, box := info.Point{Y: rollerOffsets[n]}, rollerHitboxes[n]
		ap := combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		if n == 0 || n == 3 {
			ap = combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], box[1])
		}
		rollers[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Blade Roller %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ExtraTag:           attacks.AttackTagNightsoul,
			ICDTag:             attacks.ICDTagXilonenSkate,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           rollerPoiseDMG[n],
			Element:            attributes.Geo,
			Durability:         25,
			Mult:               attackE[n][c.TalentAttack()],
			HitlagHaltFrames:   rollerHitlagHaltFrames[n] * 60,
			HitlagFactor:       0.01,
			CanBeDefenseHalted: n == 0,
			UseDef:             true,
			IgnoreInfusion:     true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) (a flat.Anim) {
		if skating() {
			n := c.NormalCounter
			s.QueueAttack(&rollers[n], rollerHitmarks[n], rollerHitmarks[n], onRoller)
			a = c.NormalAnim(rollerFrames, rollerHitmarks[n])
			a.OnRemoved = removed
		} else {
			exit() // it may still be there
			n := c.NormalCounter
			for i, h := range attackHitmarks[n] {
				s.QueueAttack(&normals[n][i], h, h)
			}
			a = c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		}
		c.AdvanceNormal()
		return a
	}
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNormalAttack,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   120.0,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       ca[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1.8}, 2, 4.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}
	// the plunge under the burst of Xianyun
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
		Edit:    func(ai *flat.Info) { ai.UseDef = true },
	})
	_, highE := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: skillHighPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: skillHighPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: skillCollisionHitmark,
		TouchY:  1,
		Edit: func(ai *flat.Info) {
			ai.UseDef = true
			ai.Element, ai.IgnoreInfusion, ai.ExtraTag = attributes.Geo, true, attacks.AttackTagNightsoul
		},
		Change: func(*flat.Info) flat.CB { return onRoller },
	})
	landed := flat.Fn(func(int) { removed(action.Idle) })
	errLow := errors.New("xilonen cannot low_plunge while in nightsoul blessing")
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if skating() {
			s.Fail(errLow)
			return flat.Anim{}
		}
		a := low(p)
		s.After(landed, 0, lowPlungeHitmark)
		return a
	}
	c.HighPlunge = func(p flat.Params) flat.Anim {
		f := high
		if skating() {
			f = highE
		}
		a := f(p)
		s.After(landed, 0, highPlungeHitmark)
		return a
	}

	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		if skating() {
			spend(5)
		}
		return dash(p)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		if s.State() == action.DashState && skating() {
			spend(20)
		}
		return jump(p)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Yohual's Scratch",
		AttackTag:          attacks.AttackTagElementalArt,
		ExtraTag:           attacks.AttackTagNightsoul,
		ICDTag:             attacks.ICDTagElementalArt,
		StrikeType:         attacks.StrikeTypePierce,
		Element:            attributes.Geo,
		Durability:         25,
		HitlagFactor:       0.01,
		Mult:               skillDMG[c.TalentSkill()],
		UseDef:             true,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.0}, 0.8)),
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.5*60, true)
			s.QueueParticle(4, attributes.Geo, c.ParticleDelay)
		}
	}
	off := flat.Anim{Fn: func(action.Action) int { return 1 }, Length: 1, CanQueue: 1, State: action.SkillState}
	c.Skill = func(flat.Params) flat.Anim {
		if ns.HasBlessing() {
			exit()
			return off
		}
		s.QueueAttack(&aiSkill, skillHitmarks, skillHitmarks, particle)
		c.AddStatus(recastCD, 60, true)
		if s.Stam() >= 15 {
			s.RestoreStam(5)
		} else {
			s.RestoreStam(15 - s.Stam())
		}

		st.src = s.F
		c.QueueTask(wane, s.F, 6)
		c.NormalHits = rollerHitNum
		c.NormalCounter = 0
		ns.Enter(45, int(9*60*long))
		st.stam = s.PauseStam()
		if cons < 2 {
			geoSampler(s.F)
		}
		if cons >= 4 {
			for i, x := range s.Chars {
				x.AddStatus(c4K, 15*60, true)
				st.c4[i] = 6
			}
		}
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Ocelotlicue Point!",
		AttackTag:    attacks.AttackTagElementalBurst,
		ExtraTag:     attacks.AttackTagNightsoul,
		ICDTag:       attacks.ICDTagElementalBurst,
		StrikeType:   attacks.StrikeTypeBlunt,
		PoiseDMG:     75.0,
		Element:      attributes.Geo,
		Durability:   25,
		Mult:         burstDMG[c.TalentBurst()],
		UseDef:       true,
		HitlagFactor: 0.05,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7)),
	}
	aiBeat := aiBurst
	aiBeat.Abil = "Follow-Up Beat"
	aiBeat.Mult = burstFollowDMG[c.TalentBurst()]
	heal := flat.Fn(func(int) {
		s.Heal(c.Index, s.Active(), burstHealBase[c.TalentBurst()]+c.TotalDef()*burstHealPer[c.TalentBurst()], c.Stat(attributes.Heal))
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstDamageHitmarks[0], burstDamageHitmarks[0])
		if converted < 2 {
			for _, h := range burstDamageHitmarks[1:] {
				s.QueueAttack(&aiBeat, h, h)
			}
		} else {
			for _, h := range burstHealHitmarks {
				s.After(heal, 0, h)
			}
		}
		c.ConsumeEnergy(16)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		onSkates := func(h *flat.Hit) bool {
			return (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagPlunge) && h.ExtraTag == attacks.AttackTagNightsoul
		}
		switch {
		case asc < 1:
		case converted >= 2:
			s.OnSwap(func(int, int) {
				if c.StatusIsActive(samplerK) {
					st.sample = s.F
					sample(s.F)
				}
			})
		default:
			c.AddAttackMod(s.Key(a1Key), -1, false, func(h *flat.Hit) {
				if onSkates(h) {
					h.Stats[attributes.DmgP] += 0.30
				}
			})
		}
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) { c.AddStatMod(a4Mod) })
		}
		if cons >= 2 && converted < 3 {
			geoSampler(-1)
			for _, x := range s.Chars {
				if x.Base.Element == attributes.Geo {
					x.AddAttackMod(c2Buff, -1, false, func(h *flat.Hit) { h.Stats[attributes.DmgP] += 0.5 })
				}
			}
		}
		if cons >= 4 {
			s.OnEnemyHit(func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				default:
					return
				}
				if n := &st.c4[h.ActorIndex]; *n > 0 && s.Chars[h.ActorIndex].StatusIsActive(c4K) {
					*n--
					h.FlatDmg += 0.65 * c.TotalDef()
				}
			})
		}
		if cons >= 6 {
			flatDmg := func(h *flat.Hit) {
				if onSkates(h) {
					h.FlatDmg += c.TotalDef() * 3.0
				}
			}
			healAll := flat.Fn(func(int) {
				if c.AttackModIsActive(c6K) {
					s.Heal(c.Index, -1, c.TotalDef()*1.2, c.Stat(attributes.Heal))
				}
			})
			start := func() {
				if s.Active() != c.Index || !ns.HasBlessing() || c.StatusIsActive(c6ICD) {
					return
				}
				c.AddStatus(c6ICD, 15*60, true)
				c.AddAttackMod(c6K, c6Duration, true, flatDmg)
				ns.SetExitTimer(ns.Duration() + c6Duration)
				for i := 1; i <= 3; i++ {
					s.After(healAll, 0, i*90)
				}
			}
			s.OnUse(action.ActionAttack, start)
			s.OnUse(action.ActionDash, start)
			s.OnUse(action.ActionLowPlunge, start)
			s.OnUse(action.ActionHighPlunge, start)
		}
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index {
				exit()
			}
		})
	}
}
