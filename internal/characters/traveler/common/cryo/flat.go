package cryo

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 8 - gender
	cons, asc := c.Cons, c.Base.Ascension
	if n := flat.Shared(s, "travelercryo", func() *int { return new(int) }); *n > 0 {
		flat.Refuse("two cryo travelers") // one takes the listeners of the other
	} else {
		*n = 1
	}
	s.StellarReactions(true, true)
	st := flat.Keep(s, &struct{ src, frost, travel, moon, c6 int }{})
	var (
		field    = s.PolestarField()
		radiance = s.RadianceSwirl()
		fog      = s.Key(skillKey)
		fogICD   = s.Key(skillICDKey)
		partICD  = s.Key(particleICDKey)
		moonCA   = s.Key(chargeTrueMoonICDKey)
		moonICD  = s.Key(trueMoonStackICDKey)
		c1ICD    = s.Key(c1ICDKey)
		c2       = s.Key(c2Key)
		c2Up     = s.Key(c2UpgradeKey)
		c6       = s.Key(c6Key)
	)
	state := func() radianceState {
		if c.StatusIsActive(field) {
			return radianceStellarConduct
		}
		if c.StatusIsActive(radiance) {
			return radianceStellarSwirl
		}
		return radianceNone
	}
	c.Fields = map[string]func() int{
		"frostglow": func() int { return st.frost },
		"icepoint":  func() int { return st.moon },
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionSkill || a == action.ActionBurst):
			default:
				flat.Refuse("travelercryo %v[%v=%v]", a, k, v)
			}
		}
	}
	trueMoon := common.FlatStory(s, c)

	// skill
	onStar := func(*flat.Hit) { st.frost = min(st.frost+1, frostglowMax) }
	var onC2 flat.CB
	if cons >= 2 {
		em := make([]flat.StatMod, len(s.Chars))
		onC2 = func(*flat.Hit) {
			x := s.ActiveChar()
			if em[x.Index].Fn == nil {
				em[x.Index] = flat.StatMod{Key: c2, Dur: 300, Hitlag: true, Stat: attributes.EM, Fn: func() float64 {
					if x.StatusIsActive(c2Up) {
						return 120
					}
					return 60
				}}
			}
			x.AddStatMod(em[x.Index])
		}
	}
	aiStar := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Frostpierce Star",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagTravelerCryoIcicle,
		ICDGroup:   attacks.ICDGroupTravelerCryoIcicle,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       crystal[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.2)),
	}
	star := func(delay int) { s.QueueAttack(&aiStar, delay, delay+st.travel, onStar, onC2) }
	onHit := func(*flat.Hit) {
		if state() != radianceStellarConduct || !c.StatusIsActive(fog) || c.StatusIsActive(fogICD) {
			return
		}
		c.AddStatus(fogICD, skillSscICD, true)
		star(skillSscDelay)
	}
	var tick flat.Fn
	tick = func(src int) {
		if st.src != src || !c.StatusIsActive(fog) {
			return
		}
		if state() != radianceStellarConduct {
			for _, d := range skillTickHitmarks {
				star(d)
			}
		}
		c.QueueTask(tick, src, skillInterval)
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		s.QueueParticle(3, attributes.Cryo, c.ParticleDelay)
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Ice Fog Piercer",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: -0.3}, 8.0, 60)),
	}
	dur := skillHitmark + 12*60
	if cons >= 4 {
		dur += 3 * 60
	}
	c.Skill = func(p flat.Params) flat.Anim {
		st.travel = 9
		if v, ok := p["travel"]; ok {
			st.travel = v
		}
		s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particle)
		st.src = s.F
		c.QueueTask(tick, s.F, skillFirstTickDelay)
		c.AddStatus(fog, dur, true)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 17)
		return flat.AbilAnim(skillFrames[gender], skillFrames[gender][action.ActionSwap], action.SkillState)
	}

	// attack
	a1 := func(ai *flat.Info) {
		if asc >= 1 && state() == radianceStellarConduct && c.StatusIsActive(fog) {
			ai.Element = attributes.Cryo
			ai.IgnoreInfusion = true
			ai.Mult += 0.8
		}
	}
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[gender][n]}, attackHitboxes[gender][n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[gender][n])
		if len(box) > 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[gender][n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		ai, m := normals[n], attackHitmarks[gender][n]
		a1(&ai)
		s.QueueAttack(&ai, m, m, onHit)
		a := c.NormalAnim(attackFrames[gender], m)
		c.AdvanceNormal()
		return a
	}

	// the plunge under the burst of Xianyun; Aether has none
	c.Flies = true
	if gender == 1 {
		level := c.TalentAttack()
		low, high := lowPlungeFrames[gender], highPlungeFrames[gender]
		c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
			Low:     flat.Fall{Frames: low, Hitmark: lowPlungeHitmark, CanQueue: low[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
			High:    flat.Fall{Frames: high, Hitmark: highPlungeHitmark, CanQueue: high[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
			Touch:   collision[level],
			TouchAt: collisionHitmark,
			TouchY:  1,
			Change: func(ai *flat.Info) flat.CB {
				a1(ai)
				return onHit
			},
		})
	}

	// charge
	var plain [2]flat.Info
	var moon [3][2]flat.Info // by the radiance
	for i := range plain {
		plain[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       charge[gender][i][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 2.2)),
		}
		ai := plain[i]
		ai.Element = attributes.Cryo
		ai.IgnoreInfusion = true
		ai.ICDTag = attacks.ICDTagTravelerEnhancedCA
		ai.Mult += 1.4
		ai.HitlagHaltFrames = 0.05 * 60
		ai.HitlagFactor = 0.05
		ai.CanBeDefenseHalted = true
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 3.2))
		moon[radianceNone][i] = ai
		ai.ICDTag = attacks.ICDTagNone
		ai.Durability = 0
		ai.IgnoreDefPercent = 1
		ai.Abil = plain[i].Abil + stellarConductText
		ai.AttackTag = attacks.AttackTagDirectStellarConduct
		moon[radianceStellarConduct][i] = ai
		ai.Abil = plain[i].Abil + stellarSwirlText
		ai.AttackTag = attacks.AttackTagDirectStellarSwirl
		moon[radianceStellarSwirl][i] = ai
	}
	c.Charge = func(flat.Params) flat.Anim {
		hits := plain
		if st.moon >= 3 && c.StatusIsActive(fog) && !c.StatusIsActive(moonCA) {
			c.AddStatus(moonCA, 15*60+chargeHitmarks[gender][0], true)
			st.moon = 0
			st.frost = min(st.frost+2, frostglowMax)
			hits = moon[state()]
		} else {
			a1(&hits[0])
			a1(&hits[1])
		}
		for i, m := range chargeHitmarks[gender] {
			s.QueueAttack(&hits[i], m, m, onHit)
		}
		return flat.AbilAnim(chargeFrames[gender], chargeHitmarks[gender][1], action.ChargeAttackState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Frostbound Javelin",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), info.Point{Y: -0.3}, 4.5)),
	}
	c6Bonus := func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
			return 0.05 * float64(st.c6)
		}
		return 0
	}
	javelin := flat.Fn(func(travel int) {
		ai, lvl, frost := aiBurst, c.TalentBurst(), float64(st.frost)
		switch state() {
		case radianceStellarConduct:
			ai.Abil = "Frostbound Javelin" + stellarConductText
			ai.AttackTag = attacks.AttackTagDirectStellarConduct
			ai.Durability = 0
			ai.Mult = burstSSC[lvl] + flowGlowBonusSSC[lvl]*frost
			ai.IgnoreDefPercent = 1
		case radianceStellarSwirl:
			ai.Abil = "Frostbound Javelin" + stellarSwirlText
			ai.AttackTag = attacks.AttackTagDirectStellarSwirl
			ai.Durability = 0
			ai.Mult = burstSSw[lvl] + frostGlowBonusSSw[lvl]*frost
			ai.IgnoreDefPercent = 1
		default:
			ai.Mult = burst[lvl] + flowGlowBonus[lvl]*frost
		}
		hits := 3
		if st.frost == frostglowMax {
			hits += 2
		}
		for _, d := range burstTickHitmarks[:hits] {
			s.QueueAttack(&ai, 0, travel+d)
		}
		if cons >= 6 {
			st.c6 = st.frost
			for _, x := range s.Chars {
				if x != c {
					x.AddReactBonusMod(c6, 15*60, true, c6Bonus)
				}
			}
		}
		st.frost = 0
	})
	c.Burst = func(p flat.Params) flat.Anim {
		travel, ok := p["travel"]
		if !ok {
			travel = 6
		}
		c.QueueTask(javelin, travel, burstSpawnFrame)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag.IsStellarDirect() {
				h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.0035, 0.07)
			}
		})
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag.IsStellarReact() {
				h.BaseDmgBonus += min(c.TotalAtk()/100.0*0.0035, 0.07)
			}
		})
		if trueMoon {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.AttackTag.IsStellar() && !c.StatusIsActive(moonICD) {
					c.AddStatus(moonICD, 120, true)
					st.moon = min(st.moon+1, 3)
				}
			})
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key(a4Key), Dur: -1, Stat: attributes.EM, Extra: true, Fn: func() float64 { return min(c.NonExtraAtk()*0.08, 160) }})
		}
		stellar := func(h *flat.Hit) bool {
			switch h.AttackTag {
			case attacks.AttackTagDirectStellarConduct, attacks.AttackTagDirectStellarSwirl, attacks.AttackTagReactionStellarSwirl:
				return true
			}
			return false
		}
		if cons >= 1 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if stellar(h) && h.ActorIndex == c.Index && !c.StatusIsActive(c1ICD) {
					c.AddStatus(c1ICD, 30, true)
					c.AddEnergy(5)
				}
			})
		}
		if cons >= 2 {
			s.OnReact(func(h *flat.Hit) {
				if x := s.Chars[h.ActorIndex]; x.StatModIsActive(c2) {
					x.AddStatus(c2Up, 300, true)
				}
			}, flat.StellarConduct, flat.StellarSwirl)
			s.OnEnemyDamage(func(h *flat.Hit) {
				if x := s.Chars[h.ActorIndex]; stellar(h) && x.StatModIsActive(c2) {
					x.AddStatus(c2Up, x.ModDuration(c2), true)
				}
			})
		}
	}
}
