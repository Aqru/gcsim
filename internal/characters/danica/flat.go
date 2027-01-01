package danica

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

func init() { flat.RegisterChar(keys.Danica, newFlat, "724f8d6f0d1702a8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 24, 18
	cons, asc := c.Cons, c.Base.Ascension
	s.StellarReactions(true, false)
	st := flat.Keep(s, &struct {
		will                float64
		form                formState
		anchorSrc, guardSrc int
		purges, nextNormal  int
		entering, gained    bool
		shield              bool // whether the last shield still belongs to the form
		formalSrc           int
		formalFilled        bool
		formalAtk           float64
		a4                  int
		entry               bool
		chorus              [4]int
	}{anchorSrc: -1, entry: cons >= 2})
	mults := flat.Keep(s, &flat.Slots{})
	var (
		anchor  = s.Key(anchorKey)
		coord   = s.Key(coordICDKey)
		willK   = s.Key(willICDKey)
		partICD = s.Key(particleICDKey)
		guard   = s.Key(guardCDKey)
		burstK  = s.Key(burstKey)
		c1ICD   = s.Key(c1ICDKey)
		edict   = s.Key(c2EdictKey)
		c4ICD   = s.Key(c4ICDKey)
		field   = s.PolestarField()
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionAttack || k != "hold" {
				flat.Refuse("danica %v[%v]", a, k)
			}
		}
	}
	anchored := func() bool { return c.StatusIsActive(anchor) }
	radiant := func() bool { return c.StatusIsActive(field) }
	purgeReady := func() bool {
		return s.Active() == c.Index && anchored() && st.form != formGuard && st.will >= willMax
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && purgeReady() }
	c.Numbers = map[string]func() float64{"will": func() float64 { return st.will }}
	c.Fields = map[string]func() int{
		"form": func() int { return int(st.form) },
		"purge-ready": func() int {
			if purgeReady() {
				return 1
			}
			return 0
		},
	}
	addWill := func(x float64) { st.will = min(st.will+x, willMax) }
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, false)
			s.QueueParticle(5, attributes.Electro, c.ParticleDelay)
		}
	}

	// shield
	newShield := func() {
		st.shield = true
		s.AddShield(flat.Shield{
			Type:    shield.DanicaSkill,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Electro,
			HP:      c.TotalAtk()*skillShieldAtk[c.TalentSkill()] + skillShieldFlat[c.TalentSkill()],
			Expires: s.F + anchorDur,
		})
	}
	removeShield := func() {
		if st.shield {
			if x := s.ShieldOf(shield.DanicaSkill); x != nil && x.Expires > s.F {
				x.Expires = s.F + 1
			}
		}
		st.shield = false
	}

	// anchor
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	a1Cryo, a1Electro := s.Key(a1Key+"-cryo"), s.Key(a1Key+"-electro")
	var a1Tick flat.Fn
	a1Tick = func(src int) {
		if asc < 1 || st.anchorSrc != src || !anchored() {
			return
		}
		if near {
			electro := -0.15
			if radiant() {
				electro = -0.3
				s.AddResistMod(a1Cryo, a1Dur, attributes.Cryo, -0.3)
			}
			s.AddResistMod(a1Electro, a1Dur, attributes.Electro, electro)
		}
		c.QueueTask(a1Tick, src, a1Interval)
	}
	setForm := func(f formState) {
		if f == st.form {
			return
		}
		if st.form != formNone {
			c.DeleteStatus(burstK)
			st.formalAtk = 0
		}
		st.form = f
		st.purges, st.nextNormal, st.a4 = 0, 0, 0
		removeShield()
	}
	endAnchor := flat.Fn(func(src int) {
		if st.anchorSrc != src {
			return
		}
		st.anchorSrc = -1
		c.DeleteStatus(anchor)
		st.will = 0
		setForm(formNone)
		st.chorus = [4]int{}
	})
	resetChorus := func() {
		if cons >= 2 {
			st.chorus = [4]int{c2Stacks, c2Stacks, c2Stacks, c2Stacks}
		}
	}
	startAnchor := func() {
		fresh := !anchored()
		st.anchorSrc = s.F
		c.AddStatus(anchor, anchorDur, true)
		c.QueueTask(endAnchor, s.F, anchorDur)
		if fresh {
			a1Tick(s.F)
		} else {
			c.QueueTask(a1Tick, s.F, a1Interval)
		}
		resetChorus()
	}
	c1OnSpecial := func() {
		if cons >= 1 && !c.StatusIsActive(c1ICD) {
			c.AddStatus(c1ICD, 14*60, true)
			c.AddEnergy(20)
		}
	}
	formalGuard, formalCleaner := 1.0, 1.0
	if cons >= 1 {
		formalGuard, formalCleaner = 2, 2.2
	}

	// protect and purge
	special := flat.Info{
		ActorIndex:       c.Index,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         100,
		Element:          attributes.Electro,
		IgnoreDefPercent: 1,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	aiProtect, aiPurge := special, special
	aiProtect.Abil, aiProtect.Mult = "Will to Protect"+stellarConductText, skillProtect[c.TalentSkill()]
	aiPurge.Abil = "Will to Purge" + stellarConductText
	guardOver := flat.Fn(func(src int) {
		if st.form == formGuard && st.guardSrc == src {
			setForm(formNone)
		}
	})
	protectHit := flat.Fn(func(int) { s.QueueAttack(&aiProtect, 0, 0, particle) })
	specialAnim := flat.AbilAnim(skillSpecialFrames, skillSpecialFrames[action.ActionDash], action.SkillState)
	protect := func() flat.Anim {
		st.entering = false
		st.will = 0
		setForm(formGuard)
		st.guardSrc = s.F
		c.QueueTask(guardOver, s.F, anchorDur)
		c.AddStatus(guard, guardCD, false)
		startAnchor()
		newShield()
		c1OnSpecial()
		c.QueueTask(protectHit, 0, skillSpecialHitmark)
		return specialAnim
	}
	purgeHit := flat.Fn(func(i int) {
		ai := aiPurge
		ai.Mult = mults.Get(i)
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		if cons >= 6 {
			atk := c.TotalAtk() / 500
			snap[attributes.CR] += min(atk*0.025, 0.1)
			snap[attributes.CD] += min(atk*0.25, 1)
		}
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 0)
		st.purges++
		if st.purges >= purgeMax {
			c.QueueTask(endAnchor, st.anchorSrc, 1)
		}
	})
	purge := func(byEdict bool) flat.Anim {
		st.will = 0
		setForm(formCleaner)
		if byEdict {
			resetChorus()
		}
		if asc >= 4 {
			st.a4 = min(st.a4+1, 3)
		}
		st.nextNormal = min(st.nextNormal+1, normalSkipMax)
		c1OnSpecial()
		if cons >= 4 {
			newShield()
		}
		mult := skillPurge[c.TalentSkill()]
		if c.StatusIsActive(burstK) && radiant() {
			mult *= 1 + burstPurge[c.TalentBurst()]*formalCleaner
		}
		if byEdict {
			mult *= 1.5
		}
		c.QueueTask(purgeHit, mults.Put(mult), skillSpecialHitmark)
		return specialAnim
	}

	// attack
	var normals, anchors [normalHitNum][]flat.Info
	for n := range normals {
		off := info.Point{Y: attackOffsets[n]}
		ap := combat.NewCircleHitOnTarget(s.Player(), off, attackHitboxes[n][0])
		if n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, attackHitboxes[n][0], attackHitboxes[n][1])
		}
		for i := range attackHitmarks[n] {
			x := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeBlunt,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               attack[n][c.TalentAttack()],
				PoiseDMG:           attackPoiseDMG[n],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
				CanBeDefenseHalted: i == 0,
				At:                 s.Pattern(ap),
			}
			normals[n] = append(normals[n], x)
			x.Abil = fmt.Sprintf("Storm Anchor Normal %v", n)
			x.Element = attributes.Electro
			x.Mult = skillAttack[n][c.TalentSkill()]
			x.PoiseDMG = 0
			x.HitlagHaltFrames = 0.02 * 60
			x.CanBeDefenseHalted = true
			x.IgnoreInfusion = true
			x.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, anchorRadius[n][i]))
			anchors[n] = append(anchors[n], x)
		}
	}
	gain := func(*flat.Hit) {
		if !st.gained && st.form != formGuard && anchored() && s.Active() == c.Index {
			st.gained = true
			addWill(willAnchorHit * float64(1+st.a4))
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	anchorStrike := flat.Fn(func(x int) {
		if x&15 == 0 {
			st.gained = false // one gain for an attack; the hits of two attacks never mix
		}
		s.QueueAttack(&anchors[x>>4][x&15], 0, 0, gain)
	})
	c.Attack = func(p flat.Params) flat.Anim {
		fn := strike
		if anchored() {
			if p["hold"] > 0 && c.StatusIsActive(edict) {
				c.DeleteStatus(edict)
				return purge(true)
			}
			if st.nextNormal > 0 && c.NormalCounter == 0 {
				c.NormalCounter = st.nextNormal
			}
			fn = anchorStrike
		}
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			c.QueueTask(fn, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Scouring Anchor",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeDefault,
		PoiseDMG:           50,
		Element:            attributes.Electro,
		Durability:         25,
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.04 * 60,
		Mult:               skill[c.TalentSkill()],
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.5)),
	}
	throw := flat.Fn(func(int) {
		if !anchored() {
			st.will = 0
			c.DeleteStatus(guard)
			startAnchor()
		}
		s.QueueAttack(&aiSkill, 0, 0, particle)
	})
	c.Skill = func(flat.Params) flat.Anim {
		if st.entering {
			return protect()
		}
		if purgeReady() {
			return purge(false)
		}
		c.QueueTask(throw, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 18*60, 20)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	var bursts [5]flat.Info
	for i := range bursts {
		bursts[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             "Burst",
			AttackTag:        attacks.AttackTagElementalBurst,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          attributes.Electro,
			Durability:       float64(burstDura[i]),
			Mult:             burst[i][c.TalentBurst()],
			HitlagFactor:     0.01,
			HitlagHaltFrames: burstHitHaltTime[i] * 60,
			IsDeployable:     true,
			At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 7)),
		}
	}
	bursts[0].StrikeType, bursts[0].PoiseDMG = attacks.StrikeTypeBlunt, 60
	bursts[4].StrikeType, bursts[4].PoiseDMG = attacks.StrikeTypeBlunt, 90
	stellar := func(ai flat.Info, mult float64) *flat.Info {
		ai.Abil += stellarConductText
		ai.AttackTag = attacks.AttackTagDirectStellarConduct
		ai.Durability = 0
		ai.Mult = mult
		ai.IgnoreDefPercent = 1
		return &ai
	}
	stellars := [5]*flat.Info{0: stellar(bursts[0], burst1SSC[c.TalentBurst()]), 4: stellar(bursts[4], burst5SSC[c.TalentBurst()])}
	burstHit := flat.Fn(func(i int) {
		s.QueueAttack(&bursts[i], 0, 0)
		if stellars[i] != nil && radiant() {
			s.QueueAttack(stellars[i], 1, 1)
		}
	})
	var formalTick flat.Fn
	formalTick = func(src int) {
		if st.formalSrc != src {
			return
		}
		if !c.StatusIsActive(burstK) {
			st.formalAtk = 0
			return
		}
		on := radiant()
		switch {
		case !on || st.form != formGuard:
			st.formalAtk = 0
		case st.formalAtk == 0:
			st.formalAtk = min(c.NonExtraAtk()*burstATKBonus[c.TalentBurst()], burstMaxATKBonus[c.TalentBurst()]) * formalGuard
		}
		if on && st.form == formCleaner && !st.formalFilled {
			st.formalFilled = true
			addWill(willMax)
		}
		c.QueueTask(formalTick, src, formalInterval)
	}
	c.Burst = func(flat.Params) flat.Anim {
		for i, m := range burstHitmarks {
			c.QueueTask(burstHit, i, m)
		}
		st.formalFilled = false
		st.formalAtk = 0
		st.formalSrc = s.F
		c.AddStatus(burstK, burstDur, true)
		formalTick(s.F)
		c.SetCD(action.ActionBurst, 18*60)
		c.ConsumeEnergy(8)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagDirectStellarConduct {
				h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.007, 0.14)
			}
		})
		aiCoord := flat.Info{
			ActorIndex: c.Index,
			Abil:       "Storm Anchor (Coordinated)",
			AttackTag:  attacks.AttackTagElementalArt,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       skillCoord[c.TalentSkill()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4)),
		}
		s.OnEnemyDamage(func(h *flat.Hit) {
			if s.Active() == c.Index || h.ActorIndex != s.Active() || h.Element != attributes.Electro && h.Element != attributes.Cryo || !anchored() {
				return
			}
			if st.form != formCleaner && !c.StatusIsActive(willK) {
				c.AddStatus(willK, willICD, true)
				addWill(willOffField)
			}
			if !c.StatusIsActive(coord) {
				c.AddStatus(coord, coordICD, true)
				s.QueueAttack(&aiCoord, coordDelay, coordDelay)
			}
		})
		s.OnSwap(func(prev, next int) {
			if prev == c.Index {
				c.DeleteStatus(edict)
				if st.form == formCleaner {
					removeShield()
				}
			}
			if next != c.Index {
				return
			}
			if st.entry {
				st.entry = false
				c.AddStatus(edict, 6*60, true)
			} else if st.will < willMax || !anchored() || st.form == formCleaner || c.StatusIsActive(guard) {
				return
			}
			st.entering = true
			s.Exec(action.ActionSkill, nil)
		})
		buff := flat.StatMod{Key: s.Key(burstBuffKey), Dur: -1, Stat: attributes.ATK, Extra: true, Fn: func() float64 { return st.formalAtk }}
		for _, x := range s.Chars {
			x.AddStatMod(buff)
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key + "-atk"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				if st.form != formGuard {
					return 0
				}
				return 0.2
			}})
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key + "-atkspd"), Dur: -1, Stat: attributes.AtkSpd, Fn: func() float64 {
				if st.form != formCleaner {
					return 0
				}
				return 0.2 * float64(st.a4)
			}})
		}
		if cons >= 2 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagDirectStellarConduct {
					return
				}
				i := h.ActorIndex
				cost, bonus := 1, 0.8
				if i == c.Index && st.form == formCleaner {
					cost, bonus = 2, 5.0
				}
				if st.chorus[i] >= cost {
					st.chorus[i] -= cost
					h.FlatDmg += bonus * c.TotalAtk()
				}
			})
		}
		if cons >= 4 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagDirectStellarConduct || h.ActorIndex != s.Active() || s.ShieldOf(shield.DanicaSkill) == nil || c.StatusIsActive(c4ICD) {
					return
				}
				c.AddStatus(c4ICD, 3.5*60, true)
				for i, x := range s.Chars {
					if i != s.Active() {
						x.AddEnergy(3)
					}
				}
			})
		}
		if cons >= 6 {
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectStellarConduct && anchored() {
					h.Elevation += 0.15
				}
			})
			for i, x := range s.Chars {
				x.AddReactBonusMod(s.Key(c6Key+"-guard"), -1, false, func(ai *flat.Info) float64 {
					if ai.AttackTag != attacks.AttackTagDirectStellarConduct || st.form != formGuard || s.Active() != i {
						return 0
					}
					return min(c.TotalAtk()/1000*0.1, 0.4)
				})
			}
		}
	}
}
