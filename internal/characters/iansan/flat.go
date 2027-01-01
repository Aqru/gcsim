package iansan

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Iansan, newFlat, "26570cc33d5050e2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	c.FreeCharge = true // see Invalid
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src, burstSrc int
		particles     bool
		atk, overflow float64
		a1            bool // a1 gives more points
		c1            float64
		c4            int
		c4Done        bool
	}{})
	var (
		ns      = c.NewNightsoul()
		fast    = s.Key(fastSkill)
		inBurst = s.Key(burstStatus)
		buff    = s.Key(burstBuffStatus)
		a1      = s.Key(a1Key)
		a1ICD   = s.Key(a1ICDKey)
		a4      = s.Key(a4Key)
		a4ICD   = s.Key(a4ICDKey)
		c1ICD   = s.Key(c1ICDKey)
		c2      = s.Key(c2Key)
		c6      = s.Key(c6Key)
	)
	ns.Max = 54
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("iansan %v%v", a, p)
		}
	}
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && c.NormalCounter == 0 && !c.StatusIsActive(fast) {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && c.StatusIsActive(fast) {
			return 0
		}
		return -1
	}

	// nightsoul
	exit := func() {
		st.src, st.burstSrc = -1, -1
		ns.ExitBlessing()
		ns.Clear()
		c.DeleteStatus(inBurst)
		c.DeleteStatMod(a1)
	}
	ns.Exit = exit
	spend := func(v float64) {
		ns.Consume(v)
		if cons >= 1 && !c.StatusIsActive(c1ICD) {
			if st.c1 += v; st.c1 >= 6 {
				c.AddEnergy(15)
				c.AddStatus(c1ICD, 18*60, true)
				st.c1 = 0
			}
		}
		if ns.Points() <= 0.2 {
			exit()
		}
	}
	var drain flat.Fn
	drain = func(src int) {
		if st.src != src {
			return
		}
		spend(0.6)
		if ns.Points() > 0.2 {
			c.QueueTask(drain, src, 6)
		}
	}
	enter := func(points float64) {
		st.src = s.F
		ns.Enter(points, 16*60)
		c.QueueTask(drain, s.F, 6)
	}

	// attack
	hit := func(abil string, tag attacks.AttackTag, strike attacks.StrikeType, ele attributes.Element, mult float64, at info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex:   c.Index,
			Abil:         abil,
			AttackTag:    tag,
			StrikeType:   strike,
			Element:      ele,
			Durability:   25,
			HitlagFactor: 0.01,
			Mult:         mult,
			At:           s.Pattern(at),
		}
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.StrikeTypeSlash, attributes.Physical, attack[n][c.TalentAttack()], ap)
		normals[n].ICDTag = attacks.ICDTagNormalAttack
		normals[n].HitlagHaltFrames = attackHitlagHaltFrame[n] * 60
		normals[n].CanBeDefenseHalted = attackDefHalt[n]
		if n == 2 {
			normals[n].PoiseDMG = 59.896
			normals[n].StrikeType = attacks.StrikeTypeBlunt
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(fast) {
			return c.Charge(p)
		}
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	thrust := combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)
	aiCharge := hit("Charged Attack", attacks.AttackTagExtra, attacks.StrikeTypeSpear, attributes.Physical, charge[c.TalentAttack()], thrust)
	aiCharge.ICDTag = attacks.ICDTagExtraAttack
	aiCharge.ICDGroup = attacks.ICDGroupPoleExtraAttack
	aiCharge.CanBeDefenseHalted = true
	aiCharge.IsDeployable = true
	aiSwift := hit("Swift Stormflight", attacks.AttackTagExtra, attacks.StrikeTypeBlunt, attributes.Electro, swift[c.TalentAttack()],
		combat.NewCircleHitOnTargetFanAngle(s.Target(), info.Point{Y: 0.5}, 2.5, 360))
	aiSwift.ExtraTag = attacks.AttackTagNightsoul
	aiSwift.PoiseDMG = 120
	aiSwift.ICDGroup = attacks.ICDGroupPoleExtraAttack
	aiSwift.IgnoreInfusion = true
	aiSwift.HitlagHaltFrames = 0.05 * 60
	a1ATK := 0.2
	if asc < 1 { // C2 still adds the buff, but it is empty
		a1ATK = 0
	}
	giveA1 := func() {
		c.AddStatMod(flat.StatMod{Key: a1, Dur: 15 * 60, Hitlag: true, Stat: attributes.ATKP, Val: a1ATK})
	}
	var onA1 flat.CB
	if asc >= 1 {
		onA1 = func(*flat.Hit) { giveA1() }
	}
	c.Charge = func(flat.Params) flat.Anim {
		if ns.HasBlessing() || c.StatusIsActive(fast) {
			c.DeleteStatus(fast)
			s.QueueAttack(&aiSwift, swiftHitmark, swiftHitmark, onA1)
			return flat.AbilAnim(swiftFrames, swiftFrames[action.ActionBurst], action.ChargeAttackState)
		}
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// dash, jump
	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() {
			spend(10)
		}
		return dash(p)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		if ns.HasBlessing() && s.State() == action.DashState {
			spend(6)
		}
		return jump(p)
	}

	// skill
	aiSkill := hit("Thunderbolt Rush", attacks.AttackTagElementalArt, attacks.StrikeTypeSpear, attributes.Electro, skill[c.TalentSkill()], thrust)
	aiSkill.ExtraTag = attacks.AttackTagNightsoul
	aiSkill.CanBeDefenseHalted = true
	aiSkill.IsDeployable = true
	particle := func(*flat.Hit) {
		if !st.particles {
			st.particles = true
			s.QueueParticle(4, attributes.Electro, c.ParticleDelay)
		}
	}
	full := flat.Fn(func(int) { enter(ns.Max) })
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		c.AddStatus(fast, 5*60, true)
		s.After(full, 0, 3)
		st.particles = false
		c.SetCD(action.ActionSkill, 16*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst; nobody moves in a fight the package accepts, so moving gives no points
	aiBurst := hit("The Three Principles of Power", attacks.AttackTagElementalBurst, attacks.StrikeTypeBlunt, attributes.Electro, burst[c.TalentBurst()],
		combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	aiBurst.ExtraTag = attacks.AttackTagNightsoul
	aiBurst.PoiseDMG = 180
	aiBurst.HitlagHaltFrames = 0.02 * 60
	aiBurst.HitlagFactor = 0.05
	some := flat.Fn(func(int) {
		if ns.HasBlessing() {
			ns.Generate(15)
		} else {
			enter(15)
		}
	})
	most := maxATK[c.TalentBurst()]
	var update flat.Fn
	update = func(src int) {
		if st.burstSrc != src {
			return
		}
		if !c.StatusIsActive(inBurst) {
			st.atk = 0
			return
		}
		rate := highATK
		if ns.Points() < 42 {
			rate = lowATK * ns.Points()
		}
		st.atk = min(c.NonExtraAtk()*rate, most)
		c.QueueTask(update, src, 0.3*60)
	}
	points := func() float64 {
		v := 0.0
		if asc >= 1 && c.StatModIsActive(a1) {
			v = 1
			if st.a1 {
				st.a1 = false
				v = 4
			}
		}
		if cons >= 4 {
			x := st.overflow * 0.5
			if st.c4 > 0 {
				x += 4.0
				st.c4--
			}
			v += x
		}
		return v
	}
	onC6 := func(h *flat.Hit) { h.Stats[attributes.DmgP] += 0.25 }
	var restore flat.Fn
	restore = func(src int) {
		if st.burstSrc != src {
			return
		}
		if !c.StatusIsActive(inBurst) {
			st.c4 = 0
			return
		}
		v := points()
		st.overflow = max(ns.Points()+v-ns.Max, 0.0)
		if st.overflow > 0 && cons >= 6 {
			s.ActiveChar().AddAttackMod(c6, 3*60, true, onC6)
		}
		if v > 0 {
			ns.Generate(v)
		}
		if v >= 1 && c.StatusIsActive(a4) && !c.StatusIsActive(a4ICD) {
			s.Heal(c.Index, s.Active(), c.TotalAtk()*0.6, c.Stat(attributes.Heal))
			c.AddStatus(a4ICD, 2.8*60, true)
		}
		s.After(restore, src, 60)
	}
	burstDur := 12 * 60
	if cons >= 6 {
		burstDur += 3 * 60
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		s.After(some, 0, 40)
		if cons >= 2 {
			giveA1()
		}
		st.c4, st.c4Done = 0, false
		c.AddStatus(inBurst, burstDur, true)
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(6)
		st.burstSrc = s.F
		update(s.F)
		s.After(restore, s.F, 60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		for i, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: buff, Dur: -1, Extra: true, Stat: attributes.ATK, Fn: func() float64 {
				if s.Active() != i || !c.StatusIsActive(inBurst) {
					return 0
				}
				return st.atk
			}})
		}
		if asc >= 1 {
			more := func(char int, _ float64) {
				if char != s.Active() || !c.StatModIsActive(a1) || c.StatusIsActive(a1ICD) {
					return
				}
				c.AddStatus(a1ICD, 2.8*60, true)
				st.a1 = true
			}
			s.OnNightsoulGenerate(more)
			s.OnNightsoulConsume(more)
		}
		if asc >= 4 {
			s.OnNightsoulBurst(func(*flat.Hit) { c.AddStatus(a4, 10*60, true) })
		}
		if cons >= 2 && asc >= 1 {
			for i, x := range s.Chars {
				if i == c.Index {
					continue
				}
				x.AddStatMod(flat.StatMod{Key: c2, Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
					if s.Active() != i || !c.StatModIsActive(a1) {
						return 0
					}
					return 0.3
				}})
			}
		}
		if cons >= 4 {
			s.OnUse(action.ActionBurst, func() {
				if c.StatusIsActive(inBurst) && s.Active() != c.Index && !st.c4Done {
					st.c4, st.c4Done = 2, true
				}
			})
		}
	}
}
