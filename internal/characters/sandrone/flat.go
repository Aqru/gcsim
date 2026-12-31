package sandrone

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

func init() { flat.RegisterChar(keys.Sandrone, newFlat, "040d0395cbfd754e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 24, 17
	cons, asc := c.Cons, c.Base.Ascension
	s.StellarReactions(true, true)
	most, div := 3, 1
	if cons >= 1 {
		most, div = 6, 2
	}
	st := flat.Keep(s, &struct {
		decode, tick, length, beams, src, coolSrc, windup int
		toBeams                                           bool
		mode                                              fagioState
		spent, tactics, c2, c6                            int
	}{})
	var (
		partICD = s.Key(skillParticleICDKey)
		c4ICD   = s.Key(c4ICDKey)
		field   = s.PolestarField()
		swirl   = s.RadianceSwirl()
	)
	radiance := func() radianceState {
		if c.StatusIsActive(field) {
			return radianceStellarConduct
		}
		if c.StatusIsActive(swirl) {
			return radianceStellarSwirl
		}
		return radianceNone
	}
	// what an attack becomes in every state of radiance
	forms := func(ai flat.Info, ssc, ssw float64) (r [3]flat.Info) {
		for i := range r {
			r[i] = ai
			if i != int(radianceNone) {
				r[i].Durability = 0
				r[i].IgnoreDefPercent = 1
			}
		}
		x, y := &r[radianceStellarConduct], &r[radianceStellarSwirl]
		x.Abil, x.AttackTag, x.Mult = ai.Abil+stellarConductText, attacks.AttackTagDirectStellarConduct, ssc
		y.Abil, y.AttackTag, y.Mult = ai.Abil+stellarSwirlText, attacks.AttackTagDirectStellarSwirl, ssw
		return r
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 2.5*60, true)
			s.QueueParticle(1, attributes.Cryo, c.ParticleDelay)
		}
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a == action.ActionCharge && (k == "frames" || k == "beams") || a == action.ActionSkill && k == "travel" {
				continue
			}
			flat.Refuse("sandrone %v[%v]", a, k)
		}
	}
	errJump := errors.New("cannot jump during skill")
	errWalk := errors.New("cannot walk during skill")
	c.Invalid = func(a action.Action) error {
		if s.State() == action.SkillState {
			switch a {
			case action.ActionJump:
				return errJump
			case action.ActionWalk:
				return errWalk
			}
		}
		return nil
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off := info.Point{Y: attackOffsets[n]}
		ap := combat.NewCircleHitOnTarget(s.Player(), off, attackHitboxes[n][0])
		if n == 0 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
		}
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
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// decode
	reduce := func(n int) {
		if st.decode <= 0 {
			return
		}
		was := st.decode
		st.decode -= n
		if st.decode < 500 {
			st.mode = stateIdle
		}
		st.decode = max(st.decode, 0)
		if asc >= 1 {
			st.spent += was - st.decode
			st.tactics = min(st.tactics+st.spent/100, a1MaxStacks)
			st.spent %= 100
		}
	}
	var cool, overdrive, sweep, gain, beam flat.Fn
	cool = func(src int) {
		if st.coolSrc != src || st.mode != stateIdle && st.mode != stateOverdriveIdle {
			return
		}
		n := 25
		if s.Active() != c.Index {
			n *= 3
		}
		reduce(n)
		if st.decode > 0 {
			s.After(cool, src, 0.5*60)
		}
	}
	exited := flat.Fn(func(int) {
		switch st.mode {
		case stateDecoding:
			st.mode = stateIdle
		case stateOverdriveCharge:
			st.mode = stateOverdriveIdle
		}
		st.length = 0
		st.src = -1
		st.coolSrc = s.F
		s.After(cool, s.F, 0.5*60)
	})
	exit := flat.Fn(func(int) { s.After(exited, 0, 1) })
	overdriveNow := flat.Fn(func(int) { overdrive(st.src) })
	reached := flat.Fn(func(int) {
		if st.decode < maxDecode {
			return
		}
		if st.mode == stateDecoding {
			st.mode = stateOverdriveCharge
			if st.toBeams {
				exit(0)
			} else {
				s.After(overdriveNow, 0, overdriveFirstTick)
			}
		}
		if st.mode == stateIdle {
			st.mode = stateOverdriveIdle
		}
	})
	add := func(n int) {
		st.decode += n / div
		if st.decode >= maxDecode {
			st.decode = maxDecode
			s.After(reached, 0, 19)
		}
	}

	// charge
	long := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -7.5}, 3, 15))
	aiSweep := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Sweeping Fire",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagSandroneExtraAttackSweepingFire,
		ICDGroup:   attacks.ICDGroupSandroneSweepingFire,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       chargeSweep[c.TalentAttack()],
		At:         long,
	}
	aiOverdrive := aiSweep
	aiOverdrive.Abil = "Power Overdrive"
	aiOverdrive.Mult = chargeOverdrive[c.TalentAttack()]
	aiBeam := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Condensed Beam",
		AttackTag:  attacks.AttackTagExtra,
		ExtraTag:   attacks.AttackTagSandroneBeam,
		ICDTag:     attacks.ICDTagSandroneExtraAttackLaser,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   45,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       chargeBeam[c.TalentAttack()],
		At:         long,
	}
	beams := forms(aiBeam, chargeBeamSSC[c.TalentAttack()], chargeBeamSSw[c.TalentAttack()])
	aiC6 := aiBeam
	aiC6.Abil = "Condensed Cluster Beam (C6)"
	aiC6.Mult = 1
	clusters := forms(aiC6, 0.8, 1.2)
	clusters[radianceNone].PoiseDMG = 30
	going := func(src int, mode fagioState) bool {
		return st.src == src && st.mode == mode && st.length+st.src >= s.F
	}
	sweep = func(src int) {
		if !going(src, stateDecoding) {
			return
		}
		s.QueueAttack(&aiSweep, 0, 0)
		d := sweepingFireTickRate[st.tick]
		st.tick = (st.tick + 1) % len(sweepingFireTickRate)
		s.After(sweep, src, d)
	}
	overdrive = func(src int) {
		if going(src, stateOverdriveCharge) {
			s.QueueAttack(&aiOverdrive, 0, 10)
			s.After(overdrive, src, 24)
		}
	}
	beam = func(src int) {
		if !going(src, stateDecoding) {
			return
		}
		ai := &beams[radiance()]
		if cons >= 2 {
			st.c2 = min(st.c2+1, 3)
		}
		if cons >= 6 {
			st.c6++
			if st.c6 >= 3 {
				s.QueueAttack(&clusters[radiance()], c6Hitmark, c6Hitmark)
			}
		}
		s.QueueAttack(ai, 0, 0, particle)
		add(170)
		if st.mode != stateDecoding {
			return
		}
		st.beams--
		if st.beams <= 0 {
			exit(0)
			return
		}
		s.After(beam, src, beamTickRate)
	}
	gain = func(src int) {
		if st.src != src || st.mode != stateDecoding {
			return
		}
		add(32)
		if st.mode != stateDecoding {
			return
		}
		if st.toBeams {
			st.length = s.F - st.src + 12
		}
		s.After(gain, src, 12)
	}
	startOverdrive := flat.Fn(func(int) {
		st.src = s.F
		st.coolSrc = -1
		overdrive(s.F)
	})
	startSweep := flat.Fn(func(int) {
		st.src = s.F
		st.coolSrc = -1
		gain(s.F)
		sweep(s.F)
		s.After(beam, s.F, 60)
	})
	errBoth := errors.New("cannot use both 'beams' and 'frames'")
	errBeams := errors.New("cannot set more beams")
	errDecode := errors.New("decode too high to fire the beams")
	animFrames := func(next action.Action) int {
		return st.windup + chargeFirstTick + st.length + chargeEndFrames[next] + 1
	}
	c.Charge = func(p flat.Params) flat.Anim {
		st.windup = 0
		switch s.State() {
		case action.Idle, action.JumpState, action.DashState, action.SwapState:
			st.windup = 25
		}
		st.length = 0
		st.tick = 0
		st.toBeams = true
		n, okBeams := p["beams"]
		if !okBeams {
			n = most
		}
		fr, okFrames := p["frames"]
		switch {
		case okBeams && okFrames:
			s.Fail(errBoth)
			return flat.Anim{}
		case okFrames:
			st.toBeams = false
			st.length = fr
			st.beams = math.MaxInt
			s.After(exit, 0, st.windup+chargeFirstTick+fr)
		case n > most:
			s.Fail(errBeams)
			return flat.Anim{}
		case maxDecode-decodeNeededForBeams[n]/div < st.decode:
			s.Fail(errDecode)
			return flat.Anim{}
		default:
			st.beams = n
		}
		st.c2 = 0
		st.c6 = 0
		if st.mode == stateOverdriveIdle {
			st.mode = stateOverdriveCharge
			s.After(startOverdrive, 0, st.windup+overdriveFirstTick)
		} else {
			st.mode = stateDecoding
			s.After(startSweep, 0, st.windup+chargeFirstTick)
		}
		return flat.Anim{
			Fn:       animFrames,
			Length:   math.MaxInt,
			CanQueue: st.windup + chargeFirstTick + chargeEndFrames[action.ActionDash],
			State:    action.ChargeAttackState,
		}
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Prism Shot",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.5)),
	}
	shots := forms(aiSkill, skillSSC[c.TalentSkill()], skillSSw[c.TalentSkill()])
	shoot := flat.Fn(func(x int) {
		travel := x >> 1
		s.QueueAttack(&aiSkill, 5, 5+travel, particle)
		ai := shots[radiance()]
		if x&1 != 0 {
			ai.Mult *= 4
		}
		s.QueueAttack(&ai, 5, 5+travel, particle)
	})
	part := flat.Fn(func(int) {
		if s.State() == action.SkillState {
			reduce(100)
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 10
		}
		x := travel << 1
		if asc >= 1 && st.decode >= 500 && radiance() != radianceNone {
			x |= 1
		}
		c.QueueTask(shoot, x, 19)
		reduce(700)
		for i := range 3 {
			c.QueueTask(part, 0, 6*(i+1))
		}
		c.SetCD(action.ActionSkill, 4*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Bombardment",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 7.3)),
	}
	aiRay := aiBurst
	aiRay.Abil = "Convective Inhibition Ray"
	aiRay.StrikeType = attacks.StrikeTypeBlunt
	aiRay.PoiseDMG = 100
	aiRay.Mult = burstRay[c.TalentBurst()]
	aiRay.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 7.5))
	rays := forms(aiRay, burstRaySSC[c.TalentBurst()], burstRaySSw[c.TalentBurst()])
	rays[radianceNone].PoiseDMG = 70
	bomb := flat.Fn(func(int) { s.QueueAttack(&aiBurst, 0, 0) })
	fire := flat.Fn(func(int) {
		r := radiance()
		ai := rays[r]
		if r != radianceNone {
			bonus := 0.0
			if asc >= 1 {
				bonus = float64(st.tactics) * 0.1
				st.tactics = 0
			}
			ai.Mult *= 1 + bonus
		}
		s.QueueAttack(&ai, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		for _, m := range burstHitmarks {
			c.QueueTask(bomb, 0, m)
		}
		c.QueueTask(fire, 0, rayHitmark)
		c.ConsumeEnergy(7)
		c.SetCDWithDelay(action.ActionBurst, 15*60, 0)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSkill], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key), Dur: -1, Stat: attributes.EM, Extra: true, Fn: func() float64 { return min(c.NonExtraAtk()*0.08, 160) }})
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag.IsStellarDirect() {
				h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14)
			}
		})
		s.OnStellarContribution(func(h *flat.Hit) { h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14) })
		if cons >= 1 {
			for _, x := range s.Chars {
				x.AddReactBonusMod(s.Key(c1Key), -1, false, func(ai *flat.Info) float64 {
					if st.mode == stateDecoding && ai.AttackTag.IsStellar() {
						return 0.3
					}
					return 0
				})
			}
		}
		if cons >= 2 {
			c.AddAttackMod(s.Key(c2Key), -1, false, func(h *flat.Hit) {
				if h.ExtraTag == attacks.AttackTagSandroneBeam && radiance() != radianceNone {
					h.Stats[attributes.CD] += c2Buff[st.c2]
				}
			})
		}
		if cons >= 4 {
			aiC4 := flat.Info{
				ActorIndex:       c.Index,
				Abil:             "Prismatic Resonance Cannon (C4)",
				Element:          attributes.Cryo,
				IgnoreDefPercent: 1,
			}
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.ActorIndex != c.Index {
					return
				}
				ai := aiC4
				switch h.AttackTag {
				case attacks.AttackTagDirectStellarConduct:
					ai.Mult, ai.AttackTag = 1.25, attacks.AttackTagDirectStellarConduct
				case attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
					ai.Mult, ai.AttackTag = 1.875, attacks.AttackTagDirectStellarSwirl
				default:
					return
				}
				if !c.StatusIsActive(c4ICD) {
					c.AddStatus(c4ICD, 4*60, true)
					s.QueueAttack(&ai, 15, 15)
				}
			})
		}
		if cons >= 6 {
			raise := func(h *flat.Hit) {
				if h.ActorIndex == c.Index && radiance() != radianceNone {
					h.Elevation += 0.2
				}
			}
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag.IsStellarDirect() {
					raise(h)
				}
			})
			s.OnStellarContribution(raise)
		}
	}
}
