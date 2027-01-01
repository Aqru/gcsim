package sigewinne

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Sigewinne, newFlat, "573588d0540fe6fd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 13, 5
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		bubble     flat.Info
		snap       attributes.Stats
		sparked    bool // the particles of the skill are out
		src        int
		tier       int
		quills     int // uses left of a1
		bond       float32
		early      bool // the burst was cut short: only a dash or a jump can follow
		start, len int  // of the burst; its length up to the next tick
		lastSwap   int
		guarded    bool
	}{})
	bounces, burstDur := 5, 241-chargeBurstDur
	if cons >= 1 {
		bounces = 8
	}
	if cons >= 4 {
		burstDur = 425 - chargeBurstDur
	}
	var (
		skillK  = s.Key(skillKey)
		conval  = s.Key(convalescenceKey)
		aligned = s.Key(skillAlignedICDKey)
		a1K     = s.Key("sigewinne-a1")
		c2K     = s.Key("sigewinne-c2")
		c6K     = s.Key("sigewinne-c6")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case k == "travel" && v >= 0 && (a == action.ActionAttack || a == action.ActionAim):
			case a == action.ActionAim && (k == "weakspot" || k == "hold" && v >= attacks.AimParamPhys && v <= attacks.AimParamLv2):
			case a == action.ActionSkill && k == "hold" && v >= 0 && v <= 2:
			case a == action.ActionBurst && k == "ticks" && v < 1<<12:
			case a == action.ActionDash && k == "pickup_droplets" && v >= 0:
			default:
				flat.Refuse("sigewinne %v[%v=%v]", a, k, v)
			}
		}
	}
	// guard keeps an action from following a burst that was cut short
	guard := func(what string, f func(flat.Params) flat.Anim) func(flat.Params) flat.Anim {
		err := fmt.Errorf("%v: Cannot early cancel Super Saturated Syringing with %v", c.Base.Key, what)
		return func(p flat.Params) flat.Anim {
			if st.early {
				s.Fail(err)
				return flat.Anim{}
			}
			return f(p)
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}

	// sourcewater droplets
	reach := s.DropletsInReach()
	take := func(i int) {
		s.TakeDroplet(i)
		c.AddDebt(c.MaxHP() * BoLPctPerDroplet)
	}
	spawn := flat.Fn(func(int) {
		for range 2 {
			s.AddDroplet(info.GadgetTypSourcewaterDropletSigewinne, info.Point{Y: 1.5}, 0.3, 1)
		}
	})

	// c2
	var onC2 flat.CB
	if cons >= 2 {
		onC2 = func(*flat.Hit) { s.AddResistMod(c2K, 8*60, attributes.Hydro, -0.35) }
	}
	addShield := func() {
		if cons < 2 {
			return
		}
		st.guarded = true
		s.AddShield(flat.Shield{
			Type: shield.SigewinneC2, Owner: c.Index, Target: c.Index, Ele: attributes.Hydro,
			HP: 0.3 * c.MaxHP(), Expires: s.F + 15*60,
		})
	}
	removeShield := func() {
		if !st.guarded {
			return
		}
		st.guarded = false
		if x := s.ShieldOf(shield.SigewinneC2); x != nil {
			x.Expires = s.F + 1
		}
	}

	// attack
	arrow := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	kick := s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         kick,
		}
	}
	normals[0].At = arrow
	c.Attack = guard("Normal Attack", func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m+travelOf(p))
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	})

	// aim
	var aims [2]flat.Info
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		ICDTag:               attacks.ICDTagExtraAttack,
		ICDGroup:             attacks.ICDGroupSigewinne,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Hydro,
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
	aiMini := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Mini-Stration Bubble",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagExtraAttack,
		ICDGroup:     attacks.ICDGroupSigewinne,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Hydro,
		Durability:   25,
		Mult:         miniStrationBubbleDMG[c.TalentAttack()],
		HitlagFactor: 0.01,
		At:           s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), nil, 0.3, 0.3)),
	}
	c.Aim = guard("Aimed shot", func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		travel, m := travelOf(p), aimedHitmarks[hold]
		ai := aims[min(hold, 1)]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, m, m+travel)
		if hold == attacks.AimParamLv2 {
			s.QueueAttack(&aiMini, m+1, m+1+7*travel)
		}
		return flat.AbilAnim(aimedFrames[hold], m, action.AimState)
	})

	// skill
	const bubbleName = "Rebound Hydrotherapy"
	aiBubble := flat.Info{
		ActorIndex:   c.Index,
		Abil:         bubbleName,
		AttackTag:    attacks.AttackTagElementalArt,
		ICDTag:       attacks.ICDTagElementalArt,
		ICDGroup:     attacks.ICDGroupSigewinne,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Hydro,
		Durability:   25,
		HitlagFactor: 0.02,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, bubbleRadius)),
	}
	aiThorn := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Spiritbreath Thorn (" + c.Base.Key.String() + ")",
		AttackTag:    attacks.AttackTagElementalArt,
		StrikeType:   attacks.StrikeTypePierce,
		Element:      attributes.Hydro,
		HitlagFactor: 0.01,
		At:           s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3)),
	}
	particle := func(*flat.Hit) {
		if !st.sparked {
			st.sparked = true
			s.QueueParticle(particleCount, attributes.Hydro, c.ParticleDelay)
		}
	}
	critMode := func() {
		if cons < 6 {
			return
		}
		c.AddAttackMod(c6K, 15*60, true, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalBurst {
				h.Stats[attributes.CD] += min(c6CDmgCap, c.MaxHP()*c6CDmgHpRatio)
				h.Stats[attributes.CR] += min(c6CRateCap, c.MaxHP()*c6CRateHpRatio)
			}
		})
	}
	lvl := c.TalentSkill()
	var bounce flat.Fn
	bounce = func(x int) {
		src, tick := x>>4, x&15
		if src != st.src || !c.StatusIsActive(skillK) {
			return
		}
		s.QueueAttackWithSnap(&st.bubble, &st.snap, c.Base.Level, 0, particle, onC2)
		if !c.StatusIsActive(aligned) {
			c.AddStatus(aligned, skillAlignedICD, true)
			ai := aiThorn
			ai.FlatDmg = surgingBladeDMG[lvl] * c.MaxHP()
			s.QueueAttack(&ai, skillAlignedHitmark, skillAlignedHitmark)
		}
		bonus := float64(st.tier) * bubbleTierBuff
		for i := range s.Chars {
			if i != c.Index {
				s.Heal(c.Index, i, bolsteringBubblebalmHealingPct[lvl]*c.MaxHP()+bolsteringBubblebalmHealingFlat[lvl], c.Stat(attributes.Heal)+bonus)
				critMode()
			}
		}
		if cons >= 1 {
			st.quills++
		}
		if tick == bounces-1 {
			s.Heal(c.Index, c.Index, finalBounceHealing*c.MaxHP(), c.Stat(attributes.Heal)+bonus)
			critMode()
			c.DeleteStatus(skillK)
			return
		}
		if cons < 1 || tick > 2 {
			st.tier = max(st.tier-1, 0)
		}
		s.After(bounce, src<<4|(tick+1), bubbleHitInterval)
	}
	off := func(action.AnimationState) { removeShield() }
	c.Skill = guard("Elemental Skill", func(p flat.Params) flat.Anim {
		hold := p["hold"]
		hit, cd := skillPressHitmark, skillPressCDStart
		switch hold {
		case 1:
			hit, cd = skillShortHoldHitmark, skillShortHoldCDStart
		case 2:
			hit, cd = skillHoldHitmark, skillHoldCDStart
		}
		st.tier = hold
		st.bubble = aiBubble
		st.bubble.FlatDmg = bolsteringBubblebalmDMG[lvl] * c.MaxHP()
		c.Snapshot(&st.bubble, &st.snap)
		c.AddStatus(skillK, -1, false)
		st.sparked = false
		st.src = s.F
		c.SetCDWithDelay(action.ActionSkill, skillCD*60, cd)
		s.After(spawn, 0, cd+skillDropletSpawnTimeOffset)
		s.After(bounce, s.F<<4, hit)
		if asc >= 1 {
			c.AddStatus(conval, skillCD*60, true)
			st.quills = 10
			c.AddAttackMod(a1K, skillCD*60, true, func(h *flat.Hit) { h.Stats[attributes.HydroP] += a1DmgBuff })
		}
		addShield()
		a := flat.AbilAnim(skillFrames[hold], skillFrames[hold][action.ActionAttack], action.SkillState)
		a.OnRemoved = off
		return a
	})

	// burst
	aiWave := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Super Saturated Syringing",
		AttackTag:    attacks.AttackTagElementalBurst,
		ICDTag:       attacks.ICDTagElementalBurst,
		ICDGroup:     attacks.ICDGroupSigewinneBurst,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Hydro,
		Durability:   25,
		HitlagFactor: 0.01,
		At:           s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 4, 10)),
	}
	var tick flat.Fn
	pack := func(src, n, most int, last bool) int { // most is -1 without a limit
		x := src<<24 | n<<13 | (most+1)<<1
		if last {
			x |= 1
		}
		return x
	}
	tick = func(x int) {
		src, n, most := x>>24, x>>13&0x7ff, x>>1&0xfff-1
		if st.start != src || s.F > src+burstDur {
			return
		}
		if x&1 != 0 {
			s.SetSwapCD(endLag[action.ActionSwap])
			return
		}
		ai := aiWave
		ai.FlatDmg = burstDMG[c.TalentBurst()] * c.MaxHP()
		s.QueueAttack(&ai, 0, 0, onC2)
		if n == most {
			st.early = true
			s.SetSwapCD(endLag[action.ActionSwap])
			return
		}
		if most == -1 || n < most {
			d := getBurstHitmark(n + 1)
			next := s.F - src + d
			s.After(tick, pack(src, n+1, most, false), d)
			if next > burstDur {
				s.After(tick, pack(src, n+1, most, true), burstDur-st.len)
				next = burstDur
			}
			st.len = next
		}
	}
	begin := flat.Fn(func(most int) {
		var buf [3 * flat.MaxDroplets]int
		at := s.Droplets(buf[:0], reach)
		for _, i := range s.Rand.Perm(len(at)) {
			take(at[i])
		}
		st.start = s.F
		s.After(tick, pack(s.F, 1, most, false), getBurstHitmark(1))
	})
	stream := flat.Anim{
		Fn:       func(next action.Action) int { return chargeBurstDur + st.len + endLag[next] },
		Length:   chargeBurstDur + burstDur,
		CanQueue: chargeBurstDur,
		State:    action.BurstState,
		OnRemoved: func(next action.AnimationState) {
			switch next {
			case action.DashState, action.JumpState:
				s.SetSwapCD(max(60-(s.F-st.lastSwap), 0))
			}
			removeShield()
		},
	}
	c.Burst = guard("Elemental Burst", func(p flat.Params) flat.Anim {
		most, ok := p["ticks"]
		if !ok {
			most = -1
		} else {
			most = max(most, 2)
		}
		s.SetSwapCD(math.MaxInt16)
		st.len = getBurstHitmark(1)
		s.After(begin, most, chargeBurstDur)
		c.SetCDWithDelay(action.ActionBurst, 18*60, 1)
		c.ConsumeEnergy(5)
		addShield()
		return stream
	})

	c.Walk = guard("Walk", c.Walk)
	dash, jump := c.Dash, c.Jump
	c.Dash = func(p flat.Params) flat.Anim {
		st.early = false
		if n := p["pickup_droplets"]; n > 0 {
			var buf [3 * flat.MaxDroplets]int
			at := s.Droplets(buf[:0], reach)
			for _, i := range s.Rand.Perm(min(n, len(at))) {
				take(at[i])
			}
		}
		return dash(p)
	}
	c.Jump = func(p flat.Params) flat.Anim {
		st.early = false
		return jump(p)
	}

	return func() {
		if asc >= 1 {
			ratio, most := flatConvalescenceIncrease, float64(flatConvalescenceCap)
			if cons >= 1 {
				ratio, most = c1FlatConvalescenceIncrease, c1FlatConvalescenceCap
			}
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold ||
					h.ActorIndex == c.Index || h.ActorIndex == s.Active() || st.quills == 0 || !c.StatusIsActive(conval) {
					return
				}
				st.quills--
				h.FlatDmg += min(most, max(c.MaxHP()-baseConvalescenceHP, 0)*ratio)
			})
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("sigewinne-a4"), Dur: -1, Stat: attributes.Heal, Fn: func() float64 {
				sum := 0.0
				for _, x := range s.Chars {
					sum += x.Debt()
				}
				return min(a4HealingBonusCap, sum*a4HpDebtHealingBonusRatio)
			}})
		}
		c.AddAttackMod(s.Key("sigewinne-bubble-tier"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagElementalArt && h.Abil == bubbleName {
				h.Stats[attributes.DmgP] += float64(st.tier) * bubbleTierBuff
			}
		})
		s.OnDebt(func(char int, change float64) {
			if char != c.Index {
				return
			}
			if change < 0 { // the bond that was added is the bond that will be cleared
				st.bond += -float32(change)
			}
			if c.Debt() > 0 || st.bond < 0.0001 {
				return
			}
			e := min(5, st.bond/hpDebtEnergyRatio)
			st.bond = 0
			c.AddEnergy(float64(e))
		})
		s.OnSwap(func(_, next int) {
			if next == c.Index {
				st.lastSwap = s.F
			}
		})
	}
}
