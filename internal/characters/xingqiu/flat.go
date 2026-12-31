package xingqiu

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

func init() { flat.RegisterChar(keys.Xingqiu, newFlat, "9e2ec38dfd5e2d29") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 7
	st := flat.Keep(s, &struct {
		numSwords     int
		nextRegen     bool
		orbitalActive bool
		c2At          int // frame of the last wave's shred
	}{c2At: -1})

	var (
		rain    = s.Key(burstKey)
		rainICD = s.Key(burstICDKey)
		orbital = s.Key(orbitalKey)
		partICD = s.Key(particleICDKey)
		c2Key   = s.Key("xingqiu-c2")
		cons    = c.Cons
	)

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			box := attackHitboxes[n][i]
			offset := info.Point{Y: attackOffsets[n][i]}
			ap := combat.NewCircleHitOnTarget(s.Player(), offset, box[0])
			if n == 3 || (n == 4 && i == 0) {
				ap = combat.NewBoxHitOnTarget(s.Player(), offset, box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				ICDGroup:           attacks.ICDGroupDefault,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagHaltFrames:   attackHitlagHaltFrames[n] * 60,
				HitlagFactor:       0.01,
				CanBeDefenseHalted: true,
				At:                 s.Pattern(ap),
			})
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(hit, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for _, mult := range ca {
		charges = append(charges, flat.Info{
			Abil:       "Charge",
			ActorIndex: c.Index,
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.2)),
		})
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// orbital
	aiOrbital := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Xingqiu Orbital",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1.2)),
	}
	var orbit flat.Fn
	orbit = func(int) {
		if !c.StatusIsActive(orbital) {
			st.orbitalActive = false
			return
		}
		c.QueueTask(orbit, 0, 135)
		s.QueueAttack(&aiOrbital, -1, 1)
	}
	applyOrbital := func(dur, delay int) {
		if !st.orbitalActive {
			c.QueueTask(orbit, 0, delay)
			st.orbitalActive = true
		}
		c.AddStatus(orbital, dur, true)
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1*60, true)
		s.QueueParticle(5, attributes.Hydro, c.ParticleDelay)
	}
	var skills [2][2]flat.Info // under the burst, hit
	for i, v := range rainscreen {
		offset := info.Point{Y: skillOffsets[i]}
		ap := combat.NewCircleHitOnTarget(s.Player(), offset, skillHitboxes[i][0])
		if i == 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), offset, skillHitboxes[i][0], skillHitboxes[i][1])
		}
		skills[0][i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("%v %v", skillAbilName, i),
			AttackTag:          attacks.AttackTagElementalArt,
			ICDTag:             attacks.ICDTagNone,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Hydro,
			Durability:         25,
			HitlagHaltFrames:   0.02 * 60,
			HitlagFactor:       0.01,
			CanBeDefenseHalted: true,
			Mult:               v[c.TalentSkill()],
			At:                 s.Pattern(ap),
		}
		skills[1][i] = skills[0][i]
		if cons >= 4 {
			skills[1][i].Mult *= 1.5
		}
	}
	skillHit := flat.Fn(func(x int) { s.QueueAttack(&skills[x>>1][x&1], 0, 0, particle) })
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p { // gcsim no longer reads it, old scripts still say it
			if a != action.ActionSkill && a != action.ActionBurst || k != "orbital" {
				flat.Refuse("%v of %v of xingqiu", k, a)
			}
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		up := 0
		if c.StatusIsActive(rain) {
			up = 2
		}
		for i, m := range skillHitmarks {
			c.QueueTask(skillHit, up|i, m)
		}
		applyOrbital(15*60, 43)
		c.SetCDWithDelay(action.ActionSkill, 21*60, 10)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiRain := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Guhua Sword: Raincutter",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.5)),
	}
	shred := flat.Fn(func(int) { s.AddResistMod(c2Key, 4*60, attributes.Hydro, -0.15) })
	var c2cb flat.CB
	if cons >= 2 {
		// the swords of a wave land together, only the first one counts
		c2cb = func(*flat.Hit) {
			if st.c2At == s.F {
				return
			}
			st.c2At = s.F
			s.After(shred, 0, 1)
		}
	}
	c6cb := func(*flat.Hit) { c.AddEnergy(3) }
	wave := func() {
		ai := aiRain
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		for i := range st.numSwords {
			if i == 0 && st.nextRegen {
				s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 20, c2cb, c6cb)
				continue
			}
			s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 20, c2cb)
		}
		switch st.numSwords {
		case 3:
			st.numSwords, st.nextRegen = 2, false
			if cons >= 6 {
				st.numSwords, st.nextRegen = 5, true
			}
		case 2:
			st.numSwords, st.nextRegen = 3, false
		case 5:
			st.numSwords, st.nextRegen = 2, false
		}
		c.AddStatus(rainICD, 60, true)
	}
	dur := 15 * 60
	if cons >= 2 {
		dur += 3 * 60
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.AddStatus(rain, dur+33, true)
		applyOrbital(dur, burstHitmark)
		st.numSwords = 2
		st.nextRegen = false
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(3)
		return flat.AbilAnim(burstFrames, burstHitmark, action.BurstState)
	}

	return func() {
		if c.Base.Ascension >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("xingqiu-a4"), Dur: -1, Stat: attributes.HydroP, Val: 0.2})
		}
		s.Minazuki(c, rain, rainICD, 60, wave, func(a *flat.Char) int { return a.N0Xingqiu }, false)
	}
}
