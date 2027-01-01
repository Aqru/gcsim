package shenhe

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

func init() { flat.RegisterChar(keys.Shenhe, newFlat, "6011ca9796cb98fa") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 12
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	st := flat.Keep(s, &struct {
		quills [info.MaxChars]int
		c4     int
		snap   attributes.Stats
	}{})
	var (
		quill   = s.Key(quillKey)
		partICD = s.Key(holdParticleICDKey)
		a1      = s.Key("shenhe-a1")
		a4Press = s.Key("shenhe-a4-press")
		a4Hold  = s.Key("shenhe-a4-hold")
		c2      = s.Key(c2BuffKey)
		c4      = s.Key(c4BuffKey)
		veil    = s.Key(burstKey)
		cryo    = s.Key("shenhe-burst-shred-cryo")
		phys    = s.Key("shenhe-burst-shred-phys")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "hold" && a == action.ActionSkill:
			default:
				flat.Refuse("shenhe %v[%v=%v]", a, k, v)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		strike := attacks.StrikeTypeSlash
		if n == 3 {
			strike = attacks.StrikeTypeSpear
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		at := s.Pattern(ap)
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         strike,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at,
			})
		}
	}
	strike := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		hm := attackHitmarks[n]
		for i, m := range hm {
			c.QueueTask(strike, n<<4|i, m)
		}
		a := c.NormalAnim(attackFrames, hm[len(hm)-1])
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
		Mult:               charged[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill, 0 is the press and 1 the hold
	var aiSkill [2]flat.Info
	aiSkill[0] = flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Spring Spirit Summoning (Press)",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Cryo,
		Durability:         25,
		Mult:               skillPress[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	aiSkill[1] = flat.Info{
		ActorIndex: c.Index,
		Abil:       "Spring Spirit Summoning (Hold)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Cryo,
		Durability: 50,
		Mult:       skillHold[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 4)),
	}
	particle := [2]flat.CB{
		func(*flat.Hit) { s.QueueParticle(3, attributes.Cryo, c.ParticleDelay) },
		func(*flat.Hit) {
			if c.StatusIsActive(partICD) {
				return
			}
			c.AddStatus(partICD, 0.5*60, true)
			s.QueueParticle(4, attributes.Cryo, c.ParticleDelay)
		},
	}
	stacks := func() float64 {
		n := st.c4
		if cons < 4 {
			return 0
		}
		st.c4 = 0
		if !c.StatusIsActive(c4) {
			return 0
		}
		c.DeleteStatus(c4)
		return 0.05 * float64(n)
	}
	hit := flat.Fn(func(i int) {
		c.Snapshot(&aiSkill[i], &st.snap)
		st.snap[attributes.DmgP] += stacks()
		s.QueueAttackWithSnap(&aiSkill[i], &st.snap, c.Base.Level, 0, particle[i])
	})
	onPress := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += 0.15
		}
	}
	onHold := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			h.Stats[attributes.DmgP] += 0.15
		}
	}
	give := flat.Fn(func(i int) {
		for j, x := range s.Chars {
			x.AddStatus(quill, [...]int{10 * 60, 15 * 60}[i], true)
			st.quills[j] = [...]int{5, 7}[i]
		}
		if asc < 4 {
			return
		}
		for _, x := range s.Chars {
			if i == 0 {
				x.AddAttackMod(a4Press, 10*60, true, onPress)
			} else {
				x.AddAttackMod(a4Hold, 15*60, true, onHold)
			}
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] != 0 {
			s.After(hit, 1, skillHoldHitmark)
			s.After(give, 1, skillHoldCDStart+1)
			c.SetCDWithDelay(action.ActionSkill, 15*60, skillHoldCDStart+1)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionDash], action.SkillState)
		}
		s.After(hit, 0, skillPressHitmark)
		s.After(give, 0, skillPressCDStart+1)
		c.SetCDWithDelay(action.ActionSkill, 10*60, skillPressCDStart)
		return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionDash], action.SkillState)
	}

	// burst
	area := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 8)
	near := s.Ref.Combat.EnemiesWithinArea(area, nil) != nil
	inside := s.Ref.Combat.Player().IsWithinArea(area)
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Divine Maiden's Deliverance (Initial)",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   250,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(area.Shape.Pos(), nil, 8, 120)),
	}
	aiDot := aiBurst
	aiDot.Abil = "Divine Maiden's Deliverance (DoT)"
	aiDot.ICDTag = attacks.ICDTagElementalBurst
	aiDot.StrikeType = attacks.StrikeTypeDefault
	aiDot.PoiseDMG = 0
	aiDot.Mult = burstdot[c.TalentBurst()]
	aiDot.At = s.Pattern(combat.NewCircleHitOnTarget(area.Shape.Pos(), nil, 7))
	count, dur := 6, 12*60
	if cons >= 2 {
		count += 3
		dur += 6 * 60
	}
	dots := flat.Fn(func(int) {
		c.Snapshot(&aiDot, &st.snap)
		for i := range count {
			for j := range 2 {
				s.QueueAttackWithSnap(&aiDot, &st.snap, c.Base.Level, 82+i*117+j*(30+burstTickOffset[i]))
			}
		}
	})
	onC2 := func(h *flat.Hit) {
		if h.Element == attributes.Cryo {
			h.Stats[attributes.CD] += 0.15
		}
	}
	const buffDur = 36
	shred := -burstrespp[c.TalentBurst()]
	bless := flat.Fn(func(int) {
		if inside {
			x := s.ActiveChar()
			if asc >= 1 {
				x.AddStatMod(flat.StatMod{Key: a1, Dur: buffDur, Hitlag: true, Stat: attributes.CryoP, Val: 0.15})
			}
			if cons >= 2 {
				x.AddAttackMod(c2, buffDur, true, onC2)
			}
		}
		if near {
			s.AddResistMod(cryo, buffDur, attributes.Cryo, shred)
			s.AddResistMod(phys, buffDur, attributes.Physical, shred)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.AddStatus(veil, dur, false)
		s.After(dots, 0, burstStart)
		for i := burstStart; i < burstStart+dur; i += 18 {
			s.After(bless, 0, i)
		}
		c.SetCD(action.ActionBurst, 20*60)
		c.ConsumeEnergy(4)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	onC4 := func(*flat.Hit) {
		if !c.StatusIsActive(c4) {
			st.c4 = 0
		}
		st.c4 = min(st.c4+1, 50)
		c.AddStatus(c4, 3600, true)
	}
	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.Element != attributes.Cryo {
				return
			}
			spend := 1
			switch h.AttackTag {
			case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagPlunge:
			case attacks.AttackTagNormal, attacks.AttackTagExtra:
				if cons >= 6 {
					spend = 0
				}
			default:
				return
			}
			n := &st.quills[h.ActorIndex]
			if !s.Chars[h.ActorIndex].StatusIsActive(quill) || *n <= 0 {
				return
			}
			h.FlatDmg += skillpp[c.TalentSkill()] * c.TotalAtk()
			*n -= spend
			if cons >= 4 {
				h.Then(onC4)
			}
		})
		if cons >= 2 {
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag.IsStellarReact() && s.Chars[h.ActorIndex].AttackModIsActive(c2) {
					h.Stats[attributes.CD] += 0.15
				}
			})
		}
	}
}
