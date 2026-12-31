package kazuha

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

func init() { flat.RegisterChar(keys.KaedeharaKazuha, newFlat, "38168ae575cda5ec") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a1, q         attributes.Element
		fieldSrc      int
		snap, snapAbs attributes.Stats
		aiAbs         flat.Info
	}{a1: attributes.NoElement, q: attributes.NoElement})
	var (
		slash   = s.PublicStatus(burstStatus)
		partICD = s.Key(particleICDKey)
		c2Key   = s.Key("kazuha-c2")
		c6Inf   = s.Key("kazuha-c6-infusion")
		c6Mod   = s.Key("kazuha-c6-dmgup")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			switch {
			case a == action.ActionSkill && (k == "hold" || k == "glide_cancel"):
			case a == action.ActionHighPlunge && k == "collision":
			default:
				flat.Refuse("kazuha %v[%v]", a, k)
			}
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	usualLow, usualHigh := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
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
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n][i]}, attackRadius[n])),
			})
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>2][x&3], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(strike, n<<2|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	charges := make([]flat.Info, len(charge))
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       charge[i][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 2.2)),
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// c6
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	c6 := flat.Fn(func(int) {
		c.AddInfusion(c6Inf, attributes.Anemo, 60*5, true, tags)
		c.AddAttackMod(c6Mod, 60*5, true, func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				h.Stats[attributes.DmgP] += 0.002 * c.Stat(attributes.EM)
			}
		})
	})

	// skill
	kinds := [...]attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
	type tap struct {
		ai              flat.Info
		hitmark, checks int
		cd, cdStart     int
		energy          float64
		frames          [][]int
		canQueue        [2]int
		particle        flat.CB
	}
	particle := func(n float64) flat.CB {
		return func(*flat.Hit) {
			if !c.StatusIsActive(partICD) {
				c.AddStatus(partICD, 0.2*60, true)
				s.QueueParticle(n, attributes.Anemo, c.ParticleDelay)
			}
		}
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Chihayaburu (Press)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, skillPressRadius)),
	}
	aiHold := aiSkill
	aiHold.Abil = "Chihayaburu (Hold)"
	aiHold.Durability = 50
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, skillHoldRadius))
	taps := [2]tap{
		{
			aiSkill, skillPressHitmark, skillPressHitmark / 6, 360, skillPressCDStart, 3, skillPressFrames,
			[2]int{skillPressFrames[0][action.ActionHighPlunge], skillPressFrames[1][action.ActionJump]},
			particle(3),
		},
		{
			aiHold, skillHoldHitmark, skillHoldHitmark / 6, 540, skillHoldCDStart, 4, skillHoldFrames,
			[2]int{skillHoldFrames[0][action.ActionHighPlunge], skillHoldFrames[1][action.ActionSwap]},
			particle(4),
		},
	}
	if cons >= 1 {
		taps[0].cd, taps[1].cd = 324, 486
	}
	var checkA1 flat.Fn
	checkA1 = func(x int) {
		h, n := x&1, x>>1
		if n == taps[h].checks {
			return
		}
		st.a1 = s.Absorb(taps[h].ai.At, kinds[:]...)
		if st.a1 == attributes.NoElement {
			s.After(checkA1, (n+1)<<1|h, 6)
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		h := 0
		if p["hold"] != 0 {
			h = 1
		}
		glide := min(max(p["glide_cancel"], 0), 1)
		st.a1 = attributes.NoElement
		t := &taps[h]
		s.QueueAttack(&t.ai, 0, t.hitmark, t.particle)
		if asc >= 1 {
			s.After(checkA1, h, 1)
		}
		if cons >= 6 {
			s.After(c6, 0, t.hitmark)
		}
		c.SetCDWithDelay(action.ActionSkill, t.cd, t.cdStart)
		if cons >= 4 && c.Energy < 45 {
			c.AddEnergy(t.energy)
		}
		return flat.AbilAnim(t.frames[glide], t.canQueue[glide], action.SkillState)
	}

	// plunge
	aiPlunge := flat.Info{
		ActorIndex:     c.Index,
		Abil:           "High Plunge",
		AttackTag:      attacks.AttackTagPlunge,
		StrikeType:     attacks.StrikeTypeBlunt,
		PoiseDMG:       highPlungePoiseDMG,
		Element:        attributes.Anemo,
		Durability:     25,
		Mult:           highPlunge[c.TalentAttack()],
		IgnoreInfusion: true,
		At:             s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 4.5)),
	}
	aiFall := aiPlunge
	aiFall.Abil = "Plunge Collision"
	aiFall.StrikeType = attacks.StrikeTypeSlash
	aiFall.PoiseDMG = 0
	aiFall.Durability = 0
	aiFall.Mult = collision[c.TalentAttack()]
	aiFall.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 1))
	aiA1 := aiPlunge
	aiA1.Abil = "Soumon Swordsmanship (A1)"
	aiA1.PoiseDMG = 20
	aiA1.Mult = 2
	c.LowPlunge = usualLow
	c.HighPlunge = func(p flat.Params) flat.Anim {
		last := s.LastParams()
		if _, a := s.LastAction(); a != action.ActionSkill || last["glide_cancel"] != 0 {
			return usualHigh(p)
		}
		hitmark, fr := plungePressHitmark, plungePressFrames
		if last["hold"] != 0 {
			hitmark, fr = plungeHoldHitmark, plungeHoldFrames
		}
		if p["collision"] > 0 {
			s.QueueAttack(&aiFall, hitmark-6, hitmark-6)
		}
		s.QueueAttack(&aiPlunge, hitmark, hitmark)
		if st.a1 != attributes.NoElement {
			ai := aiA1
			ai.Element = st.a1
			s.QueueAttack(&ai, hitmark-1, hitmark-1)
			st.a1 = attributes.NoElement
		}
		return flat.AbilAnim(fr, fr[action.ActionDash], action.PlungeAttackState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Kazuha Slash",
		AttackTag:        attacks.AttackTagElementalBurst,
		StrikeType:       attacks.StrikeTypeSlash,
		Element:          attributes.Anemo,
		Durability:       50,
		Mult:             burstSlash[c.TalentBurst()],
		HitlagHaltFrames: 0.05 * 60,
		HitlagFactor:     0.05,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 9)),
	}
	aiDot := aiBurst
	aiDot.Abil = "Kazuha Slash (DoT)"
	aiDot.StrikeType = attacks.StrikeTypeDefault
	aiDot.Mult = burstDot[c.TalentBurst()]
	aiDot.Durability = 25
	aiDot.HitlagHaltFrames = 0
	aiAbs := aiDot
	aiAbs.Abil = "Kazuha Slash (Absorb DoT)"
	aiAbs.Mult = burstEleDot[c.TalentBurst()]
	aiAbs.Element = attributes.NoElement
	st.aiAbs = aiAbs
	area := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 8))
	var checkQ flat.Fn
	checkQ = func(n int) {
		if n == 310/18 {
			return
		}
		st.q = s.Absorb(area, kinds[:]...)
		if st.q == attributes.NoElement {
			s.After(checkQ, n+1, 18)
		}
	}
	var c2 flat.Fn
	c2 = func(src int) {
		if st.fieldSrc != src || s.StatusDuration(slash) == 0 {
			return
		}
		s.After(c2, src, 30)
		m := flat.StatMod{Key: c2Key, Dur: 60, Hitlag: true, Stat: attributes.EM, Val: 200}
		s.ActiveChar().AddStatMod(m)
		if s.Active() != c.Index {
			c.AddStatMod(m)
		}
	}
	lvl := c.Base.Level
	snap := flat.Fn(func(int) {
		ai := aiDot
		c.Snapshot(&ai, &st.snap)
		st.aiAbs = aiAbs
		c.Snapshot(&st.aiAbs, &st.snapAbs)
		s.StatusAdd(slash, (burstFirstTick-(burstHitmark-1))+117*4)
		if cons >= 2 {
			st.fieldSrc = s.F
			c2(s.F)
		}
	})
	tick := flat.Fn(func(int) {
		if st.q != attributes.NoElement {
			st.aiAbs.Element = st.q
			s.QueueAttackWithSnap(&st.aiAbs, &st.snapAbs, lvl, 0)
		}
		s.QueueAttackWithSnap(&aiDot, &st.snap, lvl, 0)
	})
	ticks := flat.Fn(func(int) {
		for i := range 5 {
			s.After(tick, 0, (burstFirstTick-(burstHitmark+1))+117*i)
		}
		if cons >= 6 {
			c6(0)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.q = attributes.NoElement
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		s.After(checkQ, 0, burstHitmark-1)
		c.QueueTask(snap, 0, burstHitmark-1)
		c.QueueTask(ticks, 0, burstHitmark+1)
		if cons >= 1 {
			c.ResetCD(action.ActionSkill)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.UtilityDash(c)
		if asc < 4 {
			return
		}
		for _, x := range []struct {
			r    flat.React
			stat attributes.Stat
			name string
		}{
			{flat.SwirlCryo, attributes.CryoP, "cryo"},
			{flat.StellarSwirl, attributes.CryoP, "cryo"},
			{flat.SwirlElectro, attributes.ElectroP, "electro"},
			{flat.SwirlHydro, attributes.HydroP, "hydro"},
			{flat.SwirlPyro, attributes.PyroP, "pyro"},
		} {
			icd := flat.Keep(s, new(int))
			*icd = -1
			k := s.Key("kazuha-a4-" + x.name)
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || s.F < *icd {
					return
				}
				*icd = s.F + 1
				m := flat.StatMod{Key: k, Dur: 60 * 8, Hitlag: true, Stat: x.stat, Extra: true, Val: 0.0004 * c.NonExtraStat(attributes.EM)}
				for _, y := range s.Chars {
					y.AddStatMod(m)
				}
			}, x.r)
		}
	}
}
