package valeriy

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Valeriy, newFlat, "f61546fbb780acbf") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 17
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		momentum float64
		stacks   int     // of the directive
		consumed float64 // by the last shot, for a4
		burst    int     // the frame of the last one
		a1       float64 // gained since then
		excess   float64 // what c2 has put into the shield
		c1       bool    // used up
		falls    [16]info.Point
		fallN    int
	}{})
	var (
		burstK     = s.Key(burstKey)
		directiveK = s.Key(directiveKey)
		partICD    = s.Key(particleICDKey)
		mark       = s.Key(shellMarkKey)
		c1ICD      = s.Key(c1ICDKey)
		c6K        = s.Key(c6Key)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("valeriy %v[%v]", a, k)
		}
	}
	c.Fields = map[string]func() int{}
	c.Numbers = map[string]func() float64{"momentum": func() float64 { return st.momentum }}
	ready := func() bool { return st.momentum >= momentumMortar }
	c.FreeCharge = true // see below
	c.Invalid = func(a action.Action) error {
		if a != action.ActionCharge || c.NormalCounter != 0 {
			return nil
		}
		if char, last := s.LastAction(); ready() && char == c.Index && (last == action.ActionSkill || last == action.ActionBurst) {
			return nil
		}
		return player.ErrInvalidChargeAction
	}

	// momentum
	c4, limit := 1.0, float64(momentumMax)
	if cons >= 4 {
		c4, limit = 1.3, momentumMax+30
	}
	gain := func(amt float64) {
		prev := st.momentum
		st.momentum = min(prev+amt, limit)
		excess := prev + amt - limit
		if cons < 2 || excess <= 0 {
			return
		}
		x := s.ShieldOf(shield.ValeriySkill)
		if x == nil || x.HP <= 0 || x.Expires <= s.F {
			return
		}
		excess = min(excess, c2MaxExcess-st.excess)
		st.excess += excess
		x.HP += excess * 0.08 * c.TotalAtk()
	}
	var c6CB flat.CB
	if cons >= 6 {
		c6CB = func(*flat.Hit) { s.EnemyStatus(c6K, 7*60, true) }
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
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
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: attackOffsets[n]}, attackRadius[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		StrikeType:         attacks.StrikeTypeDefault,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.07 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 2.9)),
	}
	aiMortar := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Direct-Fire Mortar",
		ExtraTag:           attacks.AttackTagValeriyCannon,
		AttackTag:          attacks.AttackTagExtra,
		StrikeType:         attacks.StrikeTypePierce,
		Element:            attributes.Electro,
		Durability:         25,
		Mult:               mortar[c.TalentAttack()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.03 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -2.1}, 5, 10)),
	}
	shot := flat.Fn(func(int) {
		s.QueueAttack(&aiMortar, 0, 0, c6CB)
		st.consumed, st.momentum = st.momentum, 0
		if cons >= 1 && !c.StatusIsActive(c1ICD) {
			c.AddStatus(c1ICD, 15*60, true)
			c.AddEnergy(min(6+(st.consumed-momentumMortar)/10*1.5, 15))
		}
	})
	directive := flat.Fn(func(int) {
		st.stacks = directiveStacks
		c.AddStatus(directiveK, directiveDur, false)
	})
	c.Charge = func(flat.Params) flat.Anim {
		if ready() {
			c.QueueTask(shot, 0, mortarHitmark)
			c.QueueTask(directive, 0, directiveStart)
			return flat.AbilAnim(mortarFrames, mortarFrames[action.ActionSwap], action.ChargeAttackState)
		}
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionSwap], action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Bastion Charge",
		AttackTag:        attacks.AttackTagElementalArt,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		Durability:       25,
		Mult:             skill[c.TalentSkill()],
		HitlagFactor:     0.05,
		HitlagHaltFrames: 0.02 * 60,
		At:               s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1.7}, 4, 5.7)),
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		s.QueueParticle(3, attributes.Electro, c.ParticleDelay)
	}
	strike := flat.Fn(func(int) {
		s.QueueAttack(&aiSkill, 0, 0, particle)
		st.excess = 0
		s.AddShield(flat.Shield{
			Type:    shield.ValeriySkill,
			Owner:   c.Index,
			Target:  -1,
			Ele:     attributes.Electro,
			HP:      c.TotalAtk()*skillShieldAtk[c.TalentSkill()] + skillShieldFlat[c.TalentSkill()],
			Expires: s.F + shieldDur,
		})
		amt := float64(momentumSkill)
		if cons >= 1 && !st.c1 {
			st.c1 = true
			amt *= 2.5
		}
		gain(amt * c4)
	})
	c2 := flat.StatMod{Key: s.Key(c2Key), Dur: 18 * 60, Hitlag: true, Stat: attributes.EM, Val: 100}
	c.Skill = func(flat.Params) flat.Anim {
		if cons >= 2 {
			for _, x := range s.Chars {
				x.AddStatMod(c2)
			}
		}
		c.QueueTask(strike, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, skillCD, skillHitmark)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lightning Salvo",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6.5)),
	}
	center := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 2.3}, s.Player().Direction())
	aiShell := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Thunderburst Shell",
		ExtraTag:   attacks.AttackTagValeriyCannon,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		ICDGroup:   attacks.ICDGroupValeriyBurst,
		StrikeType: attacks.StrikeTypePierce,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       burstShell[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(center, nil, 3)),
	}
	aims := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(center, nil, 10))
	fall := flat.Fn(func(i int) {
		s.MovePattern(aiShell.At, st.falls[i])
		s.QueueAttack(&aiShell, 0, 0, c6CB)
	})
	shell := flat.Fn(func(src int) {
		if st.burst != src {
			return
		}
		pos := info.CalcRandomPointFromCenter(center, 2, 10, s.Rand)
		if aims && !s.EnemyStatusIsActive(mark) {
			s.Rand.Intn(1)
			s.EnemyStatus(mark, shellMarkDur, false)
			pos = s.Target().Pos()
		}
		i := st.fallN % len(st.falls)
		st.fallN++
		st.falls[i] = info.CalcRandomPointFromCenter(pos, 0, 1.2, s.Rand)
		s.After(fall, i, shellDelay)
	})
	salvo := flat.Fn(func(src int) {
		pattern := &salvoPatterns[s.Rand.Intn(len(salvoPatterns))]
		s.After(shell, src, 0)
		s.After(shell, src, pattern[0])
		s.After(shell, src, pattern[1])
	})
	emitter := flat.Fn(func(src int) {
		if st.burst != src {
			return
		}
		st.a1 = 0
		c.AddStatus(burstK, burstListenDur, false)
		for i := range salvoCount {
			s.After(salvo, src, i*salvoInterval)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		st.burst = s.F
		c.DeleteStatus(burstK)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		s.After(emitter, s.F, salvoStart)
		c.SetCD(action.ActionBurst, burstCD)
		c.ConsumeEnergy(7)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	a4 := func(perPoint float64) float64 {
		if asc < 4 {
			return 0
		}
		return perPoint * st.consumed
	}
	return func() {
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.Element != attributes.Electro || h.ActorIndex != s.Active() || st.stacks <= 0 || !c.StatusIsActive(directiveK) {
				return
			}
			var scaling float64
			if c.StatusIsActive(s.PolestarField()) {
				if h.AttackTag != attacks.AttackTagDirectStellarConduct {
					return
				}
				scaling = mortarSSC[c.TalentAttack()] + a4(0.009)
			} else {
				switch h.AttackTag {
				case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge,
					attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
				default:
					return
				}
				scaling = mortarElectro[c.TalentAttack()] + a4(0.003)
			}
			st.stacks--
			h.FlatDmg += scaling * c.TotalAtk()
		})
		if asc >= 1 {
			perHit, most := a1Momentum*c4, a1Limit*c4
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.Element != attributes.Electro || h.ActorIndex != s.Active() || h.ActorIndex == c.Index || !c.StatusIsActive(burstK) {
					return
				}
				left := most - st.a1
				if left < 0.1 {
					return
				}
				n := min(perHit, left)
				st.a1 += n
				gain(n)
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key(c6Key+"-cannon"), -1, false, func(h *flat.Hit) {
				if h.ExtraTag == attacks.AttackTagValeriyCannon {
					h.Stats[attributes.DmgP] += 1
				}
			})
			crit := func(h *flat.Hit) {
				if h.Element != attributes.Electro || !s.EnemyStatusIsActive(c6K) {
					return
				}
				h.Stats[attributes.CR] += 0.1
				if h.AttackTag == attacks.AttackTagDirectStellarConduct {
					h.Stats[attributes.CD] += 0.4
				}
			}
			for _, x := range s.Chars {
				x.AddAttackMod(c6K, -1, false, crit)
			}
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionLunarCharge && s.EnemyStatusIsActive(c6K) {
					h.Stats[attributes.CR] += 0.1
				}
			})
		}
	}
}
