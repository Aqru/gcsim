package sethos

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

func init() { flat.RegisterChar(keys.Sethos, newFlat, "2b77126f991e06ad") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 5, 4
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		cast, refunded int // frames of the last skill and of the last one that gave energy back
		a4             int
		dusk           bool    // the normal attack that goes on has shot a Dusk Bolt
		duskEM         float64 // what its mastery gives
		aim            struct {
			hold, travel int
			weak         bool
			energy       float64
		}
		shots int
		c6    [8]float64 // energy to give back for the last shots
	}{cast: -2, refunded: -1})
	var (
		burstK    = s.Key(burstBuffKey)
		partICD   = s.Key(skillParticleICDKey)
		a4K       = s.Key(a4Key)
		a4ICD     = s.Key(a4IcdKey)
		consuming = s.Key(c2ConsumingKey)
		regaining = s.Key(c2RegainingKey)
		bursting  = s.Key(c2BurstKey)
		c6ICD     = s.Key(c6IcdKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv2):
			default:
				flat.Refuse("sethos %v[%v=%v]", a, k, v)
			}
		}
	}
	param := func(p flat.Params, k string, usual int) int {
		if v, ok := p[k]; ok {
			return v
		}
		return usual
	}
	c2Stack := func(k flat.Key) {
		if cons >= 2 {
			c.AddStatus(k, c2Dur, true)
		}
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	dist := s.Player().Pos().Sub(s.Target().Pos()).Magnitude()
	pierce := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -dist}, 0.1, 15))
	var normals, dusks [normalHitNum][]flat.Info
	for n := range normals {
		for _, mult := range attack[n] {
			ai := flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         box,
			}
			normals[n] = append(normals[n], ai)
			ai.Abil = fmt.Sprintf("Dusk Bolt %v", n)
			ai.AttackTag, ai.ICDTag = attacks.AttackTagExtra, attacks.ICDTagElementalBurst
			ai.Element, ai.At = attributes.Electro, pierce
			dusks[n] = append(dusks[n], ai)
		}
	}
	shoot := flat.Fn(func(x int) {
		if c.StatusIsActive(burstK) { // stays so for the second arrow of the attack
			st.dusk = true
			st.duskEM = burstEM[c.TalentBurst()] * c.Stat(attributes.EM)
		}
		n, i, travel := x>>1&3, x&1, x>>3
		if !st.dusk {
			s.QueueAttack(&normals[n][i], 0, travel)
			return
		}
		ai := dusks[n][i]
		ai.FlatDmg = st.duskEM
		s.QueueAttack(&ai, 0, travel)
	})
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		st.dusk = false
		travel := param(p, "travel", 10)
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(shoot, travel<<3|n<<1|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// a4
	var a4 flat.Fn
	a4 = func(int) {
		c.AddStatus(a4K, -1, true)
		st.a4 = 0
	}
	var onA4 flat.CB
	if asc >= 4 {
		onA4 = func(*flat.Hit) {
			if !c.StatusIsActive(a4K) {
				return
			}
			if st.a4 == 0 {
				c.AddStatus(a4K, 5*60, true)
				if !c.StatusIsActive(a4ICD) {
					c.AddStatus(a4ICD, a4Icd, true)
					c.QueueTask(a4, 0, a4Icd)
				}
			}
			if st.a4++; st.a4 >= 4 {
				c.DeleteStatus(a4K)
			}
		}
	}
	// c4 needs a second enemy

	var onC6 [8]flat.CB
	if cons >= 6 && asc >= 1 {
		for i := range onC6 {
			onC6[i] = func(*flat.Hit) {
				if !c.StatusIsActive(c6ICD) {
					c.AddStatus(c6ICD, c6IcdDur, true)
					c.AddEnergy(st.c6[i])
				}
			}
		}
	}

	// aim
	var aims [3]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Electro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0], aims[2] = aims[1], aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	aims[2].Abil, aims[2].StrikeType, aims[2].Durability = shadowPierceShotAil, attacks.StrikeTypeDefault, 50
	aims[2].Mult, aims[2].At = shadowpierceAtk[c.TalentAttack()], pierce
	release := flat.Fn(func(int) {
		x := &st.aim
		ai := aims[x.hold]
		ai.HitWeakPoint = x.weak
		if x.hold != attacks.AimParamLv2 {
			s.QueueAttack(&ai, 0, x.travel)
			if asc >= 1 && x.hold == attacks.AimParamLv1 {
				c.AddEnergy(-x.energy * 0.5)
				c2Stack(consuming)
			}
			return
		}
		em := c.Stat(attributes.EM)
		if !x.weak {
			ai.HitlagHaltFrames = 0
		}
		ai.FlatDmg = shadowpierceEM[c.TalentAttack()] * em
		if c.StatusIsActive(a4K) {
			ai.FlatDmg += 7 * em
		}
		if asc >= 1 {
			c.AddEnergy(-x.energy)
			c2Stack(consuming)
		}
		st.shots = (st.shots + 1) % len(st.c6)
		st.c6[st.shots] = x.energy
		s.QueueAttack(&ai, 0, x.travel, onA4, onC6[st.shots])
	})
	c.Aim = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(burstK) {
			s.Fail(fmt.Errorf("%v: Cannot aim while in burst", c.Base.Key))
			return flat.Anim{}
		}
		x := &st.aim
		x.hold = param(p, "hold", attacks.AimParamLv2)
		x.travel = param(p, "travel", 10)
		x.weak = p["weakspot"] == 1
		x.energy = 0
		skip, m := 0, aimedHitmarks[x.hold]
		if asc >= 1 {
			x.energy = min(c.Energy, 20)
			skip = min(int(0.285*x.energy*60), m-startCharge)
		}
		c.QueueTask(release, 0, m-skip)
		fr := aimedFrames[x.hold]
		return flat.Anim{
			Fn:     func(next action.Action) int { return fr[next] - skip },
			Length: fr[action.InvalidAction] - skip, CanQueue: m - skip, State: action.AimState,
		}
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Ancient Rite: Thunderous Roar of Sand",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.5)),
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.5*60, true)
			s.QueueParticle(2, attributes.Electro, c.ParticleDelay)
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		st.cast = s.F
		s.QueueAttack(&aiSkill, 0, 13, particle)
		c.SetCDWithDelay(action.ActionSkill, 8*60, 10)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionWalk], action.SkillState)
	}

	// burst
	c.Burst = func(flat.Params) flat.Anim {
		c.AddStatus(burstK, 8*60, true)
		c2Stack(bursting)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		s.OnReact(func(h *flat.Hit) {
			if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt || st.refunded == st.cast {
				return
			}
			st.refunded = st.cast
			c.AddEnergy(skillEnergyRegen)
			c2Stack(regaining)
		}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.SwirlElectro, flat.Hyperbloom, flat.Quicken, flat.OtherQuicken, flat.Aggravate)
		if asc >= 4 {
			a4(0)
		}
		if cons >= 1 {
			c.AddAttackMod(s.Key("sethos-c1"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagExtra && h.Abil == shadowPierceShotAil {
					h.Stats[attributes.CR] += 0.15
				}
			})
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key(c2Key), Dur: -1, Stat: attributes.ElectroP, Fn: func() float64 {
				n := 0
				for _, k := range [...]flat.Key{consuming, regaining, bursting} {
					if c.StatusIsActive(k) {
						n++
					}
				}
				return 0.15 * float64(min(n, 2))
			}})
		}
		s.OnSwap(func(int, int) { c.DeleteStatus(burstK) })
	}
}
