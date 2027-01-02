package illuga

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

func init() { flat.RegisterChar(keys.Illuga, newFlat, "f4da273521a5ebe8") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 11
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ songs, moreBuilt, quills, c4Src int }{})
	var (
		partICD = s.Key(particleICDKey)
		burstK  = s.Key(burstKey)
		c1ICD   = s.Key(c1ICDKey)
		critK   = s.Key("illuga-a1-crit")
		emK     = s.Key("illuga-a1-em")
		c4K     = s.Key("illuga-c4")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("illuga %v[%v]", a, k)
			}
		}
	}

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		for i, mult := range attack[n] {
			off, box := info.Point{Y: attackOffsets[n][i]}, attackHitboxes[n][i]
			ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
			if n == 1 {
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
				HitlagFactor:       0.01,
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			})
		}
	}
	swing := flat.Fn(func(x int) { s.QueueAttack(&normals[x/4][x%4], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i, h := range attackHitmarks[n] {
			c.QueueTask(swing, n*4+i, h)
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		s.QueueAttack(&aiCharge, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// ascension 1 and constellation 6
	var c6 [3]float64 // crit rate, crit damage, em
	if cons >= 6 {
		c6 = [3]float64{c6CR - a1CR, c6CD - a1CD, c6EM - a1EM}
	}
	cr, cd, em := a1CR+c6[0], a1CD+c6[1], a1EM+c6[2]
	crit := func(h *flat.Hit) {
		if h.Element == attributes.Geo {
			h.Stats[attributes.CR] += cr
			h.Stats[attributes.CD] += cd
		}
	}
	gleam := s.Moonsign() >= 2
	a1 := flat.Fn(func(int) {
		if asc < 1 {
			return
		}
		for _, x := range s.Chars {
			if x == c {
				continue
			}
			x.AddAttackMod(critK, 20*60, true, crit)
			if gleam {
				x.AddStatMod(flat.StatMod{Key: emK, Dur: 20 * 60, Hitlag: true, Stat: attributes.EM, Val: em})
			}
		}
	})

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.5*60, true)
		n := 4.0
		if s.Rand.Float64() < 0.5 {
			n = 5
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	strike := func(abil string, tag attacks.AttackTag, poise, byEM, byDef float64, at info.AttackPattern, cb ...flat.CB) func() {
		base := flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			StrikeType: attacks.StrikeTypeBlunt,
			PoiseDMG:   poise,
			Element:    attributes.Geo,
			Durability: 25,
			At:         s.Pattern(at),
		}
		return func() {
			ai := base
			var x attributes.Stats
			c.Snapshot(&ai, &x)
			ai.FlatDmg = byEM*x[attributes.EM] + byDef*x.TotalDEF()
			s.QueueAttackWithSnap(&ai, &x, c.Base.Level, 0, cb...)
		}
	}
	lvl := c.TalentSkill()
	tapHit := strike("Dawnbearing Songbird (Tap)", attacks.AttackTagElementalArt, 75, skillTapEM[lvl], skillTapDef[lvl],
		combat.NewBoxHitOnTarget(s.Target(), info.Point{Y: -0.3}, 2, 12), particle)
	holdHit := strike("Dawnbearing Songbird (Hold)", attacks.AttackTagElementalArt, 100, skillHoldEM[lvl], skillHoldDef[lvl],
		combat.NewBoxHitOnTarget(s.Target(), info.Point{Y: -0.3}, 2, 35), particle)
	tap, hold := flat.Fn(func(int) { tapHit() }), flat.Fn(func(int) { holdHit() })
	c.Skill = func(p flat.Params) flat.Anim {
		if p["hold"] == 1 {
			s.After(hold, 0, skillHoldHitmark)
			s.After(a1, 0, 33)
			c.SetCDWithDelay(action.ActionSkill, 15*60, 33)
			return flat.AbilAnim(skillHoldFrames, skillHoldFrames[action.ActionSwap], action.SkillState)
		}
		c.QueueTask(tap, 0, skillTapHitmark)
		s.After(a1, 0, 24)
		c.SetCDWithDelay(action.ActionSkill, 15*60, 24)
		return flat.AbilAnim(skillTapFrames, skillTapFrames[action.ActionSwap], action.SkillState)
	}

	// burst
	var c4 flat.Fn
	c4 = func(src int) {
		if src != st.c4Src || !c.StatusIsActive(burstK) {
			return
		}
		s.ActiveChar().AddStatMod(flat.StatMod{Key: c4K, Dur: 1.1 * 60, Hitlag: true, Stat: attributes.DEF, Val: 200})
		c.QueueTask(c4, src, 60)
	}
	lvl = c.TalentBurst()
	burstHit := strike("Shadowless Reflection", attacks.AttackTagElementalBurst, 150, burstEM[lvl], burstDef[lvl],
		combat.NewCircleHitOnTarget(s.Player(), nil, 6.5))
	sing := flat.Fn(func(int) {
		// the hit goes last in gcsim, but nothing before it touches the snapshot
		c.AddStatus(burstK, 20*60, true)
		st.quills = 0
		standing := min(s.AllConstructs(), 3)
		st.songs, st.moreBuilt = 21+5*standing, 3-standing
		burstHit()
		if cons >= 4 {
			st.c4Src = s.F
			c4(s.F)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.After(sing, 0, burstHitmark)
		a1(0)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	aiC2 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Aedon C2 Hit",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   75,
		Element:    attributes.Geo,
		Durability: 25,
	}

	return func() {
		n := 0
		for _, x := range s.Chars {
			if e := x.Base.Element; e == attributes.Geo || e == attributes.Hydro {
				n++
			}
		}
		bonus, crystal := burstBuffGeo[c.TalentBurst()], burstBuffLcr[c.TalentBurst()]
		if asc >= 4 {
			bonus += a4GeoBuff[min(n, 3)]
			crystal += a4LcrBuff[min(n, 3)]
		}
		if asc >= 1 {
			s.OnContribution(func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagReactionLunarCrystallize && h.ActorIndex != c.Index && s.Chars[h.ActorIndex].AttackModIsActive(critK) {
					h.Stats[attributes.CR] += cr
					h.Stats[attributes.CD] += cd
				}
			})
		}
		s.OnConstruct(func() {
			if st.moreBuilt > 0 && c.StatusIsActive(burstK) {
				st.moreBuilt--
				st.songs += 5
			}
		})
		s.OnEnemyHit(func(h *flat.Hit) {
			if h.Element != attributes.Geo || h.ActorIndex != s.Active() || !c.StatusIsActive(burstK) || st.songs <= 0 {
				return
			}
			by := bonus
			switch h.AttackTag {
			case attacks.AttackTagDirectLunarCrystallize:
				by = crystal
			case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
				attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			default:
				return
			}
			amt := by * c.Stat(attributes.EM)
			st.songs--
			h.FlatDmg += amt
			if cons >= 2 {
				if st.quills++; st.quills >= c2QuillThreshold {
					st.quills -= c2QuillThreshold
					ai := aiC2
					ai.FlatDmg = c.Stat(attributes.EM) * 4
					ai.FlatDmg += c.TotalDef() * 2
					s.QueueAttack(&ai, c2Hitmark, c2Hitmark)
				}
			}
			if st.songs <= 0 {
				c.DeleteStatus(burstK)
			}
		})
		if cons >= 1 {
			s.OnReact(func(h *flat.Hit) {
				if c.Index != s.Active() || c.StatusIsActive(c1ICD) || h.ActorIndex != c.Index {
					return
				}
				c.AddStatus(c1ICD, 15*60, true)
				c.AddEnergy(12)
			}, flat.CrystallizeCryo, flat.CrystallizeElectro, flat.CrystallizeHydro, flat.CrystallizePyro, flat.LunarCrystallize)
		}
	}
}
