package durin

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

func init() { flat.RegisterChar(keys.Durin, newFlat, "c23917ecf84eaa59") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		burstSrc, a4stacks int
		c1                 [info.MaxChars]int
	}{})

	var (
		white    = s.Key(burstKeyWhite)
		black    = s.Key(burstKeyBlack)
		window   = s.Key(skillWindowKey)
		formW    = s.Key(whiteKey)
		formB    = s.Key(blackKey)
		partICD  = s.Key(particleICDKey)
		enICD    = s.Key(energyIcdKey)
		a1Black  = s.Key(a1BlackKey)
		c6Key    = s.Key("durin-c6")
		a1Bonus  = 1.0
		defWhite = 0.0
		defBlack = 0.0
	)
	if cons >= 6 {
		defWhite, defBlack = 0.3, 0.7
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			box := attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTarget(s.Player(), attackOffsets[n][i], box[0])
			if n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), attackOffsets[n][i], box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:       c.Index,
				Abil:             fmt.Sprintf("Normal %v", n),
				AttackTag:        attacks.AttackTagNormal,
				ICDTag:           attacks.ICDTagNormalAttack,
				ICDGroup:         attacks.ICDGroupDefault,
				StrikeType:       attacks.StrikeTypeSlash,
				Element:          attributes.Physical,
				Durability:       25,
				Mult:             mult[c.TalentAttack()],
				HitlagFactor:     0.01,
				HitlagHaltFrames: attackHitlagHaltFrame[n][i] * 60,
				At:               s.Pattern(ap),
			})
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>4][x&15], 0, 0) })

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		s.QueueParticle(4, attributes.Pyro, c.ParticleDelay)
	}
	aiWhite := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Confirmation of Purity",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       skillWhite[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.2}, 4.5)),
	}
	var aiBlack []flat.Info
	for _, mult := range skillBlack {
		ai := aiWhite
		ai.Abil = "Denial of Darkness"
		ai.ICDGroup = attacks.ICDGroupDurinSkill
		ai.Mult = mult[c.TalentSkill()]
		ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -3}, 3, 7))
		aiBlack = append(aiBlack, ai)
	}
	whiteHit := flat.Fn(func(int) { s.QueueAttack(&aiWhite, 0, 0, particle) })
	blackHit := flat.Fn(func(i int) { s.QueueAttack(&aiBlack[i], 0, 0, particle) })
	recast := func(to, from flat.Key) {
		c.DeleteStatus(window)
		c.DeleteStatus(from)
		c.AddStatus(to, 30*60, true)
		if !c.StatusIsActive(enICD) {
			c.AddEnergy(skillEnergy[c.TalentSkill()])
			c.AddStatus(enICD, 6*60, true)
		}
	}
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(window) {
			c.QueueTask(whiteHit, 0, skillWhiteHitmarks)
			recast(formW, formB)
			return flat.AbilAnim(skillRecastWhiteFrames, skillRecastWhiteFrames[action.ActionDash], action.SkillState)
		}
		c.AddStatus(window, skillWindowDur, true)
		c.SetCD(action.ActionSkill, 12*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}
	c.Fields = map[string]func() int{"a4-stacks": func() int { return st.a4stacks }}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(window) }
	c.Attack = func(flat.Params) flat.Anim {
		if c.StatusIsActive(window) {
			for i, m := range skillBlackHitmarks {
				c.QueueTask(blackHit, i, m)
			}
			recast(formB, formW)
			return flat.AbilAnim(skillRecastBlackFrames, skillRecastBlackFrames[action.ActionJump], action.SkillState)
		}
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range attack[n] {
			c.QueueTask(hit, n<<4|i, marks[i])
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNormalAttack,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Mult:       charge[c.TalentAttack()],
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.8}, 2.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagDurinBurstTornado,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.5)),
	}
	var firstW, firstB []flat.Info
	for _, mult := range burstWhiteInitial {
		ai := aiBurst
		ai.Abil, ai.Mult, ai.IgnoreDefPercent = "As the Light Shifts", mult[c.TalentBurst()], defWhite
		firstW = append(firstW, ai)
	}
	for _, mult := range burstBlackInitial {
		ai := aiBurst
		ai.Abil, ai.Mult, ai.IgnoreDefPercent = "As the Stars Smolder", mult[c.TalentBurst()], defBlack
		firstB = append(firstB, ai)
	}
	dotW, dotB := aiBurst, aiBurst
	dotW.Abil, dotW.ICDTag, dotW.ICDGroup = "Dragon of White Flame", attacks.ICDTagDurinBurstWhite, attacks.ICDGroupDurinBurstWhite
	dotW.IgnoreDefPercent = defWhite
	dotW.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	dotB.Abil, dotB.ICDTag, dotB.ICDGroup = "Dragon of Dark Decay", attacks.ICDTagDurinBurstBlack, attacks.ICDGroupDurinBurstBlack
	dotB.IgnoreDefPercent = defBlack
	dotB.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.5))
	a4Dmg := func() float64 {
		if asc < 4 || st.a4stacks <= 0 || !c.StatusIsActive(white) && !c.StatusIsActive(black) {
			return 1
		}
		st.a4stacks--
		bonus := min(c.TotalAtk()/100*0.03, 0.75)
		return 1 + bonus
	}
	var c6CB flat.CB
	if cons >= 6 {
		c6CB = func(*flat.Hit) { s.AddDefMod(c6Key, 6*60, -0.3) }
	}
	tickW := flat.Fn(func(src int) {
		if src != st.burstSrc {
			return
		}
		ai := dotW
		ai.Mult = burstWhiteDoT[c.TalentBurst()] * a4Dmg()
		s.QueueAttack(&ai, 0, 0, c6CB)
	})
	tickB := flat.Fn(func(arg int) {
		if arg>>8 != st.burstSrc {
			return
		}
		ai := dotB
		ai.Mult = burstBlackDoT[c.TalentBurst()] * a4Dmg()
		s.QueueAttack(&ai, 0, arg&255)
	})
	blackBonus := func(ai *flat.Info) float64 {
		if ai.Amped {
			return 0.40 * a1Bonus
		}
		return 0
	}
	started := flat.Fn(func(isWhite int) {
		if asc >= 1 {
			if isWhite != 0 {
				c.DeleteReactBonusMod(a1Black)
			} else {
				c.AddReactBonusMod(a1Black, burstDuration, true, blackBonus)
			}
		}
		if asc >= 4 {
			st.a4stacks = 10
		}
		if cons >= 1 {
			for i := range st.c1 {
				st.c1[i] = 0
				if (i == c.Index) != (isWhite != 0) {
					st.c1[i] = 20
				}
			}
		}
		if isWhite != 0 {
			c.AddStatus(white, burstDuration, false)
		} else {
			c.AddStatus(black, burstDuration, false)
		}
	})
	c.Burst = func(p flat.Params) flat.Anim {
		st.burstSrc = s.F
		if c.StatusIsActive(formB) {
			travel, ok := p["travel"]
			if !ok {
				travel = 9
			}
			for i := range firstB {
				s.QueueAttack(&firstB[i], burstInitHitmark[i], burstInitHitmark[i])
			}
			c.DeleteStatus(white)
			for i := 0.0; i < burstTicksBlack; i++ {
				s.After(tickB, s.F<<8|travel, ceil(burstFirstTickDelayBlack+burstIntervalBlack*i))
			}
			c.QueueTask(started, 0, burstInitHitmark[0])
		} else {
			for i := range firstW {
				s.QueueAttack(&firstW[i], burstInitHitmark[i], burstInitHitmark[i], c6CB)
			}
			c.DeleteStatus(black)
			for i := 0.0; i < burstTicksWhite; i++ {
				s.After(tickW, s.F, ceil(burstFirstTickDelayWhite+burstIntervalWhite*i))
			}
			c.QueueTask(started, 1, burstInitHitmark[0])
		}
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(10)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionBurst || k != "travel" || v < 0 || v > 255 {
				flat.Refuse("durin %v[%v=%v]", a, k, v)
			}
		}
	}

	eles := []attributes.Element{attributes.Electro, attributes.Pyro, attributes.Dendro, attributes.Hydro, attributes.Cryo, attributes.Anemo, attributes.Geo}
	resKeys, dmgKeys := map[attributes.Element]flat.Key{}, map[attributes.Element]flat.Key{}
	for _, e := range eles {
		resKeys[e], dmgKeys[e] = s.Key("durin-a1-"+e.String()), s.Key("durin-c2-"+e.String())
	}
	// per element of the reaction: what it was and pyro
	shred := func(a, b attributes.Element) func(*flat.Hit) {
		ka, kb := resKeys[a], resKeys[b]
		return func(*flat.Hit) {
			if !c.StatusIsActive(white) {
				return
			}
			s.AddResistMod(ka, 6*60, a, -0.20*a1Bonus)
			s.AddResistMod(kb, 6*60, b, -0.20*a1Bonus)
		}
	}
	share := func(a, b attributes.Element) func(*flat.Hit) {
		ma := flat.StatMod{Key: dmgKeys[a], Dur: 6 * 60, Hitlag: true, Stat: attributes.EleToDmgP(a), Val: 0.5}
		mb := flat.StatMod{Key: dmgKeys[b], Dur: 6 * 60, Hitlag: true, Stat: attributes.EleToDmgP(b), Val: 0.5}
		return func(*flat.Hit) {
			if !c.StatusIsActive(white) && !c.StatusIsActive(black) {
				return
			}
			for _, x := range s.Chars {
				x.AddStatMod(ma)
			}
			for _, x := range s.Chars {
				x.AddStatMod(mb)
			}
		}
	}
	// what a burning enemy gives, on any pyro or dendro hit
	burning := func(f func(*flat.Hit)) func(*flat.Hit) {
		return func(h *flat.Hit) {
			if (h.Element == attributes.Dendro || h.Element == attributes.Pyro) && s.IsBurning() {
				f(h)
			}
		}
	}

	return func() {
		if c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2 {
			a1Bonus = 1.75
		}
		if asc >= 1 {
			s.OnReact(shred(attributes.Electro, attributes.Pyro), flat.Overload)
			s.OnReact(shred(attributes.Anemo, attributes.Pyro), flat.SwirlPyro)
			s.OnReact(shred(attributes.Geo, attributes.Pyro), flat.CrystallizePyro)
			s.OnReact(shred(attributes.Dendro, attributes.Pyro), flat.Burning)
			s.OnEnemyDamage(burning(shred(attributes.Dendro, attributes.Pyro)))
		}
		if cons >= 1 {
			spend := func(n int) int {
				if cons >= 4 && s.Rand.Float64() < 0.3 {
					return 0
				}
				return n
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
					attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				default:
					return
				}
				i := h.ActorIndex
				if i == c.Index || st.c1[i] <= 0 || !c.StatusIsActive(white) || i != s.Active() {
					return
				}
				st.c1[i] -= spend(1)
				amt := 0.6 * c.TotalAtk()
				h.FlatDmg += amt
			})
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagElementalBurst || h.ActorIndex != c.Index || st.c1[c.Index] == 0 || !c.StatusIsActive(black) {
					return
				}
				st.c1[c.Index] -= spend(2)
				amt := 1.5 * c.TotalAtk()
				h.FlatDmg += amt
			})
		}
		if cons >= 2 {
			s.OnReact(share(attributes.Electro, attributes.Pyro), flat.Overload)
			s.OnReact(share(attributes.Anemo, attributes.Pyro), flat.SwirlPyro)
			s.OnReact(share(attributes.Geo, attributes.Pyro), flat.CrystallizePyro)
			s.OnReact(share(attributes.Cryo, attributes.Pyro), flat.Melt)
			s.OnReact(share(attributes.Dendro, attributes.Pyro), flat.Burning)
			s.OnReact(share(attributes.Hydro, attributes.Pyro), flat.Vaporize)
			s.OnEnemyDamage(burning(share(attributes.Pyro, attributes.Dendro)))
		}
		if cons >= 4 {
			c.AddAttackMod(s.Key("durin-c4"), -1, true, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += 0.4
				}
			})
		}
	}
}
