package furina

import (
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

func init() { flat.RegisterChar(keys.Furina, newFlat, "3e6c142bd9b785b8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 13
	c.FreeCharge = true
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		fanfare          float64
		debounceQueued   bool
		a1src            int
		a4Dmg, a4Shorter float64
		summon           int
		arkhe            Arkhe
		c6Count, c6Heal  int
	}{})
	gains := flat.Keep(s, &flat.Slots{})
	salon := flat.Keep(s, &flat.Slots{})

	var (
		skillOn  = s.Key(skillKey)
		burstOn  = s.Key(burstKey)
		partICD  = s.Key(particleICDKey)
		debounce = s.Key(fanfareDebounceKey)
		a1Heal   = s.Key(a1HealKey)
		c4ICD    = s.Key(c4IcdKey)
		c6On     = s.Key(c6Key)
		c6ICD    = s.Key(c6IcdKey)
		c6Ousia  = s.Key(c6OusiaHealKey)
		arkheICD = [2]flat.Key{s.Key(arkheIcdKeys[0]), s.Key(arkheIcdKeys[1])}
		maxQ     = 300.0
		maxC2    = 300.0
	)
	if cons >= 1 {
		maxQ, maxC2 = 400, 400
	}
	if cons >= 2 {
		maxC2 = 800
	}

	// c4
	c4energy := func() {
		if c.StatusIsActive(c4ICD) {
			return
		}
		c.AddStatus(c4ICD, 5*60, true)
		c.AddEnergy(4)
	}
	var c4CB flat.CB
	if cons >= 4 {
		c4CB = func(*flat.Hit) { c4energy() }
	}

	// c6
	c6Bonus := func() float64 {
		scale := 0.18
		if st.arkhe == pneuma {
			scale += 0.25
		}
		return scale * c.MaxHP()
	}
	var c6Tick flat.Fn
	c6Tick = func(arg int) {
		if st.c6Heal != arg>>2 || !c.StatusIsActive(c6Ousia) {
			return
		}
		s.Heal(c.Index, arg&3, 0.04*c.MaxHP(), c.Stat(attributes.Heal))
		s.Chars[arg&3].QueueTask(c6Tick, arg, 60)
	}
	c6CB := func(*flat.Hit) {
		if c.StatusIsActive(c6ICD) {
			return
		}
		c.AddStatus(c6ICD, 0.1*60, true)
		switch {
		case st.arkhe == pneuma:
			for i, x := range s.Chars {
				s.Drain(i, x.HP()*0.01)
			}
		case !c.StatusIsActive(c6Ousia):
			st.c6Heal = s.F
			for i, x := range s.Chars {
				x.QueueTask(c6Tick, s.F<<2|i, 60)
				x.AddStatus(c6Ousia, 2.9*60, true)
			}
		default:
			for _, x := range s.Chars {
				x.ExtendStatus(c6Ousia, 2.9*60)
			}
		}
		st.c6Count++
		if st.c6Count == 6 {
			c.DeleteStatus(c6On)
		}
	}
	inC6 := func() bool { return cons >= 6 && c.StatusIsActive(c6On) }

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
		Change: func(ai *flat.Info) flat.CB {
			if cons < 6 || !c.StatusIsActive(c6On) {
				return nil
			}
			ai.Element, ai.IgnoreInfusion = attributes.Hydro, true
			if ai.Durability == 0 {
				ai.FlatDmg = 0.18 * c.MaxHP()
				return nil
			}
			ai.FlatDmg = c6Bonus()
			return c6CB
		},
	})

	// attack
	player := s.Player()
	var arkhes [2]flat.Info
	for i := range arkhes {
		arkhes[i] = flat.Info{
			ActorIndex:     c.Index,
			Abil:           arkhePrettyPrint[i] + " (" + c.Base.Key.String() + ")",
			AttackTag:      attacks.AttackTagNormal,
			ICDTag:         attacks.ICDTagNone,
			ICDGroup:       attacks.ICDGroupDefault,
			StrikeType:     attacks.StrikeTypeSlash,
			Element:        attributes.Hydro,
			Mult:           arkhe[c.TalentAttack()],
			IgnoreInfusion: true,
			At: s.Pattern(combat.NewBoxHitOnTarget(
				info.CalcOffsetPoint(player.Pos(), info.Point{Y: -0.3}, player.Direction()), nil, 1.2, 4.5)),
		}
	}
	arkheHit := flat.Fn(func(int) {
		ai := arkhes[st.arkhe]
		if inC6() {
			ai.FlatDmg = 0.18 * c.MaxHP()
		}
		s.QueueAttack(&ai, 0, 0)
	})
	arkheCB := func(*flat.Hit) {
		k := arkheICD[st.arkhe]
		if c.StatusIsActive(k) {
			return
		}
		c.AddStatus(k, 6*60, true)
		c.QueueTask(arkheHit, 0, 30)
	}
	var normals [normalHitNum]flat.Info
	var at [2][normalHitNum]*flat.Pattern // in the constellation 6 state
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			ICDGroup:           attacks.ICDGroupDefault,
			StrikeType:         attackStrikeType[n],
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
		}
		for i := range at {
			box, off := attackHitboxes[i][n], info.Point{Y: attackOffsets[i][n]}
			if n == 0 || n == 3 {
				at[i][n] = s.Pattern(combat.NewBoxHitOnTarget(player, off, box[0], box[1]))
			} else {
				at[i][n] = s.Pattern(combat.NewCircleHitOnTarget(player, off, box[0]))
			}
		}
	}
	hit := flat.Fn(func(n int) {
		ai := normals[n]
		// gcsim takes the pattern of the counter at the hit, not at the start of the attack
		ai.At = at[0][c.NormalCounter]
		if inC6() {
			ai.At = at[1][c.NormalCounter]
			ai.Element = attributes.Hydro
			ai.IgnoreInfusion = true
			ai.FlatDmg = c6Bonus()
			s.QueueAttack(&ai, 0, 0, arkheCB, c6CB)
			return
		}
		s.QueueAttack(&ai, 0, 0, arkheCB)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		c.QueueTask(hit, n, attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// skill
	drainAll := func(part float64) float64 {
		n := 0
		for i, x := range s.Chars {
			if x.HPRatio() <= 0.5 {
				continue
			}
			n++
			if s.Active() == i && s.State() == action.BurstState {
				continue
			}
			s.Drain(i, x.MaxHP()*part)
		}
		return 1 + 0.1*float64(n)
	}
	nextTick := func(n int, initial, interval float64) int {
		off := math.Pow(max(s.Rand.NormFloat64()*1.0403+4.073023273, 0.0), (1/0.728)) - 7
		off = min(off, 7)
		return int(math.Round(initial + float64(n)*interval + off))
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 2.5*60, true)
		s.QueueParticle(1, attributes.Hydro, c.ParticleDelay)
	}
	type member struct {
		ai                flat.Info
		cost, mult        float64
		initial, interval float64
		travel            int
		tick, hit         flat.Fn
	}
	aiMember := flat.Info{
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
	}
	members := [3]member{
		{cost: 0.016, mult: skillChevalmarin[c.TalentSkill()], initial: chevalmarinInitialTick, interval: chevalmarinIntervalMean, travel: chevalmarinTravel},
		{cost: 0.024, mult: skillUsher[c.TalentSkill()], initial: usherInitialTick, interval: usherIntervalMean, travel: usherTravel},
		{cost: 0.036, mult: skillCrabaletta[c.TalentSkill()], initial: crabalettaInitialTick, interval: crabalettaIntervalMean, travel: crabalettaTravel},
	}
	for i := range members {
		m := &members[i]
		m.ai = aiMember
		m.ai.Abil = salonMemberKey + ": " + []string{"Surintendante Chevalmarin", "Gentilhomme Usher", "Mademoiselle Crabaletta"}[i]
		if i < 2 {
			m.ai.ICDTag = []attacks.ICDTag{attacks.ICDTagFurinaChevalmarin, attacks.ICDTagFurinaUsher}[i]
			m.ai.ICDGroup = attacks.ICDGroupFurinaSalonSolitaire
		}
		m.ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, []float64{chevalmarinAoE, usherAoE, crabalettaAoE}[i]))
		m.hit = func(arg int) {
			if arg>>8 != st.summon || !c.StatusIsActive(skillOn) {
				return
			}
			ai := m.ai
			ai.FlatDmg = salon.Get(arg & 255)
			s.QueueAttack(&ai, 0, 0, particle, c4CB)
		}
		m.tick = func(arg int) {
			src, n := arg>>8, arg&255
			if st.arkhe != ousia || src != st.summon || !c.StatusIsActive(skillOn) {
				return
			}
			more := drainAll(m.cost)
			s.After(m.hit, src<<8|salon.Put(m.mult*c.MaxHP()*more), m.travel)
			s.After(m.tick, src<<8|(n+1), nextTick(n+1, m.initial, m.interval)-(s.F-src))
		}
	}
	summonSalon := flat.Fn(func(int) {
		st.summon = s.F
		for i := range members {
			m := &members[i]
			s.After(m.tick, s.F<<8, nextTick(0, m.initial, m.interval))
		}
	})
	var singer flat.Fn
	singer = func(src int) {
		if st.arkhe != pneuma || src != st.summon || !c.StatusIsActive(skillOn) {
			return
		}
		lvl := c.TalentSkill()
		s.Heal(c.Index, s.Active(), skillSingerHealFlat[lvl]+skillSingerHealScale[lvl]*c.MaxHP(), c.Stat(attributes.Heal))
		s.After(singer, src, int(singerInterval*(1-st.a4Shorter)+0.5))
		if cons >= 4 {
			c4energy()
		}
	}
	summonSinger := flat.Fn(func(int) {
		st.summon = s.F
		s.After(singer, s.F, singerInitialTick)
	})
	aiBubble := aiMember
	aiBubble.Abil = "Salon Solitaire: Ousia Bubble"
	aiBubble.At = s.Pattern(combat.NewCircleHitOnTarget(player, nil, 5))
	c.Skill = func(flat.Params) flat.Anim {
		if cons >= 6 {
			st.c6Count = 0
			c.AddStatus(c6On, 10*60, true)
		}
		fr := skillFrames[st.arkhe]
		if st.arkhe == pneuma {
			c.AddStatus(skillOn, skillMaxDuration+pneumaCDDelay, false)
			s.After(summonSinger, 0, pneumaCDDelay)
			c.SetCDWithDelay(action.ActionSkill, 1200, pneumaCDDelay)
			return flat.AbilAnim(fr, fr[action.ActionDash], action.SkillState)
		}
		ai := aiBubble
		ai.FlatDmg = skillOusiaBubble[c.TalentSkill()] * c.MaxHP()
		s.QueueAttack(&ai, ousiaBubbleHitmark, ousiaBubbleHitmark)
		c.AddStatus(skillOn, skillMaxDuration+ousiaBubbleHitmark, false)
		s.After(summonSalon, 0, ousiaBubbleHitmark)
		c.SetCDWithDelay(action.ActionSkill, 1200, ousiaCDDelay)
		return flat.AbilAnim(fr, fr[action.ActionDash], action.SkillState)
	}

	// charge
	var charges [2]flat.Info
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex:       c.Index,
			Abil:             fmt.Sprintf("Charge %v", Arkhe(i)),
			AttackTag:        attacks.AttackTagExtra,
			ICDTag:           attacks.ICDTagExtraAttack,
			ICDGroup:         attacks.ICDGroupDefault,
			StrikeType:       attacks.StrikeTypeSlash,
			Element:          attributes.Physical,
			HitlagHaltFrames: 0.02 * 60,
			Durability:       25,
			Mult:             charge[c.TalentAttack()],
			At:               s.Pattern(combat.NewCircleHitOnTarget(player, nil, 2.6)),
		}
	}
	chargeHit := flat.Fn(func(i int) {
		ai := charges[i]
		if inC6() {
			ai.FlatDmg = c6Bonus()
			ai.Element = attributes.Hydro
			ai.IgnoreInfusion = true
			s.QueueAttack(&ai, 0, 0, c6CB)
			return
		}
		s.QueueAttack(&ai, 0, 0)
	})
	switchArkhe := flat.Fn(func(to int) {
		st.arkhe = Arkhe(to)
		if !c.StatusIsActive(skillOn) {
			return
		}
		if st.arkhe == pneuma {
			s.After(summonSinger, 0, 0)
		} else {
			s.After(summonSalon, 0, 0)
		}
	})
	short := make([]int, len(chargeFrames))
	for i, f := range chargeFrames {
		short[i] = f - 11
	}
	c.Charge = func(flat.Params) flat.Anim {
		windup, fr := 0, chargeFrames
		if s.State() == action.NormalAttackState {
			windup, fr = 11, short
		}
		c.QueueTask(chargeHit, int(st.arkhe), chargeHitmark-windup)
		c.QueueTask(switchArkhe, 1-int(st.arkhe), chargeHitmark-windup+1)
		return flat.AbilAnim(fr, chargeHitmark-windup, action.ChargeAttackState)
	}

	// burst
	gain := flat.Fn(func(i int) {
		amt := gains.Get(i)
		if cons >= 2 {
			amt *= 3.5
		}
		st.fanfare = min(maxC2, st.fanfare+amt)
	})
	setDebounce := flat.Fn(func(int) {
		c.AddStatus(debounce, fanfareDebounceDur, false)
		st.debounceQueued = false
	})
	queueGain := func(amt float64) {
		delay := fanfareDrainToGainDelay
		if c.StatusIsActive(debounce) {
			delay = c.StatusDuration(debounce)
		} else if !st.debounceQueued {
			st.debounceQueued = true
			s.After(setDebounce, 0, 1)
		}
		s.After(gain, gains.Put(amt), delay)
	}
	aiBurst := aiMember
	aiBurst.Abil = "Let the People Rejoice"
	aiBurst.AttackTag = attacks.AttackTagElementalBurst
	aiBurst.At = aiBubble.At
	burstStart := flat.Fn(func(int) {
		if cons >= 1 {
			st.fanfare = 150
		}
		c.AddStatus(burstOn, burstDur, true)
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.FlatDmg = c.MaxHP() * burstDMG[c.TalentBurst()]
		st.fanfare = 0
		c.DeleteStatus(burstOn)
		c.QueueTask(burstStart, 0, 95)
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	var a1Tick, a4Tick flat.Fn
	a1Tick = func(src int) {
		if !c.StatusIsActive(a1Heal) || st.a1src != src {
			return
		}
		s.HealPercent(c.Index, 0.02, c.Stat(attributes.Heal))
		c.QueueTask(a1Tick, src, 2*60)
	}
	a4Tick = func(int) {
		st.a4Dmg = min(c.MaxHP()/1000*0.007, 0.28)
		st.a4Shorter = min(c.MaxHP()/1000.0*0.004, 0.16)
		c.QueueTask(a4Tick, 0, 30)
	}

	return func() {
		if asc >= 1 {
			s.OnHeal(func(h flat.Healed) {
				if h.Caller == c.Index || h.Over <= 0 || h.To != s.Active() && h.To != -1 {
					return
				}
				if !c.StatusIsActive(a1Heal) {
					st.a1src = s.F
					c.QueueTask(a1Tick, s.F, 2*60)
				}
				c.AddStatus(a1Heal, 4*60, true)
			})
		}
		if asc >= 4 {
			c.AddAttackMod(s.Key(a4BuffKey), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt && h.ActorIndex == c.Index && h.Abil != aiBubble.Abil {
					h.Stats[attributes.DmgP] += st.a4Dmg
				}
			})
			a4Tick(0)
		}
		s.OnHPDrain(func(d flat.Drained) {
			if c.StatusIsActive(burstOn) && d.Amount > 0 {
				queueGain(d.Amount / s.Chars[d.Char].MaxHP() * 100)
			}
		})
		s.OnHeal(func(h flat.Healed) {
			if !c.StatusIsActive(burstOn) || h.Amount <= 0 || math.Abs(h.Amount-h.Over) <= 1e-9 {
				return
			}
			queueGain((h.Amount - h.Over) / s.Chars[h.Target].MaxHP() * 100)
		})
		dmgRatio, healRatio := burstFanfareDMGRatio[c.TalentBurst()], burstFanfareHBRatio[c.TalentBurst()]
		for _, x := range s.Chars {
			x.AddAttackMod(s.Key("furina-burst-damage-buff"), -1, false, func(h *flat.Hit) {
				if c.StatusIsActive(burstOn) {
					h.Stats[attributes.DmgP] += min(st.fanfare, maxQ) * dmgRatio
				}
			})
			x.AddHealBonusMod(s.Key("furina-burst-heal-buff"), -1, false, func() float64 {
				if c.StatusIsActive(burstOn) {
					return min(st.fanfare, maxQ) * healRatio
				}
				return 0
			})
		}
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key(c2BuffKey), Dur: -1, Stat: attributes.HPP, Fn: func() float64 {
				if !c.StatusIsActive(burstOn) {
					return 0
				}
				return max(st.fanfare-maxQ, 0) * 0.0035
			}})
		}
	}
}
