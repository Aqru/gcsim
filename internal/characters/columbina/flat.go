package columbina

import (
	"errors"

	"fmt"

	"github.com/genshinsim/gcsim/internal/frames"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Columbina, newFlat, "37d260c26d7b3e7d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 10, 10
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		skillSrc, burstSrc int
		gravity            [3]float64
		pulls              bool // gravity grows
		last               lunarReaction
		a1, dews           int
		speed              float64
		windup             int
	}{last: -1})
	var (
		skillOn  = s.Key(skillKey)
		gravity  = s.Key(gravityKey)
		partICD  = s.Key(particleICDKey)
		burstOn  = s.PublicStatus(burstKey)
		buff     = s.Key(burstBuffKey)
		a1K      = s.Key(a1Key)
		dewICD   = s.Key(moonridgeDewICDKey)
		dewTimer = s.Key(moonridgeDewTimerKey)
		c1ICD    = s.Key(c1IcdKey)
		c2K      = s.Key(c2Key)
		c4ICD    = s.Key(c4IcdKey)
		c2Keys   = [3]flat.Key{LunarCharge: s.Key(c2LCKey), LunarBloom: s.Key(c2LBKey), LunarCrystallize: s.Key(c2LCrKey)}
		c6Keys   = [3]flat.Key{LunarCharge: s.Key(c6LCKey), LunarBloom: s.Key(c6LBKey), LunarCrystallize: s.Key(c6LCrKey)}
	)
	full := s.Moonsign() >= 2
	total := func() float64 {
		sum := 0.0
		for _, g := range st.gravity {
			sum += g
		}
		return sum
	}
	c.Numbers = map[string]func() float64{"gravity": total}
	c.Fields = map[string]func() int{"a1-stacks": func() int {
		if !c.StatModIsActive(a1K) {
			return 0
		}
		return st.a1
	}}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && s.Dew() > 0 {
			return 0
		}
		return -1
	}

	// attack
	var normals [normalHitNum]flat.Info
	var after [normalHitNum]func(action.Action) int
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
		after[n] = func(next action.Action) int { return frames.AtkSpdAdjust(attackFrames[n][next], st.speed) + st.windup }
	}
	c.Attack = func(flat.Params) flat.Anim {
		n, windup := c.NormalCounter, 0
		if x := s.State(); n == 0 && (x == action.NormalAttackState || x == action.ChargeAttackState) {
			windup = 2
		}
		at := attackHitmarks[n] + windup
		s.QueueAttack(&normals[n], at, at)
		a := c.NormalAnim(attackFrames, at)
		if windup != 0 {
			st.speed, st.windup = a.AtkSpd, windup
			a.Frames, a.Fn = nil, after[n]
			a.Length += windup
		}
		c.AdvanceNormal()
		return a
	}
	jumps := [2][]int{frames.InitAbilSlice(48), frames.InitAbilSlice(52)}
	errLifted := errors.New("xianyun jump not implemented")
	c.Jump = func(flat.Params) flat.Anim {
		if c.Lifted() {
			s.Fail(errLifted)
			return flat.Anim{}
		}
		f := jumps[0]
		if s.State() == action.DashState {
			f = jumps[1]
		}
		return flat.AbilAnim(f, f[0], action.JumpState)
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, chargeRadius)),
	}
	aiMoondew := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Moondew Cleanse",
		AttackTag:        attacks.AttackTagDirectLunarBloom,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Dendro,
		Mult:             chargeLB[c.TalentAttack()],
		UseHP:            true,
		IgnoreDefPercent: 1.0,
		At:               s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, chargeRadiusBloom)),
	}
	windup := func(chargeAfter, attackAfter, other int) int {
		switch s.State() {
		case action.ChargeAttackState:
			return chargeAfter
		case action.NormalAttackState:
			return attackAfter
		}
		return other
	}
	drink := flat.Fn(func(int) { s.ConsumeDew(1) })
	afterMoondew := func(next action.Action) int {
		if next == action.ActionCharge && s.Dew() <= 0 {
			return 89
		}
		return chargeLBFrames[next]
	}
	c.Charge = func(flat.Params) flat.Anim {
		if s.Dew() > 0 {
			w := windup(3, -5, 12)
			for _, h := range chargeHitmarkBloom {
				s.QueueAttack(&aiMoondew, h+w, h+w)
			}
			c.QueueTask(drink, 0, verdantDewFrame+w)
			a := flat.AbilAnim(chargeLBFrames, chargeLBFrames[action.ActionDash], action.ChargeAttackState)
			a.Frames, a.Fn = nil, afterMoondew
			return a
		}
		at := chargeHitmark + windup(3, -2, 15)
		s.QueueAttack(&aiCharge, at, at)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionDash], action.ChargeAttackState)
	}

	// gravity
	var pull [3]flat.Info
	for i, x := range [...]struct {
		mult   float64
		tag    attacks.AttackTag
		ele    attributes.Element
		abil   string
		radius float64
	}{
		LunarCharge:      {skillLC[c.TalentSkill()], attacks.AttackTagDirectLunarCharged, attributes.Electro, "Gravity Interference (Lunar-Charged)", 6},
		LunarBloom:       {skillLB[c.TalentSkill()], attacks.AttackTagDirectLunarBloom, attributes.Dendro, "Gravity Interference (Lunar-Bloom)", 0.5},
		LunarCrystallize: {skillLCr[c.TalentSkill()], attacks.AttackTagDirectLunarCrystallize, attributes.Geo, "Gravity Interference (Lunar-Crystallize)", 6},
	} {
		pull[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             x.abil,
			AttackTag:        x.tag,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          x.ele,
			UseHP:            true,
			IgnoreDefPercent: 1.0,
			Mult:             x.mult,
			At:               s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, x.radius)),
		}
	}
	flats := flat.Keep(s, &flat.Slots{})
	pullHit := flat.Fn(func(x int) {
		r := lunarReaction(x >> 8)
		ai := pull[r]
		ai.FlatDmg = flats.Get(x & 255)
		travel := 0
		if r == LunarBloom {
			travel = skillLBTravel
		}
		s.QueueAttack(&ai, 0, travel)
	})
	var count [3]int // of the team, for a pull without gravity
	for _, x := range s.Ref.Player.Chars() {
		switch x.Base.Element {
		case attributes.Electro:
			count[LunarCharge]++
		case attributes.Dendro:
			count[LunarBloom]++
		case attributes.Geo:
			count[LunarCrystallize]++
		}
	}
	usual := lunarReaction(argmax(count[0], count[1], count[2]))
	var c2Mods [info.MaxChars][3]flat.StatMod
	for i := range c2Mods {
		part := func(r lunarReaction, stat attributes.Stat, part float64) {
			c2Mods[i][r] = flat.StatMod{Key: c2Keys[r], Dur: 8 * 60, Stat: stat, Fn: func() float64 {
				if s.Active() != i {
					return 0
				}
				return part * c.MaxHP()
			}}
		}
		part(LunarCharge, attributes.ATK, 0.01)
		part(LunarCrystallize, attributes.DEF, 0.01)
		part(LunarBloom, attributes.EM, 0.0035)
	}
	crit := flat.StatMod{Key: a1K, Dur: 10 * 60, Hitlag: true, Stat: attributes.CR, Fn: func() float64 { return 0.05 * float64(st.a1) }}
	gravityTick := func(clear bool) {
		r, most := usual, 0.0
		for i, g := range st.gravity {
			if g > most {
				r, most = lunarReaction(i), g
			}
		}
		if clear {
			st.gravity = [3]float64{}
		}
		if asc >= 1 {
			if !c.StatModIsActive(a1K) {
				st.a1 = 1
			} else {
				st.a1 = min(st.a1+1, 3)
			}
			c.AddStatMod(crit)
		}
		if cons >= 1 {
			switch r {
			case LunarCharge:
				s.ActiveChar().AddEnergy(6)
			case LunarCrystallize:
				s.AddShield(flat.Shield{
					Type:    shield.ColumbinaC1,
					Owner:   c.Index,
					Target:  c.Index,
					HP:      0.12 * c.MaxHP(),
					Ele:     attributes.Hydro,
					Expires: s.F + 8*60,
				})
			}
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: c2K, Dur: 8 * 60, Stat: attributes.HPP, Val: 0.4})
			if full {
				for _, x := range s.Chars {
					for i, k := range c2Keys {
						if lunarReaction(i) != r {
							x.DeleteStatMod(k)
						}
					}
					x.AddStatMod(c2Mods[x.Index][r])
				}
			}
		}
		dmg := 0.0
		if cons >= 4 {
			c.AddEnergy(4)
			if !c.StatusIsActive(c4ICD) {
				c.AddStatus(c4ICD, 15*60, true)
				if r == LunarBloom {
					dmg = 0.025 * c.MaxHP()
				} else {
					dmg = 0.125 * c.MaxHP()
				}
			}
		}
		x := flats.Put(dmg) | int(r)<<8
		for _, d := range skillHitmarks[r] {
			c.QueueTask(pullHit, x, d)
		}
	}
	rate := 0.0
	if cons >= 2 {
		rate = 0.34
	}
	var accum flat.Fn
	accum = func(int) {
		if !c.StatusIsActive(gravity) || !c.StatusIsActive(skillOn) {
			st.pulls = false
			return
		}
		st.pulls = true
		if st.last >= 0 { // -1: damage came before any reaction
			st.gravity[st.last] += 10 * 0.05 * (1 + rate)
		}
		if total() >= gravityMax {
			gravityTick(true)
		}
		c.QueueTask(accum, 0, 0.05*60)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Skill",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		UseHP:      true,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	aiTick := aiSkill
	aiTick.Abil = "Skill (DoT)"
	aiTick.Mult = skillDoT[c.TalentSkill()]
	if !full {
		aiTick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4))
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 3*60, false)
		n := 2.0
		if s.Rand.Float64() < 0.67 {
			n = 1
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	var tick flat.Fn
	tick = func(src int) {
		if st.skillSrc != src || !c.StatusIsActive(skillOn) {
			return
		}
		s.QueueAttack(&aiTick, 0, 0, particle)
		s.After(tick, src, 117)
	}
	cast := flat.Fn(func(int) {
		s.QueueAttack(&aiSkill, 0, 0)
		if !c.StatusIsActive(skillOn) {
			st.gravity = [3]float64{}
			st.skillSrc = s.F
			c.QueueTask(tick, s.F, 117)
		}
		c.AddStatus(skillOn, 25*60, true)
		if cons >= 1 && !c.StatusIsActive(c1ICD) {
			gravityTick(false)
			c.AddStatus(c1ICD, 15*60, true)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		c.QueueTask(cast, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 17*60, 20)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst; everybody always stands in its field
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Burst",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 50,
		UseHP:      true,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.5}, 6.5)),
	}
	bonus := burstBuff[c.TalentBurst()]
	raise := func(ai *flat.Info) float64 {
		if ai.AttackTag.IsLunar() {
			return bonus
		}
		return 0
	}
	give := flat.Fn(func(src int) {
		if st.burstSrc != src {
			return
		}
		for _, x := range s.Chars {
			x.AddReactBonusMod(buff, withinTimer, true, raise)
		}
	})
	field := flat.Fn(func(int) {
		st.burstSrc = s.F
		s.StatusAdd(burstOn, burstDur)
		for i := 0; i <= burstDur; i += 0.8 * 60 {
			s.After(give, s.F, i)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		s.After(field, 0, burstField)
		c.ConsumeEnergy(6)
		c.SetCD(action.ActionBurst, 15*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	newMonth := flat.Fn(func(int) { st.dews = 0 })

	return func() {
		reactions := [...]flat.React{LunarCharge: flat.LunarCharged, LunarBloom: flat.LunarBloom, LunarCrystallize: flat.LunarCrystallize}
		for i, r := range reactions {
			s.OnReact(func(*flat.Hit) {
				if !c.StatusIsActive(skillOn) {
					return
				}
				st.last = lunarReaction(i)
				c.AddStatus(gravity, 2*60, false)
				if !st.pulls {
					accum(0)
				}
			}, r)
		}
		s.OnEnemyDamage(func(h *flat.Hit) {
			if !h.AttackTag.IsReaction() || !h.AttackTag.IsLunar() || !c.StatusIsActive(skillOn) {
				return
			}
			c.AddStatus(gravity, 2*60, false)
			if !st.pulls {
				accum(0)
			}
			switch h.AttackTag {
			case attacks.AttackTagDirectLunarCharged, attacks.AttackTagReactionLunarCharge:
				st.last = LunarCharge
			case attacks.AttackTagDirectLunarBloom:
				st.last = LunarBloom
			default:
				st.last = LunarCrystallize
			}
		})
		if asc >= 4 {
			twice := func(*flat.Hit) {
				if c.ReactBonusModIsActive(buff) {
					s.ExtraLunarHits(0.33)
				} else {
					s.ExtraLunarHits(0)
				}
			}
			s.OnReact(twice, flat.LunarCharged, flat.LunarCrystallize)
			s.OnReact(func(*flat.Hit) {
				if !c.ReactBonusModIsActive(buff) || c.StatusIsActive(dewICD) || st.dews >= 3 {
					return
				}
				c.AddStatus(dewICD, 0.05*60, true)
				st.dews++
				s.AddMoonridgeDew()
				if !c.StatusIsActive(dewTimer) {
					c.AddStatus(dewTimer, 18*60, true)
					c.QueueTask(newMonth, 0, 18*60)
				}
			}, flat.LunarBloom)
		}
		base := func() float64 { return min(c.MaxHP()/1000.0*0.002, 0.07) }
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.AttackTag.IsLunarDirect() {
				h.BaseDmgBonus += base()
			}
		})
		s.OnContribution(func(h *flat.Hit) {
			if h.AttackTag.IsLunarReact() {
				h.BaseDmgBonus += base()
			}
		})
		if cons >= 1 {
			up := elevation[cons]
			s.OnApply(func(h *flat.Hit) {
				if h.AttackTag.IsLunarDirect() {
					h.Elevation += up
				}
			})
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag.IsLunarReact() {
					h.Elevation += up
				}
			})
		}
		if cons >= 6 {
			s.OnContribution(func(h *flat.Hit) {
				x := s.Chars[h.ActorIndex]
				if h.Element == attributes.Electro && x.AttackModIsActive(c6Keys[LunarCharge]) ||
					h.Element == attributes.Geo && x.AttackModIsActive(c6Keys[LunarCrystallize]) {
					h.Stats[attributes.CD] += 0.8
				}
			})
			for i, r := range reactions {
				ele := pull[i].Element
				mod := func(h *flat.Hit) {
					if h.Element == ele || h.Element == attributes.Hydro {
						h.Stats[attributes.CD] += 0.8
					}
				}
				s.OnReact(func(*flat.Hit) {
					if !c.ReactBonusModIsActive(buff) {
						return
					}
					for _, x := range s.Chars {
						x.AddAttackMod(c6Keys[i], 8*60, true, mod)
					}
				}, r)
			}
		}
	}
}
