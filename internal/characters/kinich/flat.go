package kinich

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Kinich, newFlat, "147f2f94968ef4b1") }

const maxNightsoul = 20

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	type cannon struct {
		stats  attributes.Stats
		a4     float64
		travel int
		blind  int
	}
	st := flat.Keep(s, &struct {
		shot       int // the next loop shot
		src, ajaw  int
		pos, blind float64
		particles  bool
		c2         bool
		a4         int
		cannons    [4]cannon // the last ones
		cannon     int
	}{blind: -1})
	var (
		desolate = s.Key(desolationKey)
		a1ICD    = s.Key(a1Icd)
		a4K      = s.Key(a4StackKey)
		ajawK    = s.Key(burstKey)
		c2K      = s.Key("kinich-c2")
		c4ICD    = s.Key(c4IcdKey)
		c4K      = s.Key("kinich-c4-dmgp")
	)
	ns := c.NewNightsoul()
	ns.Max = maxNightsoul
	ns.Exit = func() {
		ns.Clear()
		ns.ExitBlessing()
		st.src, st.blind = -1, -1
		s.EnemyDeleteStatus(desolate)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionAttack && k == "direction" && (v == 1 || v == -1):
			case a == action.ActionSkill && (k == "hold" || k == "travel" && v >= 0):
			default:
				flat.Refuse("kinich %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && ns.HasBlessing() }
	c.KeepsNormals = func() bool { // asked when all of them start anew
		st.shot = 0
		return false
	}
	c.Invalid = func(a action.Action) error {
		if (a == action.ActionCharge || a == action.ActionLowPlunge || a == action.ActionHighPlunge) && ns.HasBlessing() {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	c.Fields = map[string]func() int{
		"nightsoul.state": func() int {
			if ns.HasBlessing() {
				return 1
			}
			return 0
		},
		"nightsoul.duration": ns.Duration,
	}
	c.Numbers = map[string]func() float64{"nightsoul.points": ns.Points}
	c.Mixed = map[string]func() (float64, bool){"blind_spot": func() (float64, bool) {
		if st.blind == -1 {
			return 0, true
		}
		diff := NormalizeAngle180(st.blind - st.pos)
		return diff / math.Abs(diff), false
	}}

	// what the hits of the blessing do
	desolation := func(*flat.Hit) {
		if asc >= 1 && ns.HasBlessing() {
			s.EnemyStatus(desolate, 12*60, true)
		}
	}
	var c2 flat.CB
	if cons >= 2 {
		c2 = func(h *flat.Hit) {
			if h.Dmg != 0 {
				s.AddResistMod(c2K, 6*60, attributes.Dendro, -0.3)
			}
		}
	}
	c4Bonus := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalBurst {
			h.Stats[attributes.DmgP] += 0.7
		}
	}
	c4 := flat.Fn(func(int) {
		if cons < 4 || c.StatusIsActive(c4ICD) {
			return
		}
		c.AddStatus(c4ICD, 2.8*60, true)
		c.AddEnergy(5)
		c.AddAttackMod(c4K, -1, false, c4Bonus)
	})

	// attack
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
			HitlagFactor:       attackHitlagFactor[n],
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: attackDefHalt[n],
			At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, attackHitboxes[n][0], attackHitboxes[n][1])),
		}
	}
	var shots [skillHitNum]flat.Info
	for n := range shots {
		shots[n] = flat.Info{
			ActorIndex:     c.Index,
			Abil:           fmt.Sprintf("Loop Shot %d", n),
			AttackTag:      attacks.AttackTagElementalArt,
			ExtraTag:       attacks.AttackTagNightsoul,
			ICDTag:         attacks.ICDTagKinichLoopShot,
			ICDGroup:       attacks.ICDGroupKinichLoopShot,
			StrikeType:     attacks.StrikeTypeDefault,
			Element:        attributes.Dendro,
			Durability:     25,
			Mult:           loopShot[c.TalentSkill()],
			IgnoreInfusion: true,
			At:             s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.5)),
		}
	}
	found := flat.Fn(func(int) {
		ns.Generate(4)
		st.blind = -1
	})
	swing := flat.Fn(func(direction int) {
		st.pos = NormalizeAngle360(st.pos + float64(direction)*skillAttackAngularTravel[st.shot])
	})
	calc := &char{} // for its geometry only
	c.Attack = func(p flat.Params) flat.Anim {
		if !ns.HasBlessing() {
			c.N0Xingqiu, c.N0Yelan = 17, 18
			n := c.NormalCounter
			s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
			a := c.NormalAnim(attackFrames, attackHitmarks[n])
			c.AdvanceNormal()
			return a
		}
		n := st.shot
		fr := skillAttackFrames[n]
		c.N0Xingqiu, c.N0Yelan = skillAttackFrames[0][action.ActionDash], skillAttackFrames[0][action.ActionDash]
		ns.Generate(3)
		for _, m := range skillAttackHitmarks[n] {
			s.QueueAttack(&shots[n], m, m, desolation, c2)
		}
		s.After(c4, 0, skillAttackHitmarks[n][0])
		direction, ok := p["direction"]
		if !ok {
			direction = -1
		}
		calc.characterAngularPosition, calc.blindSpotAngularPosition, calc.normalSCounter = st.pos, st.blind, n
		if cross, boundary := calc.NextMoveIsInBlindSpot(direction); cross {
			c.QueueTask(found, 0, int(math.Abs(NormalizeAngle180(boundary-st.pos))/angularVelocity))
		}
		c.QueueTask(swing, direction, fr[action.ActionDash])
		st.shot = (n + 1) % skillHitNum
		return flat.AbilAnim(fr, fr[action.ActionDash], action.NormalAttackState)
	}

	// charge
	var charges [3]flat.Info
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             fmt.Sprintf("Charge %v", i),
			AttackTag:        attacks.AttackTagExtra,
			PoiseDMG:         40,
			ICDTag:           attacks.ICDTagNormalAttack,
			StrikeType:       attacks.StrikeTypeBlunt,
			Element:          attributes.Physical,
			Durability:       25,
			Mult:             charge[c.TalentAttack()],
			HitlagFactor:     0.01,
			HitlagHaltFrames: 0.01 * 60,
			At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player().Pos(), info.Point{Y: 0.45}, 3.0, 5.0)),
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	hide := flat.Fn(func(int) { st.blind = NormalizeAngle360(st.pos + float64(s.Rand.Intn(2)*2-1)*90.) })
	var pass flat.Fn
	pass = func(src int) {
		if st.src == src {
			ns.Generate(1)
			s.After(pass, src, generateNSPointDelay)
		}
	}
	bless := flat.Fn(func(int) {
		st.src = s.F
		ns.Enter(0, 10*60+10)
		st.c2, st.particles = false, false
		c.SetCD(action.ActionSkill, skillCD)
		s.After(pass, s.F, generateNSPointDelay)
		s.After(hide, 0, blindSpotAppearanceDelays[1]-skillStart)
	})
	particle := func(*flat.Hit) {
		if !st.particles {
			st.particles = true
			s.QueueParticle(5, attributes.Dendro, c.ParticleDelay)
		}
	}
	aiCannon := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Scalespiker Cannon",
		AttackTag:  attacks.AttackTagElementalArt,
		ExtraTag:   attacks.AttackTagNightsoul,
		ICDTag:     attacks.ICDTagKinichScalespikerCannon,
		ICDGroup:   attacks.ICDGroupKinichScalespikerCannon,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       scalespikerCannon[c.TalentSkill()],
	}
	aiC6 := aiCannon
	aiC6.Abil, aiC6.Mult = c6Abil, 7
	small, large := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)), s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 5))
	land := flat.Fn(func(i int) {
		x := &st.cannons[i]
		at := small
		if cons >= 2 && !st.c2 {
			st.c2 = true
			at = large
			x.stats[attributes.DmgP] += 1.0
		}
		aiCannon.FlatDmg, aiCannon.At = x.a4, at
		s.QueueAttackWithSnap(&aiCannon, &x.stats, c.Base.Level, 0, particle, desolation, c2)
		c4(0)
		if cons >= 6 {
			aiC6.FlatDmg, aiC6.At = x.a4, at
			s.QueueAttackWithSnap(&aiC6, &x.stats, c.Base.Level, 50, particle, desolation, c2)
		}
	})
	fire := flat.Fn(func(i int) {
		x := &st.cannons[i]
		ns.Consume(ns.Points())
		ai := aiCannon
		c.Snapshot(&ai, &x.stats)
		s.After(hide, 0, x.blind)
		s.After(land, i, x.travel)
	})
	a4 := func() float64 {
		if asc < 4 || !c.StatusIsActive(a4K) {
			return 0
		}
		n := st.a4
		st.a4 = 0
		c.DeleteStatus(a4K)
		return 3.2 * float64(n) * c.TotalAtk()
	}
	c.Skill = func(p flat.Params) flat.Anim {
		fr, wait := skillFrames, 0
		first := action.ActionBurst
		if !ns.HasBlessing() {
			wait = min(max(p["hold"], 0), 301)
			if wait > 0 {
				wait--
			}
			s.After(bless, 0, skillStart+wait)
		} else {
			if ns.Points() != ns.Max {
				s.Fail(fmt.Errorf("%v: Cannot use Scalespiker Cannon with %v Nightsoul points, should be %v", c.Base.Key, ns.Points(), ns.Max))
				return flat.Anim{}
			}
			st.cannon = (st.cannon + 1) % len(st.cannons)
			x := &st.cannons[st.cannon]
			x.travel = scalespikerDefaultTravel
			if v, ok := p["travel"]; ok {
				x.travel = v
			}
			wait, x.blind = scalespikerReleases[0], blindSpotAppearanceDelays[0]
			if hold := min(p["hold"], 181); hold > 0 {
				wait, x.blind = scalespikerReleases[1]+hold-1, blindSpotAppearanceDelays[1]
			}
			x.a4 = a4()
			c.QueueTask(fire, st.cannon, wait+pointsConsumptionsDelay)
			fr, first = scalespikerFrames, action.ActionAttack
		}
		return flat.Anim{
			Fn:     func(next action.Action) int { return fr[next] + wait },
			Length: fr[action.InvalidAction] + wait, CanQueue: fr[first] + wait, State: action.SkillState,
		}
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hail to the Almighty Dragonlord (Skill DMG)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ExtraTag:   attacks.AttackTagNightsoul,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4)),
	}
	aiBreath := aiBurst
	aiBreath.Abil, aiBreath.Mult = "Hail to the Almighty Dragonlord (Dragon Breath DMG)", dragonBreath[c.TalentBurst()]
	aiBreath.HitlagFactor, aiBreath.IsDeployable = 0.05, true
	aiBreath.At = s.Pattern(combat.NewBoxHitOnTarget(s.Target(), nil, 1, 10))
	var breath flat.Fn
	breath = func(arg int) {
		step, src := arg&7, arg>>3
		if st.ajaw != src || !c.StatusIsActive(ajawK) {
			return
		}
		if step == 7 {
			c.DeleteStatus(ajawK)
			return
		}
		s.QueueAttack(&aiBreath, 0, 0)
		s.After(breath, arg+1, ajawHitmarks[s.Rand.Intn(2)])
	}
	c.Burst = func(flat.Params) flat.Anim {
		st.ajaw = s.F
		c.AddStatus(ajawK, ajawDuration, false)
		if n := ns.Duration(); ns.HasBlessing() && n > 0 {
			ns.SetExitTimer(n + 1.7*60)
		}
		s.QueueAttack(&aiBurst, burstHitMark, burstHitMark)
		s.After(breath, s.F<<3|1, ajawFirstHitmark)
		c.ConsumeEnergy(consumeEnergyDelay)
		c.SetCDWithDelay(action.ActionBurst, 18*60, cdStart)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagBurningDamage && h.AttackTag != attacks.AttackTagBurgeon {
					return
				}
				if s.EnemyStatusIsActive(desolate) && !c.StatusIsActive(a1ICD) {
					ns.Generate(7)
					c.AddStatus(a1ICD, 0.8*60, false)
				}
			})
		}
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) {
				if !c.StatusIsActive(a4K) {
					st.a4 = 0
				}
				st.a4 = min(st.a4+1, 2)
				c.AddStatus(a4K, 15*60, true)
			})
		}
		if cons >= 1 {
			c.AddAttackMod(s.Key("kinich-c1"), -1, false, func(h *flat.Hit) {
				if h.Abil == aiCannon.Abil || h.Abil == c6Abil {
					h.Stats[attributes.CD] += 1
				}
			})
		}
		c4(0)
		s.OnSwap(func(int, int) {
			if ns.HasBlessing() {
				ns.Exit()
			}
		})
	}
}
