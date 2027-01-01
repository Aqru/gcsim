package mitya

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Mitya, newFlat, "d5625709bbae1cdf") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 15, 14
	cons, asc := c.Cons, c.Base.Ascension
	s.StellarReactions(true, false)
	s.CarriesField()
	st := flat.Keep(s, &struct {
		core                                coreState
		coreSrc, pulseSrc                   int
		beacons, beaconSrc, progress, tasks int
		chargeDur                           int
		a4, c4                              int
		c2Ticking                           bool
		speed                               float64 // of the normal attack that goes on
	}{})
	var (
		coreK   = s.Key(coreKey)
		beaconK = s.Key(beaconKey)
		partICD = s.Key(particleICDKey)
		recast  = s.Key(skillRecastKey)
		recCD   = s.Key(skillRecastCDKey)
		a4K     = s.Key(a4Key)
		c1ICD   = s.Key(c1ICDKey)
	)
	special := func() bool { return st.core == coreOverloaded && st.beacons > 0 }
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "recast" {
				flat.Refuse("mitya %v[%v]", a, k)
			}
		}
	}
	c.ReadyWith = func(a action.Action, p flat.Params) (ready, known bool) {
		if a == action.ActionSkill && p["recast"] != 0 {
			return !c.StatusIsActive(recCD), true
		}
		return false, false
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && special() {
			return 0
		}
		return -1
	}
	c.Fields = map[string]func() int{
		"beacons": func() int { return st.beacons },
		"core":    func() int { return int(st.core) },
	}
	steady := 1.0
	if cons >= 6 {
		steady = 1.15
	}
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 15))
	coreArea := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	stellar := func(name string, mult float64) flat.Info {
		return flat.Info{
			ActorIndex:       c.Index,
			Abil:             name + stellarConductText,
			AttackTag:        attacks.AttackTagDirectStellarConduct,
			Element:          attributes.Electro,
			Mult:             mult,
			UseEM:            true,
			IgnoreDefPercent: 1,
			At:               coreArea,
		}
	}
	hit := func(name string, tag attacks.AttackTag, mult float64) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       name,
			AttackTag:  tag,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       mult,
			At:         coreArea,
		}
	}

	// beacons
	maxB := maxBeacons
	if cons >= 1 {
		maxB = maxBeaconsAtC1
	}
	c2Cryo, c2Electro := s.Key(c2Key+"-"+attributes.Cryo.String()), s.Key(c2Key+"-"+attributes.Electro.String())
	c2Shred := func() {
		if cons >= 2 && near && st.core != coreNone && c.StatusIsActive(beaconK) {
			s.AddResistMod(c2Cryo, 2*60, attributes.Cryo, -0.2)
			s.AddResistMod(c2Electro, 2*60, attributes.Electro, -0.2)
		}
	}
	var c2Ticker flat.Fn
	c2Ticker = func(int) {
		if !c.StatusIsActive(beaconK) {
			st.c2Ticking = false
			return
		}
		s.After(c2Ticker, 0, 60)
		c2Shred()
	}
	beaconsOver := flat.Fn(func(src int) {
		if st.beaconSrc == src {
			st.beacons = 0
		}
	})
	setBeaconDur := func(dur int) {
		c.AddStatus(beaconK, dur, false)
		s.SetField(dur)
		st.beaconSrc++
		s.After(beaconsOver, st.beaconSrc, dur)
	}
	var addBeacon func()
	consumed := func(bySteady bool) {
		if cons >= 4 {
			st.c4++
			if st.c4 >= 5 {
				st.c4 = 0
				ai := stellar("Mitya C4", 3.0)
				if bySteady || st.core == coreSteady {
					ai.Mult *= steady
				}
				s.QueueAttack(&ai, 0, 0)
			}
		}
		if cons >= 6 && st.core == coreOverloaded && s.Rand.Float64() < 0.34 {
			addBeacon()
		}
	}
	aiSurge := stellar("Beacon Consumption", skillPrismSurge[c.TalentSkill()]*steady)
	overflow := flat.Fn(func(int) {
		if st.core == coreSteady {
			s.QueueAttack(&aiSurge, 0, 0)
			consumed(true)
		}
	})
	beaconLife := beaconDur
	if asc >= 4 {
		beaconLife += 4 * 60
	}
	a4 := flat.StatMod{Key: a4K, Dur: 15 * 60, Hitlag: true, Stat: attributes.CR, Fn: func() float64 { return 0.05 * float64(st.a4) }}
	addBeacon = func() {
		setBeaconDur(beaconLife)
		if st.beacons < maxB {
			st.beacons++
		} else if st.core != coreNone {
			s.After(overflow, 0, overflowDelay)
		}
		if asc >= 4 {
			if !c.StatModIsActive(a4K) {
				st.a4 = 0
			}
			st.a4 = min(st.a4+1, 4)
			c.AddStatMod(a4)
		}
		if cons >= 1 && !c.StatusIsActive(c1ICD) {
			c.AddStatus(c1ICD, 8*60, true)
			c.AddEnergy(10)
		}
		if cons >= 2 && !st.c2Ticking {
			st.c2Ticking = true
			c2Ticker(0)
		}
	}
	beaconTask := flat.Fn(func(int) { addBeacon() })
	var beaconTick flat.Fn
	beaconTick = func(int) {
		st.progress++
		if st.progress >= beaconCost {
			st.progress -= beaconCost
			addBeacon()
		}
		st.tasks--
		if st.tasks > 0 {
			s.After(beaconTick, 0, beaconStep)
		}
	}

	// core
	aiPulse := hit("Skill Pulse", attacks.AttackTagElementalArt, skillPulse[c.TalentSkill()]*steady)
	aiPulse.ICDTag = attacks.ICDTagElementalArt
	var pulse flat.Fn
	pulse = func(src int) {
		if st.pulseSrc == src {
			s.QueueAttack(&aiPulse, 0, 0)
			s.After(pulse, src, skillInterval)
		}
	}
	aiDetonate := stellar("Beacon Detonation", 0)
	detonate := flat.Fn(func(n int) {
		ai := aiDetonate
		ai.Mult = skillPrismShardPerPrism[c.TalentSkill()] * float64(n) * steady
		s.QueueAttack(&ai, 0, 0)
		for range n {
			consumed(true)
		}
	})
	endCore := func() {
		if n := st.beacons; st.core == coreSteady && n > 0 {
			st.beacons = 0
			s.After(detonate, n, detonateDelay)
		}
		st.core = coreNone
		st.coreSrc++
		st.pulseSrc++
		c.DeleteStatus(coreK)
		c.DeleteStatus(recast)
	}
	coreOver := flat.Fn(func(src int) {
		if st.coreSrc == src {
			endCore()
		}
	})
	setCore := func(x coreState) {
		st.core = x
		st.pulseSrc++
		if x == coreSteady {
			s.After(pulse, st.pulseSrc, skillInterval)
		}
		c2Shred()
	}
	setCoreDur := func(dur int) {
		c.AddStatus(coreK, dur, false)
		st.coreSrc++
		s.After(coreOver, st.coreSrc, dur)
	}
	prolong := func() {
		if d := c.StatusDuration(beaconK); d > 0 && d < prolongBelow {
			setBeaconDur(d + prolongDur)
		}
		if d := c.StatusDuration(coreK); d > 0 && d < prolongBelow {
			setCoreDur(d + prolongDur)
		}
	}

	// attack
	var normals [normalHitNum]flat.Info
	var normalFrames [normalHitNum]func(action.Action) int
	ap := s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1.2))
	for n := range normals {
		normals[n] = hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attack[n][c.TalentAttack()])
		normals[n].ICDTag = attacks.ICDTagNormalAttack
		normals[n].At = ap
		normalFrames[n] = func(next action.Action) int {
			if next == action.ActionCharge && special() {
				return attackHitmarks[n]
			}
			return frames.AtkSpdAdjust(attackFrames[n][next], st.speed)
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		st.speed = a.AtkSpd
		a.Fn = normalFrames[n]
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := hit("Charge", attacks.AttackTagExtra, charge[c.TalentAttack()])
	aiCharge.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	after := func(windup int) func(action.Action) int {
		return func(next action.Action) int { return chargeFrames[next] + windup }
	}
	chargeAfter := map[int]func(action.Action) int{0: after(0), 11: after(11), 13: after(13)}
	aiSpecial := hit("Special Charge", attacks.AttackTagExtra, chargeSpecial[c.TalentAttack()])
	aiSSC := stellar("Special Charge", chargeSSC[c.TalentAttack()])
	spend := func(delay int) {
		st.beacons = max(st.beacons-1, 0)
		consumed(false)
		s.QueueAttack(&aiSSC, delay, delay)
	}
	lastSSC := flat.Fn(func(int) { spend(specialCAFinisher) })
	var tick func()
	nextSSC := flat.Fn(func(int) {
		spend(0)
		tick()
	})
	tick = func() {
		if st.beacons == 0 {
			return
		}
		prolong()
		if st.beacons > 1 {
			st.chargeDur += specialCATick
			c.QueueTask(nextSSC, 0, specialCATick)
			return
		}
		st.chargeDur += specialCALastTick + specialCAFinisher
		c.QueueTask(lastSSC, 0, specialCALastTick)
	}
	startSpecial := flat.Fn(func(int) {
		s.QueueAttack(&aiSpecial, 0, 0)
		tick()
	})
	specialAfter := func(next action.Action) int { return st.chargeDur + specialChargeEndlag[next] }
	c.Charge = func(flat.Params) flat.Anim {
		windup := 0
		if special() {
			if s.State() == action.Idle {
				windup = 14
			}
			c.QueueTask(startSpecial, 0, specialCAStart+windup)
			st.chargeDur = specialCAStart + windup
			return flat.Anim{Fn: specialAfter, Length: 1200, CanQueue: st.chargeDur + specialChargeEndlag[action.ActionSwap], State: action.ChargeAttackState}
		}
		switch s.State() {
		case action.Idle, action.ChargeAttackState, action.SkillState:
			windup = 13
		case action.BurstState:
			windup = 11
		}
		s.QueueAttack(&aiCharge, chargeHitmark+windup, chargeHitmark+windup)
		return flat.Anim{
			Fn:       chargeAfter[windup],
			Length:   chargeFrames[action.InvalidAction] + windup,
			CanQueue: chargeFrames[action.ActionSwap] + windup,
			State:    action.ChargeAttackState,
		}
	}

	// skill
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 6*60, true)
			s.QueueParticle(5, attributes.Electro, c.ParticleDelay)
		}
	}
	aiPress := hit("Skill (Press)", attacks.AttackTagElementalArt, skillPress[c.TalentSkill()])
	aiPress.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5.5))
	aiHold := aiPress
	aiHold.Abil, aiHold.Mult = "Skill (Hold)", skillHold[c.TalentSkill()]
	newCore := func(x coreState) {
		endCore()
		c.AddStatus(recast, skillRecastDur, false)
		c.AddStatus(recCD, 1.5*60, false)
		setCoreDur(skillDur)
		setCore(x)
		if cons >= 1 {
			addBeacon()
		}
	}
	press := flat.Fn(func(int) {
		s.QueueAttack(&aiPress, skillHitmark-skillCDStart, skillHitmark-skillCDStart, particle)
		newCore(coreSteady)
	})
	hold := flat.Fn(func(int) {
		s.QueueAttack(&aiHold, skillHoldHitmark-skillHoldCDStart, skillHoldHitmark-skillHoldCDStart, particle)
		newCore(coreOverloaded)
	})
	errRecast := errors.New("cannot recast skill, not in recast period")
	c.Skill = func(p flat.Params) flat.Anim {
		switch {
		case p["recast"] != 0:
			if !c.StatusIsActive(recast) {
				s.Fail(errRecast)
				return flat.Anim{}
			}
			c.AddStatus(recCD, 1.5*60, false)
			if st.core == coreSteady {
				setCore(coreOverloaded)
			} else {
				setCore(coreSteady)
			}
			return flat.AbilAnim(skillRecastFrames, skillRecastFrames[action.ActionDash], action.SkillState)
		case p["hold"] != 0:
			c.QueueTask(hold, 0, skillHoldCDStart)
			c.SetCDWithDelay(action.ActionSkill, 18*60, skillHoldCDStart)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionSwap], action.SkillState)
		}
		c.QueueTask(press, 0, skillCDStart)
		c.SetCDWithDelay(action.ActionSkill, 18*60, skillCDStart)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := hit("Burst", attacks.AttackTagElementalBurst, burst[c.TalentBurst()])
	aiBurst.Durability = 50
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5))
	burstHit := flat.Fn(func(int) {
		ai := aiBurst
		ai.FlatDmg = burstEM[c.TalentBurst()] * c.Stat(attributes.EM)
		s.QueueAttack(&ai, 0, 0)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(burstHit, 0, hitmark)
		for _, d := range burstBeaconDelay {
			c.QueueTask(beaconTask, 0, d)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnReact(func(*flat.Hit) {
			idle := st.tasks == 0
			st.tasks = chargeSteady
			if asc >= 1 && st.core == coreOverloaded {
				st.tasks = chargeOverload
			}
			if idle {
				s.After(beaconTick, 0, beaconStep)
			}
		}, flat.StellarConduct)
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectStellarConduct {
				h.BaseDmgBonus += min(c.Stat(attributes.EM)*0.028e-2, 0.14)
			}
		})
		for i, x := range s.Chars {
			if asc >= 1 {
				x.AddStatMod(flat.StatMod{Key: s.Key(a1Key), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					if st.core != coreSteady {
						return 0
					}
					return 30 * float64(st.beacons)
				}})
			}
			if cons >= 1 {
				x.AddStatMod(flat.StatMod{Key: s.Key(c1Key), Dur: -1, Stat: attributes.CD, Fn: func() float64 {
					if st.core == coreNone || s.Active() != i {
						return 0
					}
					return 0.4
				}})
			}
			if cons >= 2 {
				x.AddStatMod(flat.StatMod{Key: s.Key(c2Key), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
					switch {
					case st.core == coreSteady:
						return 123
					case st.core == coreOverloaded && s.Active() == i:
						return 234
					}
					return 0
				}})
			}
		}
		if cons >= 6 {
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarConduct {
					h.Elevation += 0.2
				}
			})
		}
	}
}
