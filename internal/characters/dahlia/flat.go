package dahlia

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Dahlia, newFlat, "d28873b1ce3a36ea") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons, asc := c.Cons, c.Base.Ascension
	if asc < 4 { // the burst writes to a buff that only a4 makes
		flat.Refuse("dahlia below ascension 4: his burst breaks gcsim")
	}
	st := flat.Keep(s, &struct {
		shield       bool // one that he still counts as his
		left, stacks int  // benisons to come and those at hand
		hits         int
		speed        float64
	}{})
	var (
		favor    = s.Key(burstFavonianFavor)
		hitICD   = s.Key(normalAttackStackIcd)
		partICD  = s.Key(particleICDKey)
		a1ICD    = s.Key(benisonStackGenerationIcd)
		speedKey = s.Key(attackSpeedKey)
		c2       = s.Key(c2Key)
		c6ICD    = s.Key(c6Icd)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "short_hold" {
				flat.Refuse("dahlia %v[%v]", a, k)
			}
		}
	}

	// attack
	hit := func(abil string, tag attacks.AttackTag, icd attacks.ICDTag, strike attacks.StrikeType, ele attributes.Element, mult float64, at info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			ICDTag:     icd,
			StrikeType: strike,
			Element:    ele,
			Durability: 25,
			Mult:       mult,
			At:         s.Pattern(at),
		}
	}
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			ai := hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeSlash, attributes.Physical, mult[c.TalentAttack()],
				combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]))
			ai.HitlagFactor = 0.01
			ai.HitlagHaltFrames = attackHitlagHaltFrame[n][i] * 60
			ai.CanBeDefenseHalted = true
			normals[n] = append(normals[n], ai)
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(strike, n<<1|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [2]flat.Info
	for i := range charges {
		charges[i] = hit(fmt.Sprintf("Charge %v", i), attacks.AttackTagExtra, attacks.ICDTagNormalAttack, attacks.StrikeTypeSlash, attributes.Physical, charge[i][c.TalentAttack()],
			combat.NewCircleHitOnTarget(s.Player(), nil, 2.2))
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	aiSkill := hit("Immersive Ordinance", attacks.AttackTagElementalArt, attacks.ICDTagNone, attacks.StrikeTypeDefault, attributes.Hydro, skill[c.TalentSkill()],
		combat.NewCircleHitOnTarget(s.Player(), nil, 3))
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.5*60, true)
			s.QueueParticle(3, attributes.Hydro, c.ParticleDelay)
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		h := 0
		if p["short_hold"] != 0 {
			h = 1
		}
		s.QueueAttack(&aiSkill, skillHitmarks[h], skillHitmarks[h], particle)
		c.SetCDWithDelay(action.ActionSkill, 9*60, skillCDStarts[h])
		return flat.AbilAnim(skillFrames[h], skillFrames[h][action.ActionJump], action.SkillState)
	}

	// shield
	part, plain := burstShieldPP[c.TalentBurst()], burstShieldFlat[c.TalentBurst()]
	var regen func(delay int)
	damaged := func(_ float64, holds bool) {
		if !holds {
			regen(burstShieldRegenerated)
		}
	}
	raise := func() {
		st.shield = true
		s.AddShield(flat.Shield{
			Type: shield.DahliaBurst, Owner: c.Index, Target: -1, Ele: attributes.Hydro,
			HP:      part*c.MaxHP() + plain,
			Expires: 1 << 29, // the end of the favor takes it away
			Damaged: damaged,
		})
	}
	c2Bonus := func() float64 {
		if s.ShieldOf(shield.DahliaBurst) != nil {
			return 0.25
		}
		return 0
	}
	again := flat.Fn(func(int) {
		st.stacks--
		raise()
		if cons >= 2 {
			s.AddShieldBonusMod(c2, 12*60, c2Bonus)
		}
	})
	regen = func(delay int) {
		if st.stacks > 0 && c.StatusDuration(favor) >= delay {
			s.After(again, 0, delay)
		}
	}
	benison := func(n int) {
		if st.left <= 0 {
			return
		}
		n = min(n, st.left)
		st.left -= n
		st.stacks += n
		if cons >= 1 {
			c.AddEnergy(2.5 * float64(n))
		}
		if s.ShieldOf(shield.DahliaBurst) == nil {
			regen(burstShieldAfterBenisonStack)
		}
	}

	// attack speed
	fast := 0.0
	if cons >= 6 {
		fast = 0.1
	}
	var speed flat.Fn
	speed = func(who int) {
		if s.Active() != who {
			return
		}
		st.speed = min(c.MaxHP()*0.001*0.005, 0.2) + fast
		s.Chars[who].QueueTask(speed, who, 0.5*60)
	}
	speedMod := flat.StatMod{Key: speedKey, Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
		if !s.StartsNormal() || !c.StatusIsActive(favor) {
			return 0
		}
		return st.speed
	}}

	// burst
	aiBurst := hit("Radiant Psalter", attacks.AttackTagElementalBurst, attacks.ICDTagNone, attacks.StrikeTypeDefault, attributes.Hydro, burst[c.TalentBurst()],
		combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.8}, 5.5))
	aiBurst.Durability = 50
	favorDur := 12 * 60
	if cons >= 4 {
		favorDur += 3 * 60
	}
	over := flat.Fn(func(int) {
		x := s.ShieldOf(shield.DahliaBurst)
		if x == nil || !st.shield {
			return
		}
		x.Expires = s.F + 1
		st.shield = false
	})
	begin := flat.Fn(func(int) {
		c.AddStatus(favor, favorDur, true)
		c.QueueTask(over, 0, favorDur)
		raise()
		speed(s.Active())
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.left, st.stacks, st.hits = benisonMaxGenerate, 0, 0
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCDWithDelay(action.ActionBurst, 15*60, burstCDStart)
		c.ConsumeEnergy(burstEnergyDrain)
		s.After(begin, 0, burstShieldInitial)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag != attacks.AttackTagNormal || h.ActorIndex != s.Active() || !c.StatusIsActive(favor) || c.StatusIsActive(hitICD) || st.left == 0 {
				return
			}
			if st.hits++; st.hits == 4 {
				benison(1)
				st.hits = 0
			}
			c.AddStatus(hitICD, 0.05*60, true)
		})
		s.OnReact(func(*flat.Hit) {
			if c.StatusIsActive(favor) && !c.StatusIsActive(a1ICD) {
				c.AddStatus(a1ICD, 8*60, true)
				benison(2)
			}
		}, flat.Freeze)
		s.OnSwap(func(prev, next int) {
			if !c.StatusIsActive(favor) {
				return
			}
			s.Chars[prev].DeleteStatMod(speedKey)
			if x := s.Chars[next]; !x.StatModIsActive(speedKey) {
				x.AddStatMod(speedMod)
			}
			speed(next)
		})
		if cons >= 6 {
			s.OnHPDrain(func(d flat.Drained) {
				if d.Amount <= 0 || !c.StatusIsActive(favor) || c.StatusIsActive(c6ICD) {
					return
				}
				if x := s.ActiveChar(); x.HPRatio() <= 0 {
					x.SetHP(x.MaxHP())
					c.AddStatus(c6ICD, 15*60*60, true)
				}
			})
		}
	}
}
