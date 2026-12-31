package layla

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

func init() { flat.RegisterChar(keys.Layla, newFlat, "34ff27714b4d76cb") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a1, stars        int
		shooting         bool
		second           bool // whose turn it is of the two icds of particles
		onParticle       int  // that of the stars that fly now
		tickSrc, shotSrc int
	}{tickSrc: -1, shotSrc: -1})
	slugs := flat.Keep(s, &flat.Slots{})
	var (
		skillICD = s.Key(starSkillIcd)
		burstICD = s.Key(starBurstIcd)
		c4       = s.Key(c4Key)
		status   = s.PublicStatus("laylaburst")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionBurst || k != "travel" || v < 0 {
				flat.Refuse("layla %v[%v=%v]", a, k, v)
			}
		}
	}
	if s.Ref.Combat.ClosestEnemyWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10), nil) == nil ||
		s.Ref.Combat.ClosestEnemyWithinArea(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 12), nil) == nil {
		flat.Refuse("layla out of reach")
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		at := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, attackHitboxes[n][0])
		if n > 0 {
			at = combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, attackHitboxes[n][0], attackHitboxes[n][1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               auto[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(at),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges [2]flat.Info
	for i, mult := range charge {
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult[c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.3}, 2.8)),
		}
	}
	charges[1].HitlagFactor, charges[1].HitlagHaltFrames, charges[1].CanBeDefenseHalted = 0.01, 0.06*60, true
	c.Charge = func(flat.Params) flat.Anim {
		for i, m := range chargeHitmarks {
			s.QueueAttack(&charges[i], m, m)
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionJump], action.ChargeAttackState)
	}

	// night stars
	var onParticle [2]flat.CB
	for i, k := range [...]string{particleICD1Key, particleICD2Key} {
		icd := s.Key(k)
		onParticle[i] = func(*flat.Hit) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 3.5*60, false)
			count := 1.0
			if s.Rand.Float64() < 0.33 {
				count = 2
			}
			s.QueueParticle(count, attributes.Cryo, c.ParticleDelay)
		}
	}
	aiStar := flat.Info{
		ActorIndex: c.Index,
		Abil:       shootingStarsAbil,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupLayla,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       starDmg[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	var onC2 flat.CB
	if cons >= 2 {
		onC2 = func(*flat.Hit) { c.AddEnergy(1) }
	}
	shielded := func() bool { return s.ShieldOf(shield.LaylaSkill) != nil }
	var tick, look, shoot flat.Fn
	add := func(count int, icd flat.Key, dur int) {
		if st.shooting || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, dur, false)
		st.a1 = min(st.a1+1, 4)
		st.stars = min(count+st.stars, 4)
		if st.stars == 4 {
			st.shooting = true
			st.shotSrc = s.F
			st.onParticle = 0
			if st.second {
				st.onParticle = 1
			}
			st.second = !st.second
			s.After(look, s.F, 0.1*60)
		}
	}
	const byItself, bySlug = 0.3 * 60, 0.5 * 60 // icds of new stars
	look = func(src int) {
		if st.shotSrc == src && st.shooting {
			s.After(shoot, src, 0.5*60)
		}
	}
	interval := 1.5 * 60
	if cons >= 6 {
		interval = 1.5 * 0.8 * 60
	}
	// waits starts to count the time to the next star
	waits := func(src int) {
		if shielded() {
			c.QueueTask(tick, src, int(interval))
		}
	}
	tick = func(src int) {
		if st.tickSrc != src || !shielded() {
			return
		}
		add(1, skillICD, byItself)
		c.QueueTask(tick, src, int(interval))
	}
	shoot = func(src int) {
		if st.shotSrc != src || !st.shooting {
			return
		}
		if st.stars == 4 && cons >= 4 {
			for _, x := range s.Chars {
				x.AddStatus(c4, 3*60, true)
			}
		}
		ai := aiStar
		if asc >= 4 {
			ai.FlatDmg = 0.015 * c.MaxHP()
		}
		s.QueueAttack(&ai, 0, starsTravel[len(starsTravel)-st.stars], onC2, onParticle[st.onParticle])
		st.stars--
		if st.stars != 0 {
			s.After(shoot, src, 0.45*60)
			return
		}
		st.shooting = false
		st.tickSrc = s.F
		waits(s.F)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Nights of Formal Focus",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.5)),
	}
	unshield := func() {
		if !st.shooting {
			st.stars = 0
		}
		st.a1 = 0
	}
	curtain := flat.Shield{
		Type: shield.LaylaSkill, Owner: c.Index, Target: -1, Ele: attributes.Cryo,
		Over: func(int) { unshield() },
		Damaged: func(_ float64, holds bool) {
			if !holds {
				unshield()
			}
		},
	}
	cover := flat.Fn(func(int) {
		if x := s.ShieldOf(shield.LaylaSkill); x != nil {
			x.Expires = s.F + 12*60
		} else {
			x := curtain
			x.HP = shieldBase[c.TalentSkill()] + shieldPer[c.TalentSkill()]*c.MaxHP()
			if cons >= 1 {
				x.HP *= 1.2
			}
			x.Expires = s.F + 12*60
			s.AddShield(x)
		}
		s.ApplySelfInfusion(attributes.Cryo, 25, 0.1*60)
		st.tickSrc = s.F
		waits(s.F)
	})
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSkill, 0, skillHitmark)
		c.QueueTask(cover, 0, 19)
		c.SetCDWithDelay(action.ActionSkill, 12*60, 19)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionAttack], action.SkillState)
	}

	// burst
	aiSlug := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Starlight Slug",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1.5)),
	}
	onSlug := func(*flat.Hit) {
		if shielded() {
			add(1, burstICD, bySlug)
		}
	}
	slug := flat.Fn(func(arg int) {
		ai := aiSlug
		ai.FlatDmg = slugs.Get(arg & 255)
		s.QueueAttack(&ai, tickRelease, tickRelease+arg>>8, onSlug)
	})
	c.Burst = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = tickTravel
		}
		arg := slugs.Put(burst[c.TalentBurst()]*c.MaxHP()) | travel<<8
		s.StatusAdd(status, 12*60+burstStart)
		for delay := burstStart; delay < 12*60+burstStart; delay += 90 {
			s.After(slug, arg, delay)
		}
		c.SetCD(action.ActionBurst, 12*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	s.OnReady(func() {
		for _, x := range s.Chars {
			if x.Base.Key == keys.Jean && s.StellarSwirls() {
				flat.Refuse("layla's cryo on the player in the wind of jean's burst with stellar swirl")
			}
		}
	})
	return func() {
		s.OnUse(action.ActionSkill, func() {
			if shielded() {
				add(2, skillICD, byItself)
			}
		})
		if asc >= 1 {
			s.AddShieldBonusMod(s.Key("layla-a1"), -1, func() float64 {
				if !shielded() {
					return 0
				}
				return float64(st.a1) * 0.06
			})
		}
		if cons >= 4 {
			spent := flat.Fn(func(i int) { s.Chars[i].DeleteStatus(c4) })
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || !s.Chars[h.ActorIndex].StatusIsActive(c4) {
					return
				}
				h.FlatDmg += 0.05 * c.MaxHP()
				c.QueueTask(spent, h.ActorIndex, 0.05*60)
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key("layla-c6"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst || h.Abil == shootingStarsAbil {
					h.Stats[attributes.DmgP] += 0.4
				}
			})
		}
	}
}
