package fischl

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

func init() { flat.RegisterChar(keys.Fischl, newFlat, "b2c2308a95de920f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	cons := c.Cons
	hex := c.Ref.IsHexerei && s.Ref.Player.GetHexereiCount() >= 2
	st := flat.Keep(s, &struct {
		ozSource, ozTickSrc, burstSrc int
		ozActive                      bool
		snap                          attributes.Stats
		oz                            flat.Info
	}{ozSource: -1, ozTickSrc: -1})
	var (
		active  = s.Key(ozActiveKey)
		recast  = s.Key(skillRecastCDKey)
		partICD = s.Key(particleICDKey)
		a4ICD   = s.Key(a4IcdKey)
		c6Hex   = s.Key(c6HexereiKey)
		hexAtk  = s.Key(hexAtkpKey)
		hexEM   = s.Key(hexEMKey)
	)
	c.Fields = map[string]func() int{
		"oz": func() int {
			if st.ozActive {
				return 1
			}
			return 0
		},
		"oz-source":   func() int { return st.ozSource },
		"oz-duration": func() int { return c.StatusDuration(active) },
	}
	c.Blocked = func(a action.Action) bool { return a == action.ActionSkill && st.ozActive }
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionAttack && k == "travel":
			case a == action.ActionAim && (k == "travel" || k == "weakspot" || k == "hold" && (v == attacks.AimParamPhys || v == attacks.AimParamLv1)):
			default:
				flat.Refuse("fischl %v[%v]", a, k)
			}
		}
	}

	// attack
	box := s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -0.5}, 0.1, 1))
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			StrikeType: attacks.StrikeTypePierce,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       auto[n][c.TalentAttack()],
			At:         box,
		}
	}
	aiC1 := normals[0]
	aiC1.Abil = "Gaze of the Deep (C1)"
	aiC1.Durability = 100
	aiC1.Mult = 0.22
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return 10
	}
	c.Attack = func(p flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		travel := travelOf(p)
		s.QueueAttack(&normals[n], m, m+travel)
		if cons >= 1 && !c.StatusIsActive(active) {
			s.QueueAttack(&aiC1, m, m+travel)
		}
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// aim
	aims := [2]flat.Info{}
	aims[1] = flat.Info{
		ActorIndex:           c.Index,
		Abil:                 "Fully-Charged Aimed Shot",
		AttackTag:            attacks.AttackTagExtra,
		StrikeType:           attacks.StrikeTypePierce,
		Element:              attributes.Electro,
		Durability:           25,
		Mult:                 fullaim[c.TalentAttack()],
		HitlagHaltFrames:     .12 * 60,
		HitlagOnHeadshotOnly: true,
		IsDeployable:         true,
		At:                   box,
	}
	aims[0] = aims[1]
	aims[0].Abil = "Aimed Shot"
	aims[0].Element = attributes.Physical
	aims[0].Mult = aim[c.TalentAttack()]
	c.Aim = func(p flat.Params) flat.Anim {
		hold, ok := p["hold"]
		if !ok {
			hold = attacks.AimParamLv1
		}
		ai := aims[hold]
		ai.HitWeakPoint = p["weakspot"] == 1
		s.QueueAttack(&ai, aimedHitmarks[hold], aimedHitmarks[hold]+travelOf(p))
		return flat.AbilAnim(aimedFrames[hold], aimedHitmarks[hold], action.AimState)
	}

	// Oz
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.1*60, true)
		if s.Rand.Float64() < .67 {
			s.QueueParticle(1, attributes.Electro, c.ParticleDelay)
		}
	}
	aiOz := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Oz (Skill)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupFischl,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       birdAtk[c.TalentSkill()],
		At: s.Pattern(combat.NewBoxHit(
			info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1.5}, s.Player().Direction()),
			s.Target(), info.Point{Y: -0.5}, 0.1, 1)),
	}
	st.oz = aiOz
	const ozTravel = 10
	lvl := c.Base.Level
	var ozTick flat.Fn
	ozTick = func(src int) {
		if src != st.ozTickSrc || !c.StatusIsActive(active) {
			return
		}
		s.QueueAttackWithSnap(&st.oz, &st.snap, lvl, ozTravel, particle)
		s.After(ozTick, src, ozTickInterval)
	}
	remove := flat.Fn(func(src int) {
		if st.ozSource == src {
			st.ozActive = false
		}
	})
	dur := 600
	if cons == 6 {
		dur += 120
	}
	spawn := flat.Fn(func(x int) { // first tick, burst or not
		st.ozActive = true
		st.ozSource, st.ozTickSrc = s.F, s.F
		c.AddStatus(active, dur, false)
		s.After(remove, s.F, dur)
		st.oz = aiOz
		if x&1 != 0 {
			st.oz.Abil = "Oz (Burst)"
		}
		c.Snapshot(&st.oz, &st.snap)
		s.After(ozTick, s.F, x>>1)
	})

	// skill
	aiSummon := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Oz (Summon)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDGroup:   attacks.ICDGroupFischl,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       birdSum[c.TalentSkill()],
	}
	radius := 2.0
	if cons >= 2 {
		aiSummon.Mult += 2
		radius = 3
	}
	aiSummon.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), info.Point{Y: 1.5}, radius))
	recastCD := flat.Fn(func(int) { c.AddStatus(recast, skillRecastCD, false) })
	c.Skill = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiSummon, skillOzSpawn, skillOzHitmark)
		c.SetCD(action.ActionSkill, 25*60+skillOzSpawn)
		s.After(recastCD, 0, skillOzSpawn)
		st.ozActive = true
		s.After(spawn, skillOzFirstTick<<1, skillOzSpawn)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Midnight Phantasmagoria",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupFischl,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   150,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 0.5)),
	}
	aiC4 := aiBurst
	aiC4.Abil = "Her Pilgrimage of Bleak (C4)"
	aiC4.StrikeType = attacks.StrikeTypePierce
	aiC4.PoiseDMG = 0
	aiC4.Durability = 50
	aiC4.Mult = 2.22
	aiC4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
	c4Heal := flat.Fn(func(int) { s.Heal(c.Index, c.Index, 0.2*c.MaxHP(), c.Stat(attributes.Heal)) })
	burstSpawn := func(src, delay, first int) {
		if src != st.burstSrc {
			return
		}
		st.burstSrc = -1
		if delay > 0 {
			s.After(spawn, first<<1|1, delay)
		} else {
			spawn(first<<1 | 1)
		}
		if cons >= 4 {
			s.After(c4Heal, 0, delay+1)
		}
	}
	fullOz := flat.Fn(func(src int) { burstSpawn(src, 0, burstFullOzFirstTick) })
	swapDelay := s.Ref.Player.Delays.Swap
	shortOz := func(next action.AnimationState) {
		if next == action.SwapState {
			burstSpawn(s.StateStart(), burstShortOzSpawn+swapDelay, burstShortOzFirstTick+swapDelay)
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		if cons >= 4 {
			s.QueueAttack(&aiC4, 8, 8)
		}
		c.ConsumeEnergy(6)
		c.SetCD(action.ActionBurst, 15*60)
		st.ozActive = true
		st.burstSrc = s.F
		s.After(fullOz, s.F, burstFullOzSpawn)
		a := flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
		a.OnRemoved = shortOz
		return a
	}

	// a4
	if c.Base.Ascension >= 4 {
		aiA4 := aiSummon
		aiA4.Abil = "Thundering Retribution (A4)"
		aiA4.Mult = 0.8
		aiA4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 0.5))
		s.OnReact(func(h *flat.Hit) {
			if h.ActorIndex != s.Active() || !c.StatusIsActive(active) {
				return
			}
			x := s.ActiveChar()
			if x.StatusIsActive(a4ICD) {
				return
			}
			x.AddStatus(a4ICD, 0.5*60, true)
			s.QueueAttackWithSnap(&aiA4, &st.snap, lvl, 4)
		}, flat.Overload, flat.ElectroCharged, flat.LunarCharged, flat.Superconduct, flat.StellarConduct, flat.SwirlElectro, flat.CrystallizeElectro, flat.Hyperbloom, flat.Quicken, flat.Aggravate)
	}

	return func() {
		// Hexerei
		if hex {
			bonus := func() float64 {
				if cons < 6 || !c.StatusIsActive(c6Hex) {
					return 1
				}
				return 2
			}
			give := func(k flat.Key, stat attributes.Stat, v float64) flat.CB {
				for _, x := range s.Chars {
					if x == c {
						continue
					}
					x.AddStatMod(flat.StatMod{Key: k, Dur: -1, Stat: stat, Fn: func() float64 {
						if s.Active() != x.Index || !c.StatModIsActive(k) {
							return 0
						}
						return v * bonus()
					}})
				}
				own := func() float64 { return v * bonus() }
				return func(*flat.Hit) {
					if c.StatusIsActive(active) {
						c.AddStatMod(flat.StatMod{Key: k, Dur: 10 * 60, Hitlag: true, Stat: stat, Fn: own})
					}
				}
			}
			s.OnReact(give(hexAtk, attributes.ATKP, 0.225), flat.Overload)
			s.OnReact(give(hexEM, attributes.EM, 90), flat.ElectroCharged, flat.LunarCharged)
		}
		if cons < 6 {
			return
		}
		aiC6 := aiOz
		aiC6.Abil = "Evernight Raven (C6)"
		aiC6.Mult = 0.3
		aiC6.At = s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -1}, 0.1, 1))
		wave := func() {
			s.QueueAttackWithSnap(&aiC6, &st.snap, lvl, ozTravel)
			if hex {
				c.AddStatus(c6Hex, 10*60, true)
			}
		}
		s.Minazuki(c, active, s.Key("fischl-c6-no-icd"), 60, wave, func(a *flat.Char) int { return a.N0Yelan }, true)
	}
}
