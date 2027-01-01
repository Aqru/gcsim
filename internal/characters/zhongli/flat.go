package zhongli

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Zhongli, newFlat, "fd172996fbd43802") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons, asc := c.Cons, c.Base.Ascension
	type stele struct {
		src  int // 0 for none
		flat float64
		snap attributes.Stats
	}
	st := flat.Keep(s, &struct {
		shielded, a1 int
		steles       [2]stele
	}{})
	maxSteles := 1
	if cons >= 1 {
		maxSteles = 2
	}
	var (
		partICD = s.Key(particleICDKey)
		res     = []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Cryo, attributes.Electro, attributes.Geo, attributes.Anemo, attributes.Physical, attributes.Dendro}
		resKeys []flat.Key
	)
	for _, e := range res {
		resKeys = append(resKeys, s.Key(fmt.Sprintf("zhongli-%v", e.String())))
	}
	c.Fields = map[string]func() int{"shielded": func() int { return st.shielded }}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "hold_nostele" {
				flat.Refuse("zhongli %v[%v]", a, k)
			}
		}
	}
	a4 := func(x float64) float64 {
		if asc < 4 {
			return 0
		}
		return x * c.MaxHP()
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		var ap info.AttackPattern
		if len(box) == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		} else {
			ap = combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSpear,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n][0] * 60,
			CanBeDefenseHalted: attackDefHalt[n][0],
			At:                 s.Pattern(ap),
		}
		if n == 1 || n == 4 {
			normals[n].StrikeType = attacks.StrikeTypeSlash
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		ai := normals[n]
		ai.FlatDmg = a4(0.0139)
		for _, m := range attackHitmarks[n] {
			s.QueueAttack(&ai, m, m)
		}
		a := c.NormalAnim(attackFrames, attackEarliestCancel[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.06 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		ai := aiCharge
		ai.FlatDmg = a4(0.0139)
		s.QueueAttack(&ai, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// shield
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 7.5), nil) != nil
	shred := flat.Fn(func(int) {
		if st.shielded != 1 || !near {
			return
		}
		for i, e := range res {
			s.AddResistMod(resKeys[i], 60, e, -0.2)
		}
	})
	over := flat.Fn(func(int) { st.shielded, st.a1 = 0, 0 })
	damaged := func(dmg float64, holds bool) {
		if cons >= 6 {
			s.Heal(c.Index, s.Active(), min(0.4*dmg, 0.08*c.MaxHP()), c.Stat(attributes.Heal))
		}
		if !holds {
			over(0)
		}
		if st.a1 < 5 {
			st.a1++
		}
	}
	jade := flat.Fn(func(int) {
		s.AddShield(flat.Shield{
			Type:    shield.ZhongliJadeShield,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Geo,
			HP:      shieldBase[c.TalentSkill()] + shieldPer[c.TalentSkill()]*c.MaxHP(),
			Expires: s.F + 1200,
			Over:    over,
			Damaged: damaged,
		})
		st.shielded, st.a1 = 1, 0
		for i := 0; i <= 1200; i += 18 {
			s.After(shred, 0, i)
		}
	})

	// steles
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1.5*60, true)
		if s.Rand.Float64() < 0.5 {
			s.QueueParticle(1, attributes.Geo, c.ParticleDelay)
		}
	}
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 3}, s.Player().Direction())
	aiStele := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Stone Stele (Initial)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   200,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 2)),
	}
	aiTick := aiStele
	aiTick.Abil = "Stone Stele (Tick)"
	aiTick.PoiseDMG = 0
	aiTick.Durability = 25
	aiTick.Mult = skillTick[c.TalentSkill()]
	aiTick.At = s.Pattern(combat.NewBoxHitOnTarget(info.CalcOffsetPoint(pos, info.Point{Y: -4}, s.Player().Direction()), nil, 8, 8))
	site := s.NewSite(pos, s.Player().Direction())
	// a moondrift in reach of a stele strikes with it
	var drifts []*flat.Pattern
	if s.LunarCrystallizes() {
		for _, at := range s.MoondriftPos() {
			if at.Sub(pos).MagnitudeSquared() <= 8*8 {
				drifts = append(drifts, s.NewSite(at, s.Target().Direction()).Around)
			}
		}
	}
	find := func(src int) *stele {
		for i := range st.steles {
			if x := &st.steles[i]; x.src == src {
				return x
			}
		}
		return nil
	}
	steles := func() int { return s.CountConstructs(construct.GeoConstructZhongliSkill) }
	fallen := flat.Fn(func(src int) { find(src).src = 0 })
	lvl := c.Base.Level
	var resonance flat.Fn
	resonance = func(src int) {
		x := find(src)
		if x == nil {
			return
		}
		ai := aiTick
		ai.FlatDmg = x.flat
		near := s.Moondrifts() > 0 // before this very hit makes some
		s.QueueAttackWithSnap(&ai, &x.snap, lvl, 0, particle)
		for _, y := range s.Constructs() {
			if y.Type != construct.GeoConstructZhongliSkill && y.At.Pos.Sub(pos).MagnitudeSquared() <= 64 {
				ai.At = y.At.Around
				s.QueueAttackWithSnap(&ai, &x.snap, lvl, 0, particle)
			}
		}
		if near {
			for _, ai.At = range drifts {
				s.QueueAttackWithSnap(&ai, &x.snap, lvl, 0, particle)
			}
		}
		s.After(resonance, src, 120)
	}
	build := flat.Fn(func(dur int) {
		ai := aiStele
		ai.FlatDmg = a4(0.019)
		s.QueueAttack(&ai, 0, 0, particle)
		// at the limit the newest one goes, which frees its place
		s.Build(flat.Construct{Type: construct.GeoConstructZhongliSkill, Key: s.F, Expiry: s.F + dur, At: site, Over: fallen}, steles() == maxSteles)
		x := find(0)
		*x = stele{src: s.F, flat: ai.FlatDmg}
		if dur < 120 {
			return
		}
		tick := aiTick
		c.Snapshot(&tick, &x.snap)
		s.After(resonance, s.F, 120)
	})

	// skill
	aiHold := aiStele
	aiHold.Abil = "Stone Stele (Hold)"
	aiHold.PoiseDMG = 142.9
	aiHold.Durability = 25
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	c.Skill = func(p flat.Params) flat.Anim {
		dur := 1860
		if p["hold_nostele"] > 0 {
			dur = 1
		}
		if p["hold"] <= 0 && dur != 1 {
			s.After(build, dur, skillPressHimark)
			c.SetCDWithDelay(action.ActionSkill, 240, 22)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionDash], action.SkillState)
		}
		ai := aiHold
		ai.FlatDmg = a4(0.019)
		s.QueueAttack(&ai, 0, skillHoldHitmark)
		if steles() < maxSteles {
			s.After(build, dur, skillHoldHitmark)
		}
		s.After(jade, 0, skillHoldHitmark)
		c.SetCDWithDelay(action.ActionSkill, 720, 47)
		return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
	}

	// burst
	r := 7.5
	if cons >= 4 {
		r = 9
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Planet Befall",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   500,
		Element:    attributes.Geo,
		Durability: 100,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 5}, r)),
	}
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.FlatDmg = a4(0.33)
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		if cons >= 2 {
			jade(0)
		}
		c.SetCD(action.ActionBurst, 720)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	a1 := s.Key("zhongli-a1")
	return func() {
		if asc >= 1 {
			s.AddShieldBonusMod(a1, -1, func() float64 {
				if st.shielded == 0 {
					return 0
				}
				return float64(st.a1) * 0.05
			})
		}
	}
}
