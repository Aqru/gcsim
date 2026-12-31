package mona

import (
	"fmt"

	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Mona, newFlat, "9cd9135ca7ad3a8a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		a4              float64
		c6Src, c6Stacks int
		omenNear        bool
		glow, glowSrc   int
		snap            attributes.Stats
	}{})
	var (
		hexa      = c.Ref.IsHexerei
		hex       = hexa && s.Ref.Player.GetHexereiCount() >= 2
		bubble    = s.Key(bubbleKey)
		omen      = s.Key(omenKey)
		refreshes = s.EnemyTag(omen)
		refreshCD = s.Key(omenRefreshICDKey)
		glow      = s.Key(astralGlowKey)
		glowICD   = s.Key(astralGlowICDKey)
		partICD   = s.Key(particleICDKey)
		a4        = s.Key("mona-a4")
		glowVape  = s.Key("mona-hexerei-astral-glow-vaporize")
		c1        = s.Key("mona-c1")
		c2ICD     = s.Key(c2icdkey)
		c2Post    = s.Key(c2HexereiPostBurstCAKey)
		c2EM      = s.Key("mona-hexerei-c2-em")
		c4        = s.Key(c4key)
		c6        = s.Key(c6Key)
		omenBuff  = s.Key("mona-omen")
	)
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 15), nil) != nil
	marked := func() bool { return s.EnemyStatusIsActive(bubble) || s.EnemyStatusIsActive(omen) }
	vaporize := func(ai *flat.Info) bool {
		return ai.Amped && (ai.Element == attributes.Hydro || ai.Element == attributes.Pyro && ai.AmpMult == 1.5)
	}
	c.Fields = map[string]func() int{
		"astral-glow": func() int { return st.glow },
		"c6-stacks": func() int {
			if !c.AttackModIsActive(c6) {
				return 0
			}
			return st.c6Stacks
		},
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if (a != action.ActionSkill || k != "hold") && (a != action.ActionDash || k != "f") {
				flat.Refuse("mona %v[%v]", a, k)
			}
		}
	}
	c.Invalid = func(a action.Action) error {
		if a == action.ActionCharge && c.NormalCounter == 0 {
			if _, last := s.LastAction(); last == action.ActionAttack {
				return player.ErrInvalidChargeAction
			}
		}
		return nil
	}

	unglow := flat.Fn(func(src int) {
		if st.glowSrc == src {
			st.glow = 0
		}
	})
	var onGlow flat.CB
	if hex {
		onGlow = func(*flat.Hit) {
			if c.StatusIsActive(glowICD) {
				return
			}
			c.AddStatus(glowICD, 0.1*60, false)
			st.glow = min(st.glow+1, 3)
			st.glowSrc = s.F
			c.QueueTask(unglow, s.F, 60*8)
			c.AddStatus(glow, 8*60, true)
		}
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagMonaWaterDamage,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Hydro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, attackRadius[n])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m, onGlow)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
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
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3)),
	}
	var c6Reset, c2Hex flat.CB
	if cons >= 6 {
		c6Reset = func(*flat.Hit) {
			if c.AttackModIsActive(c6) {
				c.DeleteAttackMod(c6)
				st.c6Stacks = 0
			}
		}
	}
	if cons >= 2 && hexa {
		c2Hex = func(*flat.Hit) {
			for _, x := range s.Chars {
				x.AddStatMod(flat.StatMod{Key: c2EM, Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 80})
			}
		}
	}
	doCA := func(delay int) { s.QueueAttack(&aiCharge, delay, delay, c6Reset, onGlow, c2Hex) }
	c.Charge = func(flat.Params) flat.Anim {
		windup := 14
		if x := s.State(); x == action.Idle || x == action.SwapState {
			windup = 0
		}
		doCA(chargeHitmark - windup)
		a := flat.AbilAnim(chargeFrames, chargeFrames[action.ActionSwap]-windup, action.ChargeAttackState)
		if windup != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return chargeFrames[next] - windup }
			a.Length -= windup
		}
		return a
	}

	// c6 counts the time of the dash and of the omen
	stack := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += 0.60 * float64(st.c6Stacks)
		}
	}
	dashing := func() bool { return s.Active() == c.Index && s.State() == action.DashState }
	var c6Tick flat.Fn
	c6Tick = func(src int) {
		if st.c6Src != src {
			return
		}
		if !dashing() && !st.omenNear {
			st.c6Src = -1
			return
		}
		if !c.AttackModIsActive(c6) {
			st.c6Stacks = 0
		}
		c.QueueTask(c6Tick, src, 60)
		if s.Active() != c.Index {
			return
		}
		st.c6Stacks = min(st.c6Stacks+1, 3)
		c.AddAttackMod(c6, 8*60, true, stack)
	}
	c6Start := func() {
		if st.c6Src >= 0 {
			return
		}
		st.c6Src = s.F
		c.QueueTask(c6Tick, s.F, 59)
	}

	// dash
	aiDash := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Dash",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagDash,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.1}, 2)),
	}
	aiPhantom := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Mirror Reflection of Doom (A1 Explode)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       0.5 * skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	phantom := flat.Fn(func(int) { s.QueueAttack(&aiPhantom, 0, 0) })
	var a1 flat.Fn
	a1 = func(int) {
		if asc < 1 || !dashing() {
			return
		}
		if near {
			s.After(phantom, 0, 120)
		}
		s.After(a1, 0, 120)
	}
	dashEnd := func(action.AnimationState) {
		if cons >= 6 && !st.omenNear {
			st.c6Src = -1
		}
	}
	c.Dash = func(p flat.Params) flat.Anim {
		f := p["f"]
		s.QueueAttack(&aiDash, dashHitmark+f, dashHitmark+f)
		s.After(a1, 0, 120)
		if cons >= 6 {
			c6Start()
		}
		c.DashStam()
		a := flat.AbilAnim(dashFrames, dashHitmark+f, action.DashState)
		if f != 0 {
			a.Frames, a.Fn = nil, func(next action.Action) int { return dashFrames[next] + f }
			a.Length += f
		}
		a.OnRemoved = dashEnd
		return a
	}

	// skill
	aiTick := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Mirror Reflection of Doom (Tick)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		Mult:       skillDot[c.TalentSkill()],
		At:         aiPhantom.At,
	}
	aiExplode := aiPhantom
	aiExplode.Abil = "Mirror Reflection of Doom (Explode)"
	aiExplode.Mult = skill[c.TalentSkill()]
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 1*60, false)
		n := 3.0
		if s.Rand.Float64() < .33 {
			n = 4
		}
		s.QueueParticle(n, attributes.Hydro, c.ParticleDelay)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		hold := 0
		if p["hold"] != 0 {
			hold = 1
		}
		ai := aiTick
		c.Snapshot(&ai, &st.snap)
		for i := skillHitmarks[hold]; i < 300; i += 59 {
			s.QueueAttackWithSnap(&ai, &st.snap, c.Base.Level, i)
		}
		s.QueueAttack(&aiExplode, 0, skillHitmarks[hold]+243, particle)
		c.SetCDWithDelay(action.ActionSkill, 12*60, 24)
		return flat.AbilAnim(skillFrames[hold], skillFrames[hold][action.ActionBurst], action.SkillState)
	}

	// burst
	aiInit := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Illusory Bubble (Initial)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 25,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 10)),
	}
	aiBreak := aiInit
	aiBreak.Abil = "Illusory Bubble (Break)"
	aiBreak.AttackTag = attacks.AttackTagMonaBubbleBreak
	aiBreak.ICDTag = attacks.ICDTagNone
	aiBreak.Element = attributes.Physical
	aiBreak.Durability = 0
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Illusory Bubble (Explosion)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Hydro,
		Durability: 50,
		Mult:       explosion[c.TalentBurst()],
	}
	catch := func(*flat.Hit) { s.EnemyStatus(bubble, 481, true) }
	c.Burst = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiInit, -1, burstHitmark, catch)
		if hexa {
			c.AddStatus(c2Post, 60*5, false)
		}
		s.QueueAttack(&aiBreak, -1, burstHitmark+480)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(5)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionJump], action.BurstState)
	}

	return func() {
		omenDur := int(omenDuration[c.TalentBurst()] * 60)
		s.OnEnemyDamage(func(h *flat.Hit) {
			if hex && h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra) &&
				s.EnemyStatusIsActive(omen) && *refreshes > 0 && !s.EnemyStatusIsActive(refreshCD) {
				*refreshes--
				s.EnemyStatus(refreshCD, 0.5*60, true)
				s.EnemyStatus(omen, s.EnemyStatusExpiry(omen)-s.F+2*60, true)
			}
			if !s.EnemyStatusIsActive(bubble) || h.AttackTag != attacks.AttackTagMonaBubbleBreak && h.NoImpulse {
				return
			}
			s.EnemyDeleteStatus(bubble)
			s.EnemyStatus(omen, omenDur, true)
			if hexa {
				*refreshes = omenRefreshCap
			}
			s.QueueAttack(&aiBurst, 1, 1)
		})
		bonus := dmgBonus[c.TalentBurst()]
		for _, x := range s.Chars {
			x.AddAttackMod(omenBuff, -1, false, func(h *flat.Hit) {
				if marked() {
					h.Stats[attributes.DmgP] += bonus
				}
			})
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: a4, Dur: -1, Stat: attributes.HydroP, Extra: true, Fn: func() float64 { return st.a4 }})
			var again flat.Fn
			again = func(int) {
				st.a4 = 0.2 * c.NonExtraStat(attributes.ER)
				c.QueueTask(again, 0, 60)
			}
			again(0)
		}
		if hex {
			for _, x := range s.Chars {
				if x != c {
					x.AddReactBonusMod(glowVape, -1, false, func(ai *flat.Info) float64 {
						if !vaporize(ai) {
							return 0
						}
						v := 0.05 * float64(st.glow)
						st.glow = 0
						return v
					})
				}
			}
		}
		if cons >= 1 {
			var bonus [info.MaxChars]func(*flat.Info) float64
			for i := range s.Chars {
				bonus[i] = func(ai *flat.Info) float64 {
					switch {
					case ai.AttackTag == attacks.AttackTagSwirlHydro, ai.AttackTag == attacks.AttackTagECDamage, vaporize(ai),
						common.FlatLunarCharged(ai.AttackTag), common.FlatLunarCrystallize(ai.AttackTag):
					default:
						return 0
					}
					v := 0.15
					if hexa && s.Active() != i {
						v *= 1.6
					}
					return v
				}
			}
			give := flat.Fn(func(i int) { s.Chars[i].AddReactBonusMod(c1, 8*60, true, bonus[i]) })
			s.OnEnemyDamage(func(h *flat.Hit) {
				if s.EnemyStatusIsActive(omen) {
					s.After(give, h.ActorIndex, 1)
				}
			})
		}
		if cons >= 2 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal {
					return
				}
				if !c.StatusIsActive(c2Post) && s.Rand.Float64() > .2 || c.StatusIsActive(c2ICD) {
					return
				}
				c.DeleteStatus(c2Post)
				c.AddStatus(c2ICD, 5*60, true)
				doCA(53)
			})
		}
		if cons >= 4 {
			crit := func(h *flat.Hit) {
				if !marked() {
					return
				}
				h.Stats[attributes.CR] += 0.15
				if hexa && s.Chars[h.ActorIndex].Ref.IsHexerei {
					h.Stats[attributes.CD] += 0.15
				}
			}
			for _, x := range s.Chars {
				x.AddAttackMod(c4, -1, false, crit)
			}
			s.OnContribution(crit)
		}
		if cons >= 6 && hexa {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagExtra && marked() {
					h.Mult *= 2
				}
			})
			var look flat.Fn
			look = func(int) {
				c.QueueTask(look, 0, 0.3*60)
				if st.omenNear = near && marked(); st.omenNear {
					c6Start()
				} else if !dashing() {
					st.c6Src = -1
				}
			}
			look(0)
		}
	}
}
