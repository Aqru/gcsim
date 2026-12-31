package cyno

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

func init() { flat.RegisterChar(keys.Cyno, newFlat, "3c10d1b5e44607a1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.TwinSkill = true
	rev := c.Switch("revelation")
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		normal            int // of the burst
		extended, src     int
		slid              bool // the dash after a1
		c2, c2Rev, c4, c6 int
		flats             flat.Slots
	}{})
	var (
		burstK  = s.Key(burstKey)
		partICD = s.Key(particleICDKey)
		a1K     = s.Key(a1Key)
		c1K     = s.Key(c1Key)
		rise    = s.Key(c1RevKey)
		c2K     = s.Key(c2Key)
		c2Wait  = s.Key(c2ICD)
		c6K     = s.Key(c6Key)
		c6ICD   = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("cyno %v[%v]", a, k)
		}
	}
	inBurst := func() bool { return c.StatModIsActive(burstK) }
	radiance := func() bool { return rev && c.StatusIsActive(s.PolestarField()) }

	// the burst has normal attacks and a skill of its own
	c.KeepsNormals = func() bool { // asked when all of them start anew
		st.normal = 0
		return false
	}
	c.FreeCharge = true // see below
	c.Invalid = func(a action.Action) error {
		if a != action.ActionCharge {
			return nil
		}
		n := c.NormalCounter
		if inBurst() {
			n = st.normal
		}
		if n == 0 {
			return player.ErrInvalidChargeAction
		}
		return nil
	}
	c.Ready = func(a action.Action) bool {
		return a == action.ActionSkill && inBurst() && c.Charges(flat.SpecialSkill) > 0
	}
	c.Blocked = func(a action.Action) bool {
		return a == action.ActionSkill && inBurst() && c.Charges(flat.SpecialSkill) <= 0
	}
	c.Fields = map[string]func() int{"normal": func() int {
		if inBurst() {
			return st.normal + 1
		}
		return c.NormalCounter + 1
	}}
	slide := func(hitmark int) {
		if n := c.ModDuration(burstK); 0 < n && n < hitmark {
			c.ExtendStatMod(burstK, hitmark-n+1)
			c.ExtendStatMod(rise, hitmark-n+1)
		}
	}

	// bolts
	em := func(mult float64) float64 {
		if asc < 4 {
			return 0
		}
		return c.Stat(attributes.EM) * mult
	}
	aiBolt := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Duststalker Bolt",
		AttackTag:  attacks.AttackTagElementalArtHold,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupCynoBolt,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       1.0,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.3)),
	}
	aiStellar := flat.Info{
		ActorIndex:       c.Index,
		Abil:             aiBolt.Abil + stellarConductText,
		AttackTag:        attacks.AttackTagDirectStellarConduct,
		StrikeType:       attacks.StrikeTypeSlash,
		Element:          attributes.Electro,
		Mult:             2.0,
		IgnoreDefPercent: 1,
		At:               aiBolt.At,
	}
	aiC6, aiC6Stellar := aiBolt, aiStellar
	aiC6.Abil, aiC6.ICDGroup, aiC6.IsDeployable = "Raiment: Just Scales (C6)", attacks.ICDGroupDefault, true
	aiC6Stellar.Abil = aiC6.Abil + stellarConductText
	c6CB := func(*flat.Hit) {
		if st.c6 == 0 || !c.StatusIsActive(c6K) || c.StatusIsActive(c6ICD) {
			return
		}
		c.AddStatus(c6ICD, 0.4*60, true)
		st.c6--
		ai := &aiC6
		if rev && c.StatModIsActive(rise) {
			ai = &aiC6Stellar
			ai.FlatDmg = em(6)
		} else {
			ai.FlatDmg = em(2.5)
		}
		s.QueueAttack(ai, 0, 0)
	}
	c6Stacks := func() {
		if cons >= 6 {
			c.AddStatus(c6K, 8*60, true)
			st.c6 = min(st.c6+4, 8)
		}
	}
	var c2CB flat.CB
	if cons >= 2 {
		c2 := flat.StatMod{Key: c2K, Dur: 4 * 60, Hitlag: true, Stat: attributes.ElectroP, Fn: func() float64 { return 0.1 * float64(st.c2) }}
		c2CB = func(*flat.Hit) {
			if c.StatusIsActive(c2Wait) {
				return
			}
			c.AddStatus(c2Wait, 0.1*60, true)
			if !c.StatModIsActive(c2K) {
				st.c2 = 0
			}
			st.c2 = min(st.c2+1, 5)
			c.AddStatMod(c2)
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 1 || n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		strike := attacks.StrikeTypeSlash
		if n == 2 {
			strike = attacks.StrikeTypeSpear
		}
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				Mult:               mult[c.TalentAttack()],
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         strike,
				Element:            attributes.Physical,
				Durability:         25,
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i],
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}
	var burstNormals [burstHitNum][]flat.Info
	for n := range burstNormals {
		off, box := info.Point{Y: attackBOffsets[n]}, attackBHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		for i, mult := range attackB[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Pactsworn Pathclearer %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Electro,
				Durability:         25,
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackBHitlagHaltFrame[n][i],
				CanBeDefenseHalted: attackBDefHalt[n][i],
				Mult:               mult[c.TalentBurst()],
				IgnoreInfusion:     true,
				At:                 s.Pattern(ap),
			}
			switch n {
			case 2:
				ai.StrikeType, ai.PoiseDMG = attacks.StrikeTypeBlunt, 64.0248
			case 4:
				ai.StrikeType, ai.PoiseDMG = attacks.StrikeTypeBlunt, 77.7
			}
			burstNormals[n] = append(burstNormals[n], ai)
		}
	}
	strike := flat.Fn(func(arg int) {
		ai := &burstNormals[arg>>1&7][arg&1]
		ai.FlatDmg = st.flats.Get(arg >> 5)
		if arg>>4&1 != 0 {
			s.QueueAttack(ai, 0, 0, c2CB, c6CB)
		} else {
			s.QueueAttack(ai, 0, 0, c2CB)
		}
	})
	c.Attack = func(flat.Params) flat.Anim {
		if !inBurst() {
			c.N0Xingqiu = 10
			n := c.NormalCounter
			marks := attackHitmarks[n]
			for i, m := range marks {
				s.QueueAttack(&normals[n][i], m, m, c2CB)
			}
			a := c.NormalAnim(attackFrames, marks[len(marks)-1])
			c.AdvanceNormal()
			return a
		}
		c.N0Xingqiu = 12
		n := st.normal
		marks := attackBHitmarks[n]
		slide(marks[len(marks)-1])
		arg := st.flats.Put(em(1.5))<<5 | n<<1
		if cons >= 6 && st.c6 > 0 && c.StatusIsActive(c6K) {
			arg |= 1 << 4
		}
		for i, m := range marks {
			c.QueueTask(strike, arg|i, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		a.Frames, a.Length = attackBFrames[n], attackBFrames[n][action.InvalidAction]
		st.normal = (n + 1) % burstHitNum
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	aiChargeB := aiCharge
	aiChargeB.Abil, aiChargeB.Element, aiChargeB.IgnoreInfusion = "Pactsworn Pathclearer Charge", attributes.Electro, true
	aiChargeB.Mult = chargeB[c.TalentBurst()]
	c.Charge = func(flat.Params) flat.Anim {
		if inBurst() {
			slide(chargeBHitmark)
			s.QueueAttack(&aiChargeB, 0, chargeBHitmark)
			return flat.AbilAnim(chargeBFrames, chargeBHitmark, action.ChargeAttackState)
		}
		s.QueueAttack(&aiCharge, 0, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}
	// the plunge under the burst of Xianyun
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionSkill], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionSkill], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	lowB, highB := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFramesB, Hitmark: lowPlungeHitmarkB, CanQueue: lowPlungeFramesB[action.ActionSkill], Radius: lowPlungeRadiusB, Poise: lowPlungePoiseDMGB, Mult: lowPlungeB[c.TalentBurst()]},
		High:    flat.Fall{Frames: highPlungeFramesB, Hitmark: highPlungeHitmarkB, CanQueue: highPlungeFramesB[action.ActionSkill], Radius: highPlungeRadiusB, Poise: highPlungePoiseDMGB, Mult: highPlungeB[c.TalentBurst()]},
		Touch:   collisionB[c.TalentBurst()],
		TouchAt: collisionHitmarkB,
		TouchY:  1,
		Edit: func(ai *flat.Info) {
			ai.Element, ai.IgnoreInfusion = attributes.Electro, true
			if ai.Durability > 0 {
				ai.Abil += " (Pactsworn Pathclearer)"
			}
		},
	})
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if inBurst() {
			return lowB(p)
		}
		return low(p)
	}
	c.HighPlunge = func(p flat.Params) flat.Anim {
		if inBurst() {
			return highB(p)
		}
		return high(p)
	}

	// what the burst and, with the revelation, the skill begin
	var endseer flat.Fn
	endseer = func(src int) {
		if !inBurst() || src != st.src {
			return
		}
		st.slid = false
		c.AddStatus(a1K, 84, true)
		c.QueueTask(endseer, src, 234)
	}
	together := func(x *flat.Char, dur int) {
		x.AddStatMod(flat.StatMod{Key: rise, Dur: dur, Hitlag: true, Stat: attributes.EM, Val: 200})
	}
	enter := func(dur int) {
		c.AddStatMod(flat.StatMod{Key: burstK, Dur: dur, Hitlag: true, Stat: attributes.EM, Val: 100})
		st.src = s.F
	}
	revealed := func(dur int) {
		if cons >= 1 && radiance() {
			together(c, dur)
		}
		if cons >= 2 && rev {
			st.c2Rev = 0
		}
	}
	c1 := flat.StatMod{Key: c1K, Dur: 600, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if !s.StartsNormal() {
			return 0
		}
		return 0.2
	}}

	// skill
	particle := func(burst bool) flat.CB {
		return func(*flat.Hit) {
			if c.StatusIsActive(partICD) {
				return
			}
			c.AddStatus(partICD, 0.5*60, true)
			n := 3.0
			if burst {
				n = 1
				if s.Rand.Float64() < 0.33 {
					n = 2
				}
			}
			s.QueueParticle(n, attributes.Electro, c.ParticleDelay)
		}
	}
	particles, particlesB := particle(false), particle(true)
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Secret Rite: Chasmic Soulfarer",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
	}
	aiSkillB := aiSkill
	aiSkillB.Abil, aiSkillB.StrikeType, aiSkillB.PoiseDMG = skillBName, attacks.StrikeTypeBlunt, 75
	aiSkillB.Mult = skillB[c.TalentSkill()]
	aiSkillB.HitlagFactor, aiSkillB.HitlagHaltFrames = 0.01, 0.03*60
	aiSkillB.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 6))
	cd := flat.Fn(func(int) { // of both, if they are ready
		if c.Charges(action.ActionSkill) > 0 {
			c.SetCD(action.ActionSkill, skillCD)
		}
		if c.Charges(flat.SpecialSkill) > 0 {
			c.SetCD(flat.SpecialSkill, skillBCD)
		}
	})
	a1Dmg := s.Key("cyno-a1-dmg")
	a1Buff := func(h *flat.Hit) {
		if h.Abil == skillBName {
			h.Stats[attributes.DmgP] += 0.35
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		if !inBurst() {
			s.QueueAttack(&aiSkill, skillHitmark, skillHitmark, particles)
			s.After(cd, 0, skillCDDelay)
			if rev {
				const dur = 379
				enter(dur)
				st.extended = 2 // it cannot be longer
				st.c4 = 5
				if asc >= 1 {
					c.QueueTask(endseer, st.src, 265)
				}
				revealed(dur)
			}
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
		}
		judged := c.StatusIsActive(a1K)
		if judged {
			c.AddAttackMod(a1Dmg, 60, true, a1Buff)
			if cons >= 1 && c.StatModIsActive(c1K) {
				c.AddStatMod(c1)
			}
			c6Stacks()
		}
		s.QueueAttack(&aiSkillB, skillBHitmark, skillBHitmark, particlesB)
		if judged {
			ai := &aiBolt
			if radiance() {
				ai = &aiStellar
				ai.FlatDmg = em(6)
			} else {
				ai.FlatDmg = em(2.5)
			}
			for range 3 {
				s.QueueAttack(ai, skillBHitmark, skillBHitmark, particlesB)
			}
		}
		if st.extended < 2 {
			c.ExtendStatMod(burstK, 240)
			c.ExtendStatMod(rise, 240)
			st.extended++
		}
		slide(skillBHitmark)
		s.After(cd, 0, skillBCDDelay)
		return flat.AbilAnim(skillBFrames, skillBFrames[action.ActionDash], action.SkillState)
	}

	// burst
	c.Burst = func(flat.Params) flat.Anim {
		const dur = 712
		st.extended, st.c4, st.c6 = 0, 0, 0
		enter(dur)
		if asc >= 1 {
			c.QueueTask(endseer, st.src, 328)
		}
		c.SetCD(action.ActionBurst, 1200)
		c.ConsumeEnergy(3)
		if cons >= 1 {
			c.AddStatMod(c1)
		}
		revealed(dur)
		c6Stacks()
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && inBurst() {
				c.DeleteStatMod(burstK)
			}
		})
		s.OnUse(action.ActionDash, func() {
			if !st.slid && s.Active() == c.Index && c.StatusIsActive(a1K) {
				c.ExtendStatus(a1K, 17)
				st.slid = true
			}
		})
		if cons >= 1 && rev {
			s.OnSwap(func(prev, next int) {
				if prev != c.Index {
					return
				}
				if dur := c.ModDuration(rise); dur > 0 {
					c.DeleteStatMod(rise)
					together(s.Chars[next], dur)
				}
			})
		}
		if cons >= 2 && rev {
			icd := s.Key(c2RevICDKey)
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
					return
				}
				x := s.Chars[h.ActorIndex]
				if !x.StatModIsActive(rise) || x.StatusIsActive(icd) {
					return
				}
				x.AddStatus(icd, 0.1*60, true)
				st.c2Rev = min(st.c2Rev+1, 5)
			})
			for _, x := range s.Chars {
				x.AddReactBonusMod(s.Key("cyno-c2-revelation"), -1, true, func(ai *flat.Info) float64 {
					if ai.AttackTag != attacks.AttackTagDirectStellarConduct || !x.StatModIsActive(rise) {
						return 0
					}
					return 0.16 * float64(st.c2Rev)
				})
			}
		}
		if cons >= 4 {
			icd := s.Key(c4RevICDKey)
			s.OnReact(func(h *flat.Hit) {
				if h.ActorIndex != c.Index {
					if rev && s.Chars[h.ActorIndex].StatModIsActive(rise) && !c.StatusIsActive(icd) {
						c.AddStatus(icd, 18*60, true)
						c.AddEnergy(20)
					}
					return
				}
				if !inBurst() || st.c4 > 4 {
					return
				}
				st.c4++
				for _, x := range s.Chars {
					if x != c {
						x.AddEnergy(3)
					}
				}
			}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.Quicken, flat.Aggravate, flat.Hyperbloom, flat.SwirlElectro)
		}
	}
}
