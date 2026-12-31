package lyney

import (
	"errors"
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Lyney, newFlat, "321701940ee6828b") }

// flatHat is a Grin-Malkin Hat. Attacks reach it, but it takes no damage.
type flatHat struct {
	id      int
	drained bool
	mine    bool // it stands at Lyney, not at the enemy
	ele     attributes.Element
	snap    attributes.Stats
}

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 12, 5
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		hats     [2]flatHat // the oldest first
		n, last  int
		surplus  int
		c2, c2Of int
		heal     [2]float64 // of the skill that has been cast: amount and bonus
	}{})
	boomTravel := 36
	if v, ok := c.Param("pyrotechnic_travel"); ok {
		if v < 0 {
			flat.Refuse("lyney pyrotechnic_travel=%v", v)
		}
		boomTravel = v
	}
	if v, ok := c.Param("c2_stacks"); ok {
		st.c2 = max(0, min(3, v))
	}
	maxHats := 1
	if cons >= 1 {
		maxHats = 2
	}
	var (
		inBurst  = s.Key(burstKey)
		mark     = s.Key(burstMarkKey)
		partICD  = s.Key(particleICDKey)
		thornICD = s.Key(skillAlignedICDKey)
		hatK     = s.Key(grinMalkinHatKey)
		c1ICDK   = s.Key(c1ICDKey)
		c4       = s.Key("lyney-c4")
		errAim   = errors.New("cannot use aim after n4")
	)
	c.Fields = map[string]func() int{"propSurplusStacks": func() int { return st.surplus }}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(inBurst) }
	c.Invalid = func(a action.Action) error {
		if a == action.ActionAim && c.NormalCounter == 0 {
			if _, last := s.LastAction(); last == action.ActionAttack {
				return errAim
			}
		}
		return nil
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && v < 1<<12 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && k == "c6_travel" && v >= 0 && v < 1<<12:
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv2):
			default:
				flat.Refuse("lyney %v[%v=%v]", a, k, v)
			}
		}
	}
	or10 := func(p flat.Params, k string) int {
		if v, ok := p[k]; ok {
			return v
		}
		return 10
	}

	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) { s.AddResistMod(c4, 6*60, attributes.Pyro, -0.20) }
	}
	var onA1 flat.CB
	if asc >= 1 {
		onA1 = func(*flat.Hit) { c.AddEnergy(3) }
	}
	addSurplus := func() { st.surplus = min(st.surplus+1, 5) }

	// attack
	arrow := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum][]flat.Info
	for n := range attack {
		for _, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex: c.Index,
				Abil:       fmt.Sprintf("Normal %v", n),
				AttackTag:  attacks.AttackTagNormal,
				StrikeType: attacks.StrikeTypePierce,
				Element:    attributes.Physical,
				Durability: 25,
				Mult:       mult[c.TalentAttack()],
				At:         arrow,
			})
		}
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		travel := or10(p, "travel")
		marks := attackReleases[n]
		for i, m := range marks {
			s.QueueAttack(&normals[n][i], m, m+travel)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// hats
	aiBoom := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Pyrotechnic Strike",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagLyneyEndBoom,
		ICDGroup:   attacks.ICDGroupLyneyExtra,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       propPyrotechnic[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
	}
	aiBang := aiBoom
	aiBang.ICDTag = attacks.ICDTagLyneyEndBoomEnhanced
	aiBang.StrikeType = attacks.StrikeTypeBlunt
	aiBang.PoiseDMG = 90
	var bangAt [2]*flat.Pattern
	for i, pos := range []info.Point{s.Target().Pos(), s.Player().Pos()} {
		bangAt[i] = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 3.5))
	}
	// leave takes the hat away with its last attack
	leave := func(i int, ai flat.Info, delay int) {
		h := &st.hats[i]
		var a1 flat.CB
		if h.drained {
			a1 = onA1
			if asc >= 1 {
				ai.Mult += 0.8
			}
		}
		ai.Element = h.ele
		s.QueueAttackWithSnap(&ai, &h.snap, c.Base.Level, delay, a1, onC4)
		if i == 0 {
			st.hats[0] = st.hats[1]
		}
		st.n--
	}
	expire := flat.Fn(func(id int) {
		for i := range st.n {
			if st.hats[i].id == id {
				leave(i, aiBoom, boomTravel)
				return
			}
		}
	})
	addHat := func(mine, drained bool, dur int) {
		if st.n == maxHats {
			leave(0, aiBoom, boomTravel)
		}
		c.AddStatus(hatK, dur, false)
		st.last++
		h := &st.hats[st.n]
		h.id, h.mine, h.drained = st.last, mine, drained
		ai := aiBoom
		c.Snapshot(&ai, &h.snap)
		h.ele = ai.Element
		st.n++
		s.QueueGadgetTask(expire, h.id, dur)
	}

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Pyro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     0.12 * 60,
		HitlagFactor:         0.01,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   arrow,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	aiProp := aims[1]
	aiProp.Abil = "Fully-Charged Aimed Shot (Prop Arrow)"
	aiProp.Mult = prop[c.TalentAttack()]
	aiThorn := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Spiritbreath Thorn (" + c.Base.Key.String() + ")",
		AttackTag:  attacks.AttackTagExtra,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Pyro,
		Mult:       propAligned[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2)),
	}
	aiC6 := aiBoom
	aiC6.Abil = "Pyrotechnic Strike: Reprised (C6)"
	aiC6.Mult = propPyrotechnic[c.TalentAttack()] * 0.8
	drainHP := func() bool {
		r := c.HPRatio()
		if r < propSurplusHPDrainThreshold || math.Abs(r-propSurplusHPDrainThreshold) < propSurplusRoundingTolerance {
			return false
		}
		hp, most := c.HP(), c.MaxHP()
		amt := propSurplusHPDrainRatio * most
		if (hp-amt)/most <= propSurplusHPDrainThreshold {
			amt = hp - propSurplusHPDrainThreshold*most
		}
		s.Drain(c.Index, amt)
		addSurplus()
		return true
	}
	arrive := flat.Fn(func(drained int) {
		n := 1
		if cons >= 1 && !c.StatusIsActive(c1ICDK) {
			addSurplus()
			n = 2
			c.AddStatus(c1ICDK, c1ICD, true)
		}
		for range n {
			addHat(false, drained != 0, grinMalkinHatAimedDuration)
		}
		if !c.StatusIsActive(thornICD) {
			c.AddStatus(thornICD, skillAlignedICD, true)
			s.QueueAttack(&aiThorn, 42, 42, onC4)
		}
	})
	release := flat.Fn(func(x int) {
		if cons >= 6 {
			s.QueueAttack(&aiC6, 0, x>>16, onC4)
		}
		travel := x >> 1 & 0x7fff
		ai := aiProp
		ai.HitWeakPoint = x&1 == 1
		s.QueueAttack(&ai, 0, travel, onC4)
		drained := 0
		if drainHP() {
			drained = 1
		}
		c.QueueTask(arrive, drained, travel)
	})
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv2
		}
		travel := or10(p, "travel")
		if hold == attacks.AimParamLv2 {
			x := or10(p, "c6_travel")<<16 | travel<<1
			if p["weakspot"] == 1 {
				x |= 1
			}
			c.QueueTask(release, x, aimedPropRelease)
			return flat.AbilAnim(aimedPropFrames, aimedPropRelease, action.AimState)
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		m := aimedHitmarks[hold]
		s.QueueAttack(&ai, m, m+travel, onC4)
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	}

	// burst
	aiTick := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Wondrous Trick: Miracle Parade",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
	}
	aiFirework := aiTick
	aiFirework.Abil = "Wondrous Trick: Miracle Parade (Explosive Firework)"
	aiFirework.Mult = explosiveFirework[c.TalentBurst()]
	aiFirework.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 6))
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 4))
	var tick flat.Fn
	tick = func(int) {
		if !c.StatusIsActive(inBurst) {
			return
		}
		if near && !s.EnemyStatusIsActive(mark) {
			s.QueueAttack(&aiTick, 0, 0)
			s.EnemyStatus(mark, c.StatusDuration(inBurst), true)
		}
		c.QueueTask(tick, 0, burstInterval)
	}
	firework := flat.Fn(func(int) {
		if !c.StatusIsActive(inBurst) {
			return
		}
		c.DeleteStatus(inBurst)
		s.EnemyDeleteStatus(mark)
		s.QueueAttack(&aiFirework, 6, 6)
		addHat(true, false, grinMalkinHatBurstDuration)
		addSurplus()
	})
	begin := flat.Fn(func(int) {
		c.AddStatus(inBurst, burstDuration, true)
		c.QueueTask(tick, 0, burstFirstInterval)
		c.QueueTask(firework, 0, burstDuration)
	})
	c.Burst = func(flat.Params) flat.Anim {
		c.QueueTask(begin, 0, burstStart)
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(burstEnergyDelay)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSkill], action.BurstState)
	}

	// skill
	skillPos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 5.5}, s.Player().Direction())
	var lights [6]flat.Info // by stacks
	for i := range lights {
		lights[i] = aiTick
		lights[i].Abil = "Bewildering Lights"
		lights[i].AttackTag = attacks.AttackTagElementalArt
		lights[i].Mult = skill[c.TalentSkill()] + skillBonus[c.TalentSkill()]*float64(i)
		lights[i].At = s.Pattern(combat.NewCircleHitOnTarget(skillPos, nil, 5.5))
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, particleICD, true)
		s.QueueParticle(particleCount, attributes.Pyro, c.ParticleDelay)
	}
	light := flat.Fn(func(stacks int) {
		s.QueueAttack(&lights[stacks], 0, 0, particle)
		for st.n > 0 {
			ai := aiBang
			ai.At = bangAt[0]
			if st.hats[0].mine {
				ai.At = bangAt[1]
			}
			leave(0, ai, skillExplode)
		}
		s.Heal(c.Index, c.Index, st.heal[0], st.heal[1])
	})
	c.Skill = func(flat.Params) flat.Anim {
		if c.StatusIsActive(inBurst) {
			firework(0)
			return flat.AbilAnim(skillBurstFrames, skillBurstFrames[action.ActionJump], action.SkillState)
		}
		st.heal = [2]float64{0.2 * c.MaxHP() * float64(st.surplus), c.Stat(attributes.Heal)}
		c.QueueTask(light, st.surplus, skillHitmark)
		st.surplus = 0
		c.SetCDWithDelay(action.ActionSkill, skillCD, skillCDStart)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	return func() {
		if asc >= 4 {
			pyro := 0
			for _, x := range s.Chars {
				if x.Base.Element == attributes.Pyro {
					pyro++
				}
			}
			dmg := min(0.6+float64(pyro-1)*0.2, 1)
			c.AddAttackMod(s.Key("lyney-a4"), -1, false, func(h *flat.Hit) {
				if s.AuraContains(attributes.Pyro) {
					h.Stats[attributes.DmgP] += dmg
				}
			})
		}
		if cons >= 2 {
			var focus flat.Fn
			focus = func(src int) {
				if src != st.c2Of || s.Active() != c.Index || st.c2 == 3 {
					return
				}
				st.c2++
				c.QueueTask(focus, src, c2Interval)
			}
			s.OnSwap(func(prev, next int) {
				if prev == c.Index {
					st.c2Of, st.c2 = -1, 0
				} else if next == c.Index {
					st.c2Of = s.F
					c.QueueTask(focus, s.F, c2Interval)
				}
			})
			if s.Active() == c.Index {
				c.QueueTask(focus, 0, c2Interval)
			}
			c.AddStatMod(flat.StatMod{Key: s.Key("lyney-c2"), Dur: -1, Stat: attributes.CD, Fn: func() float64 { return float64(st.c2) * 0.2 }})
		}
	}
}
