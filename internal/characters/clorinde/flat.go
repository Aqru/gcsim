package clorinde

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Clorinde, newFlat, "b108c2cabec1fca3") }

// flatStacks is stacks.MultipleRefreshNoRemove
type flatStacks struct {
	at, id [3]int // id is 0 where there is none
	last   int
}

func (l *flatStacks) count() int {
	n := 0
	for _, id := range l.id {
		if id != 0 {
			n++
		}
	}
	return n
}

// add returns what drop needs to take the stack away.
func (l *flatStacks) add(f, most int) int {
	i := 0
	for j := range most {
		if l.id[j] == 0 {
			i = j
			break
		}
		if l.at[j] < l.at[i] {
			i = j
		}
	}
	l.last++
	l.at[i], l.id[i] = f, l.last
	return l.last<<2 | i
}

func (l *flatStacks) drop(x int) {
	if l.id[x&3] == x>>2 {
		l.id[x&3] = 0
	}
}

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		cut      int // the next attack of the skill state
		prevDebt float64
		a1, a4   flatStacks
		c6       int
		lunge    bool // the heal is that of the skill
	}{})
	var (
		watch    = s.Key(skillStateKey)
		partICD  = s.Key(particleICDKey)
		arkheICD = s.Key(arkheICDKey)
		a1       = s.Key(clorindeA1BuffKey)
		a4       = s.Key(clorindeA4BuffKey)
		c1ICD    = s.Key(c1IcdKey)
		c6ICD    = s.Key(c6IcdKey)
		shadeICD = s.Key(c6GlimbrightIcdKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			flat.Refuse("clorinde %v[%v=%v]", a, k, v)
		}
	}
	c.N0 = func() {
		c.N0Xingqiu, c.N0Yelan = 14, 4
		if c.StatusIsActive(watch) {
			c.N0Xingqiu, c.N0Yelan = 10, 5
		}
	}
	c.KeepsNormals = func() bool {
		st.cut = 0
		return false
	}
	c.Fields = map[string]func() int{"normal": func() int {
		if c.StatusIsActive(watch) {
			return st.cut + 1
		}
		return c.NormalCounter + 1
	}}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(watch) }
	debtRatio := func() float64 { return c.Debt() / c.MaxHP() }
	heals := healingBOL
	if asc >= 4 {
		heals = 1
	}
	c.NoHeal = func(amt float64) bool {
		own := st.lunge
		st.lunge = false // only this heal is her own: one that an effect answers it with comes before it is over
		if own || !c.StatusIsActive(watch) {
			return false
		}
		c.AddDebt(amt * heals)
		return true
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 2*60, true)
		s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 3 {
				ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
			}
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}

	// attack in the skill state
	electro := flat.Info{
		ActorIndex:     c.Index,
		AttackTag:      attacks.AttackTagNormal,
		ICDTag:         attacks.ICDTagNormalAttack,
		StrikeType:     attacks.StrikeTypeSlash,
		Element:        attributes.Electro,
		Durability:     25,
		IgnoreInfusion: true,
	}
	var shots [2][skillHitNum]flat.Info // without and with a full bond of life
	var shotFrames [skillHitNum][][]int
	for n := range skillHitNum {
		ai := electro
		ai.StrikeType = attacks.StrikeTypeDefault
		ai.Abil = fmt.Sprintf("Swift Hunt (Piercing Shot) %d", n)
		ai.Mult = skillEnhancedNA[c.TalentSkill()]
		ai.At = s.Pattern(combat.NewBoxHitOnTarget(s.Target(), nil, 2, 14))
		shots[0][n] = ai
		ai.Abil = fmt.Sprintf("Swift Hunt (Normal shot) %d", n)
		ai.Mult = skillNA[c.TalentSkill()]
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.6))
		shots[1][n] = ai
		for range normalHitNum {
			shotFrames[n] = append(shotFrames[n], skillAttackFrames[n])
		}
	}
	aiArkhe := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Surging Blade",
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Electro,
		Mult:               arkheDamage[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4.5)),
	}
	shoot := flat.Fn(func(x int) {
		s.QueueAttack(&shots[x&1][x>>1], 0, 0, particle)
		if !c.StatusIsActive(arkheICD) {
			s.QueueAttack(&aiArkhe, arkheHitmark, arkheHitmark)
			c.AddStatus(arkheICD, arkheCD*60, true)
		}
		if x&1 == 0 {
			c.AddDebtRatio(skillBOLGain)
		}
	})
	c.Attack = func(flat.Params) flat.Anim {
		if c.StatusIsActive(watch) {
			n := st.cut
			full := 0
			if debtRatio() >= 1 {
				full = 1
			}
			c.QueueTask(shoot, n<<1|full, skillAttackHitmarks[n])
			if st.cut++; st.cut == skillHitNum {
				st.cut = 0
			}
			a := c.NormalAnim(shotFrames[n], skillAttackHitmarks[n])
			a.Length = frames.AtkSpdAdjust(a.Length, a.AtkSpd)
			a.CanQueue = frames.AtkSpdAdjust(a.CanQueue, a.AtkSpd)
			return a
		}
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charge",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagNormalAttack,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Physical,
		Durability:   25,
		Mult:         charge[c.TalentAttack()],
		HitlagFactor: 0.02,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, chargeRadius)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiNone := electro
	aiNone.HitlagFactor = 0.01
	aiLow, aiFull := aiNone, aiNone
	aiNone.Abil, aiNone.Mult = "Impale the Night (0% BoL)", skillLungeNoBOL[c.TalentSkill()]
	aiNone.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.6))
	aiLow.Abil, aiLow.Mult = "Impale the Night (<100% BoL)", skillLungeLowBOL[c.TalentSkill()]
	aiLow.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.8))
	aiFull.Abil, aiFull.Mult, aiFull.At = "Impale the Night (100%+ BoL)", skillLungeFullBOL[c.TalentSkill()], aiLow.At
	heal := flat.Fn(func(full int) {
		amt := c.Debt() * skillLungeLowBOLHeal
		if full != 0 {
			amt = c.Debt() * skillLungeFullBOLHeal
		}
		st.lunge = true
		s.Heal(c.Index, c.Index, amt, c.Stat(attributes.Heal))
		st.lunge = false
	})
	aiShade := electro
	aiShade.Abil = "Glimbright Shade (C6)"
	aiShade.ICDGroup = attacks.ICDGroupClorindeElementalArt
	aiShade.Mult = c6GlimbrightAtkP
	aiShade.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 8))
	shade := flat.Fn(func(int) {
		if !c.StatusIsActive(watch) || c.StatusIsActive(shadeICD) {
			return
		}
		st.c6--
		c.AddStatus(shadeICD, 1*60, true)
		s.QueueAttack(&aiShade, 0, 0)
	})
	c6CR := flat.StatMod{Key: s.Key("clorinde-c6-cr-bonus"), Dur: c6Icd, Stat: attributes.CR, Val: 0.1}
	c6CD := flat.StatMod{Key: s.Key("clorinde-c6-cd-bonus"), Dur: c6Icd, Stat: attributes.CD, Val: 0.7}
	c.Skill = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(watch) {
			c.AddStatus(watch, skillStart+skillStateDuration*60, true)
			if cons >= 6 {
				st.c6 = 6
				if !c.StatusIsActive(c6ICD) {
					c.AddStatus(c6ICD, c6Icd, true)
					c.AddStatMod(c6CR)
					c.AddStatMod(c6CD)
				}
			}
			c.SetCDWithDelay(action.ActionSkill, skillCD, skillStart)
			return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
		}
		st.cut = 0
		switch ratio := debtRatio(); {
		case ratio >= 1:
			for range 3 {
				s.QueueAttack(&aiFull, skillDashHitmark, skillDashHitmark, particle)
			}
			c.QueueTask(heal, 1, skillHealFrame)
			if cons >= 6 && st.c6 > 0 {
				c.QueueTask(shade, 0, 37)
			}
		case math.Abs(ratio) < tolerance:
			s.QueueAttack(&aiNone, skillDashHitmark, skillDashHitmark, particle)
		default:
			s.QueueAttack(&aiLow, skillDashHitmark, skillDashHitmark, particle)
			c.QueueTask(heal, 0, skillHealFrame)
		}
		return flat.AbilAnim(skillDashFrames, skillDashFrames[action.ActionSkill], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Last Lightfall",
		AttackTag:        attacks.AttackTagElementalBurst,
		ICDTag:           attacks.ICDTagElementalBurst,
		StrikeType:       attacks.StrikeTypeSlash,
		Element:          attributes.Electro,
		Durability:       25,
		Mult:             burstDamage[c.TalentBurst()],
		HitlagHaltFrames: 0.1,
		At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1}, 11.2, 9)),
	}
	bond := flat.Fn(func(int) { c.AddDebtRatio(burstBOL[c.TalentBurst()]) })
	c.Burst = func(flat.Params) flat.Anim {
		for _, m := range burstHitmarks {
			s.QueueAttack(&aiBurst, m, m)
		}
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(14)
		c.QueueTask(bond, 0, 13)
		fr := burstFrames
		if c.StatusIsActive(watch) {
			fr = burstSkillStateFrames
		}
		return flat.AbilAnim(fr, fr[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			percent, most := a1PercentBuff, float64(a1FlatDmg)
			if cons >= 2 {
				percent, most = c2A1PercentBuff, c2A1FlatDmg
			}
			drop := flat.Fn(st.a1.drop)
			bonus := func(h *flat.Hit) {
				switch h.AttackTag {
				case attacks.AttackTagNormal:
					if h.Element != attributes.Electro {
						return
					}
				case attacks.AttackTagElementalBurst:
				default:
					return
				}
				atk := h.Stats[attributes.BaseATK]*(1+h.Stats[attributes.ATKP]) + h.Stats[attributes.ATK]
				h.FlatDmg += min(atk*percent*float64(st.a1.count()), most)
			}
			s.OnReact(func(*flat.Hit) {
				c.QueueTask(drop, st.a1.add(s.F, 3), clordineA1BuffDuration)
				c.AddAttackMod(a1, clordineA1BuffDuration, true, bonus)
			}, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.Aggravate, flat.Quicken, flat.Hyperbloom,
				flat.Overload, flat.SwirlElectro, flat.CrystallizeElectro)
		}
		if asc >= 4 {
			drop := flat.Fn(st.a4.drop)
			crit := func() float64 { return float64(st.a4.count()) * a4CritBuff }
			s.OnDebt(func(char int, change float64) {
				if char != c.Index {
					return
				}
				if st.prevDebt >= 1 && math.Abs(change) >= tolerance {
					c.QueueTask(drop, st.a4.add(s.F, 2), clordineA4BuffDuration)
					c.AddStatMod(flat.StatMod{Key: a4, Dur: clordineA4BuffDuration, Hitlag: true, Stat: attributes.CR, Fn: crit})
				}
				st.prevDebt = debtRatio()
			})
		}
		if cons >= 1 {
			aiC1 := electro
			aiC1.Abil = "Nightwatch Shade (C1)"
			aiC1.ICDGroup = attacks.ICDGroupClorindeElementalArt
			aiC1.Mult = c1AtkP
			aiC1.HitlagFactor = 0.01
			aiC1.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: -3}, 4))
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !c.StatusIsActive(watch) || c.StatusIsActive(c1ICD) || h.AttackTag != attacks.AttackTagNormal ||
					h.Element != attributes.Electro || h.ActorIndex != c.Index {
					return
				}
				c.AddStatus(c1ICD, c1Icd, false)
				for _, m := range c1Hitmarks {
					s.QueueAttack(&aiC1, m, m, particle)
				}
			})
		}
		if cons >= 4 {
			c.AddAttackMod(s.Key("clorinde-c4-burst-bonus"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += min(debtRatio()*100*0.02, 2)
				}
			})
		}
	}
}
