package jahoda

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Jahoda, newFlat, "069ac4d60dadb331") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 13, 11
	cons, asc := c.Cons, c.Base.Ascension
	full := s.Moonsign() >= 2
	type robot struct {
		ele attributes.Element
		dmg float64
	}
	st := flat.Keep(s, &struct {
		absorb   attributes.Element // what is in the flask
		gauge    int
		pursuit  int // how long the pursuit is or was
		skill    int // frame of the skill whose pursuit goes on
		anim     int // frame of the skill that made the animation
		meowball int
		travel   int
		burst    int
		robots   [4]robot
	}{absorb: attributes.NoElement})
	var (
		shadow  = s.Key(shadowPursuitKey)
		meowK   = s.Key(meowballKey)
		meowICD = s.Key(meowballFlatEnergyICDKey)
		partICD = s.Key(particleICDKey)
		burstK  = s.Key(burstKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim || a == action.ActionSkill):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("jahoda %v[%v=%v]", a, k, v)
			}
		}
	}
	travelOf := func(p flat.Params, usual int) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return usual
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:   c.Index,
				Abil:         fmt.Sprintf("Normal %v", n),
				AttackTag:    attacks.AttackTagNormal,
				StrikeType:   attacks.StrikeTypePierce,
				Element:      attributes.Physical,
				Durability:   25,
				Mult:         mult[c.TalentAttack()],
				HitlagFactor: 0.01,
				At:           box,
			})
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		travel := travelOf(p, 10)
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i := range normals[n] {
			s.QueueAttack(&normals[n][i], marks[i], marks[i]+travel)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Anemo,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil, aims[0].Element, aims[0].Mult = "Aimed Shot", attributes.Physical, aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		m := aimedHitmarks[hold]
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, m, m+travelOf(p, 10))
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// what the elements of the team do for the burst: the most frequent one, and with C2 the next one
	dmgMult, healMult, robots, interval := 1.0, 1.0, 2, 140.0
	if asc >= 1 {
		count := map[attributes.Element]int{}
		for _, x := range s.Ref.Player.Chars() {
			count[x.Base.Element]++
		}
		pick := func(but attributes.Element) attributes.Element {
			r, most := attributes.NoElement, 0
			for _, e := range elePriority {
				if e != but && count[e] > most {
					r, most = e, count[e]
				}
			}
			return r
		}
		give := func(e attributes.Element) {
			switch e {
			case attributes.Pyro:
				dmgMult = 1.3
			case attributes.Hydro:
				healMult = 1.2
			case attributes.Electro:
				robots++
			case attributes.Cryo:
				interval *= 0.9
			}
		}
		first := pick(attributes.NoElement)
		give(first)
		if cons >= 2 && full {
			give(pick(first))
		}
	}

	// both the flask and the robots take the element of an enemy within 5m
	near, _ := s.Target().AttackWillLand(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	aura := func(first attributes.Element) attributes.Element {
		if !near {
			return attributes.NoElement
		}
		if first != attributes.NoElement && s.AuraContains(first) {
			return first
		}
		for _, e := range elePriority {
			if s.AuraContains(e) {
				return e
			}
		}
		return attributes.NoElement
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.5*60, false)
		s.QueueParticle(4, attributes.Anemo, c.ParticleDelay)
	}
	aiFilled := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Filled Treasure Flask",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       filledFlask[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2.5}, 5)),
	}
	aiUnfilled := aiFilled
	aiUnfilled.Abil, aiUnfilled.Mult = "Unfilled Treasure Flask", unfilledFlask[c.TalentSkill()]
	aiMeow := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Meowball",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Durability: 25,
		Mult:       meowball[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 4)),
	}
	aiC1 := aiMeow
	aiC1.Abil, aiC1.ICDTag, aiC1.ICDGroup = "Meowball (C1)", attacks.ICDTagJahodaCons, attacks.ICDGroupJahodaCons
	energy := func(*flat.Hit) {
		if c.StatusIsActive(meowICD) {
			return
		}
		c.AddEnergy(2)
		c.AddStatus(meowICD, 3.5*60, true)
	}
	var c1 flat.CB
	if cons >= 1 {
		c1 = func(h *flat.Hit) {
			if s.Rand.Float64() < 0.5 {
				return
			}
			ai := aiC1
			ai.Element = h.Element
			s.QueueAttack(&ai, 0, st.travel+c1BounceHitmark)
		}
	}
	consume := flat.Fn(func(src int) {
		if src == st.meowball {
			st.gauge = max(st.gauge-10, 0)
		}
	})
	var meow flat.Fn
	meow = func(src int) {
		if src != st.meowball || !c.StatusIsActive(meowK) || st.gauge <= 0 {
			return
		}
		s.After(consume, src, 0)
		ai := aiMeow
		ai.Element = st.absorb
		s.QueueAttack(&ai, 0, st.travel, energy, c1)
		s.After(meow, src, meowballHitmarkInterval)
	}
	c6 := [...]flat.StatMod{
		{Key: s.Key(c6Key), Dur: 20 * 60, Hitlag: true, Stat: attributes.CR, Extra: true, Val: 0.05},
		{Key: s.Key(c6Key + "#cd"), Dur: 20 * 60, Hitlag: true, Stat: attributes.CD, Extra: true, Val: 0.40},
	}
	drain := flat.Fn(func(src int) {
		if src != st.skill {
			return
		}
		st.pursuit = s.F - src
		if c.StatusIsActive(shadow) {
			c.SetCD(action.ActionSkill, skillCD+skillWindup)
			c.DeleteStatus(shadow)
			st.skill = -1
		}
		if st.gauge < flaskGaugeMax {
			s.QueueAttack(&aiUnfilled, 0, unfillHitmark, particle)
			return
		}
		st.meowball = s.F
		s.QueueAttack(&aiFilled, 0, fillHitmark, particle)
		if !full {
			return
		}
		if cons >= 6 {
			for _, x := range s.Chars {
				if x.Ref.Moonsign >= 1 {
					x.AddStatMod(c6[0])
					x.AddStatMod(c6[1])
				}
			}
		}
		s.After(meow, s.F, firstMeowballFirstHitmark)
		c.AddStatus(meowK, firstMeowballFirstHitmark+(flaskGaugeMax/10-1)*meowballHitmarkInterval, false)
	})
	var fill flat.Fn
	fill = func(src int) {
		if src != st.skill {
			return
		}
		e := aura(st.absorb)
		st.pursuit = s.F - src
		if e != attributes.NoElement {
			amount := flaskFillWeakValue
			if st.absorb == attributes.NoElement {
				st.absorb = e
			}
			if e == st.absorb {
				amount = flaskFillValue
			}
			st.gauge = min(st.gauge+amount, flaskGaugeMax)
			if st.gauge >= flaskGaugeMax {
				s.After(drain, src, drainFlaskHitmark)
			}
		}
		c.QueueTask(fill, src, flaskFillInterval)
	}
	pursue := flat.Fn(func(int) {
		c.AddStatus(shadow, shadowPursuitMaxDuration, false)
		c.QueueTask(fill, st.skill, firstFlaskFillDelay)
		s.After(drain, st.skill, shadowPursuitMaxDuration)
	})
	after := func(next action.Action) int {
		if st.anim != st.skill {
			return st.pursuit + skillCancelFrames[next]
		}
		if next == action.ActionSkill {
			return skillFrames[action.ActionSkill]
		}
		return s.F - st.anim + skillCancelFrames[next]
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(shadow) {
			s.After(drain, st.skill, 0)
			return flat.AbilAnim(skillCancelFrames, skillCancelFrames[action.ActionDash], action.SkillState)
		}
		st.travel = travelOf(p, 13)
		st.skill, st.anim = s.F, s.F
		st.meowball = -1
		c.DeleteStatus(meowK)
		st.absorb, st.gauge = attributes.NoElement, 0
		st.pursuit = shadowPursuitMaxDuration
		s.After(pursue, 0, skillWindup)
		return flat.Anim{
			Fn:       after,
			Length:   skillWindup + shadowPursuitMaxDuration + skillCancelFrames[action.ActionJump],
			CanQueue: skillCancelFrames[action.ActionDash],
			State:    action.SkillState,
		}
	}

	// burst
	lvl := c.TalentBurst()
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hidden Aces: Seven Tools of the Hunter",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[lvl],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 5)),
	}
	a4 := flat.StatMod{Key: s.Key("jahoda-a4"), Dur: 6 * 60, Hitlag: true, Stat: attributes.EM, Val: 100}
	heal := flat.Fn(func(src int) {
		if src != st.burst {
			return
		}
		if x := s.ActiveChar(); x.HPRatio() > 0.7 {
			if asc >= 4 {
				x.AddStatMod(a4)
			}
			low, least := -1, 2.0
			for i, x := range s.Chars {
				if x.HP() > 0 && x.HPRatio() < least {
					low, least = i, x.HPRatio()
				}
			}
			if low >= 0 {
				s.Heal(c.Index, low, (burstAdditionalHealFlat[lvl]+burstAdditionalHealPP[lvl]*c.TotalAtk())*healMult, c.Stat(attributes.Heal))
			}
		}
		s.Heal(c.Index, s.Active(), (burstHealFlat[lvl]+burstHealPP[lvl]*c.TotalAtk())*healMult, c.Stat(attributes.Heal))
	})
	heals := flat.Fn(func(src int) {
		for i := 0; i < burstDuration-firsHealTickDelay; i += healInterval {
			s.After(heal, src, i)
		}
	})
	aiRobot := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Purrsonal Coordinated Assistance Robot DMG",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDGroup:   attacks.ICDGroupJahodaBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1.2)),
	}
	tags := map[attributes.Element]attacks.ICDTag{
		attributes.Pyro:    attacks.ICDTagElementalBurstPyro,
		attributes.Hydro:   attacks.ICDTagElementalBurstHydro,
		attributes.Electro: attacks.ICDTagElementalBurstElectro,
		attributes.Cryo:    attacks.ICDTagElementalBurstCryo,
	}
	// the argument of both is the frame of the burst and the number of the robot
	var strike, look flat.Fn
	strike = func(arg int) {
		if arg>>2 != st.burst || !c.StatusIsActive(burstK) {
			return
		}
		r := &st.robots[arg&3]
		ai := aiRobot
		ai.Element, ai.ICDTag, ai.FlatDmg = r.ele, tags[r.ele], r.dmg
		s.QueueAttack(&ai, 0, 0)
		s.After(strike, arg, int(interval))
	}
	look = func(arg int) {
		if arg>>2 != st.burst || !c.StatusIsActive(burstK) {
			return
		}
		e := aura(attributes.NoElement)
		if e == attributes.NoElement {
			s.After(look, arg, int(interval/3))
			return
		}
		st.robots[arg&3] = robot{e, burstSkill[lvl] * c.TotalAtk() * dmgMult}
		if cons >= 4 {
			c.AddEnergy(4)
		}
		s.After(strike, arg, firstRobotHitmarkDelay)
	}
	c.Burst = func(flat.Params) flat.Anim {
		if c.StatusIsActive(shadow) {
			s.Fail(errors.New("burst called in skill state"))
			return flat.Anim{}
		}
		st.burst = s.F
		c.AddStatus(burstK, burstDuration, false)
		s.QueueAttack(&aiBurst, 0, burstHitmark)
		c.QueueTask(heals, s.F, firsHealTickDelay)
		if full {
			for i := range robots {
				s.After(look, s.F<<2|i, firstRobotAbsorbDelay+robotAbsorptionInterval*i)
			}
		}
		c.SetCDWithDelay(action.ActionBurst, burstCD, 1)
		c.ConsumeEnergy(13)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	return nil
}
