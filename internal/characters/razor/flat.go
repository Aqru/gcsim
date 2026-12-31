package razor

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

func init() { flat.RegisterChar(keys.Razor, newFlat, "d8c55dfe06c1f055") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.Switch("hexerei") // in c.Ref.IsHexerei
	c.EnergyMax = 80
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 18
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct{ sigils int }{})
	var (
		hexa     = c.Ref.IsHexerei
		hex      = hexa && s.Ref.Player.GetHexereiCount() >= 2
		fang     = s.Key(burstBuffKey)
		sigil    = s.Key(skillSigilKey)
		surgeICD = s.Key(hexereiICDKey)
		pressICD = s.Key(pressParticleICDKey)
		holdICD  = s.Key(holdParticleICDKey)
		c4       = s.Key("razor-c4")
		c6ICD    = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("razor %v[%v]", a, k)
			}
		}
		if a == action.ActionCharge {
			flat.Refuse("razor charge")
		}
	}
	bursting := func() bool { return c.StatModIsActive(fang) }
	area := func(y float64, box []float64) *flat.Pattern {
		if len(box) == 2 {
			return s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: y}, box[0], box[1]))
		}
		return s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: y}, box[0]))
	}

	// sigils
	aiSurge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Surge of Lightning",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       1.5,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2}, 5)),
	}
	surged := flat.Fn(func(int) { c.AddEnergy(7) })
	more := 1
	if hexa && cons >= 6 {
		more = 3
	}
	onSigil := func(*flat.Hit) {
		if !c.StatModIsActive(sigil) {
			st.sigils = 0
		}
		st.sigils += more
		if st.sigils > 3 {
			st.sigils = 3
			if hex && bursting() && !c.StatusIsActive(surgeICD) {
				c.AddStatus(surgeICD, 60+74, false)
				s.QueueAttack(&aiSurge, 0, 37)
				s.After(surged, 0, 74)
			}
		}
		c.AddStatMod(flat.StatMod{Key: sigil, Dur: 18 * 60, Stat: attributes.ER, Val: float64(st.sigils) * 0.2})
	}
	c6Buff := s.StatMods(hexereiC6BuffKey, 15*60, false, []attributes.Stat{attributes.CR, attributes.CD}, func(i int) float64 { return [...]float64{0.1, 0.5}[i] })
	clearSigils := flat.Fn(func(int) {
		if !c.StatModIsActive(sigil) {
			st.sigils = 0
			return
		}
		if st.sigils > 0 {
			c.AddEnergy(float64(st.sigils) * 5)
			st.sigils = 0
			if cons >= 6 && hexa {
				c6Buff(c)
			}
			c.DeleteStatMod(sigil)
		}
	})

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// attack
	var normals, wolves [normalHitNum]flat.Info
	var onWolf [normalHitNum]flat.CB
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           attackPoiseDMG[n],
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       attackHitlagFactor[n],
			HitlagHaltFrames:   attackHitlagHaltFrame[n],
			CanBeDefenseHalted: true,
			At:                 area(attackOffsets[n], attackHitboxes[n]),
		}
		wolves[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("The Wolf Within %v", n),
			AttackTag:  attacks.AttackTagElementalBurst,
			ICDTag:     attacks.ICDTagElementalBurst,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Electro,
			Durability: 25,
			At:         area(burstAttackOffsets[n], burstAttackHitboxes[n]),
		}
		onWolf[n] = func(h *flat.Hit) {
			ai := wolves[n]
			ai.Mult = wolfDmg[c.TalentBurst()] * h.Mult
			if hexa {
				ai.FlatDmg += 0.7 * c.TotalAtk()
			}
			s.QueueAttack(&ai, 1, 1)
		}
	}
	aiC6 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lupus Fulguris",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       1,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 0.7}, 1.5)),
	}
	onC6Hit := func(h *flat.Hit) {
		if !bursting() {
			onSigil(h)
		}
	}
	var onC6 flat.CB
	if cons >= 6 {
		onC6 = func(*flat.Hit) {
			if c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 600, true)
			s.QueueAttack(&aiC6, 1, 1, onC6Hit)
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		var wolf flat.CB
		if bursting() {
			wolf = onWolf[n]
		}
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m, wolf, onC6)
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// skill
	particles := func(icd flat.Key, num float64) flat.CB {
		return func(*flat.Hit) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 1*60, true)
			s.QueueParticle(num, attributes.Electro, c.ParticleDelay)
		}
	}
	onPress, onHold := particles(pressICD, 3), particles(holdICD, 4)
	var onC4 flat.CB
	if cons >= 4 {
		onC4 = func(*flat.Hit) { s.AddDefMod(c4, 7*60, -0.15) }
	}
	var presses [2]flat.Info // outside of the burst and in it
	for i, radius := range [...]float64{2.4, 3} {
		presses[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               "Claw and Thunder (Press)",
			AttackTag:          attacks.AttackTagElementalArt,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Electro,
			Durability:         25,
			Mult:               skillPress[c.TalentSkill()],
			HitlagHaltFrames:   0.1 * 60,
			HitlagFactor:       0.03,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 1}, radius, 240)),
		}
	}
	aiHold := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Claw and Thunder (Hold)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   300,
		Element:    attributes.Electro,
		Durability: 25,
		Mult:       skillHold[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5)),
	}
	cdPress, cdHold := 6*60, 10*60
	if asc >= 1 {
		cdPress, cdHold = int(float64(cdPress)*0.82), int(float64(cdHold)*0.82)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		i, press, hold := 0, onPress, onHold
		if bursting() {
			i, press, hold = 1, nil, nil
		}
		if p["hold"] > 0 {
			m := skillHoldHitmarks[i]
			s.QueueAttack(&aiHold, m, m, hold)
			s.After(clearSigils, 0, m)
			c.SetCDWithDelay(action.ActionSkill, cdHold, skillHoldCDStarts[i])
			return flat.AbilAnim(skillHoldFrames[i], skillHoldFrames[i][action.ActionJump], action.SkillState)
		}
		m := skillPressHitmarks[i]
		s.QueueAttack(&presses[i], m, m, press, onC4, onSigil)
		c.SetCDWithDelay(action.ActionSkill, cdPress, skillPressCDStarts[i])
		return flat.AbilAnim(skillPressFrames[i], skillPressFrames[i][action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lightning Fang",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   51.75,
		Element:    attributes.Electro,
		Durability: 50,
		Mult:       burstDmg[c.TalentBurst()],
		At:         aiHold.At,
	}
	begin := flat.Fn(func(int) {
		if asc >= 1 {
			c.ResetCD(action.ActionSkill)
		}
		c.AddStatMod(flat.StatMod{Key: fang, Dur: 15 * 60, Hitlag: true, Stat: attributes.AtkSpd, Val: burstATKSpeed[c.TalentBurst()]})
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.After(begin, 0, burstHitmark)
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark)
		c.SetCD(action.ActionBurst, 1200)
		c.ConsumeEnergy(6)
		s.After(clearSigils, 0, 7)
		return flat.AbilAnim(burstFrames, burstHitmark, action.BurstState)
	}

	return func() {
		s.OnSwap(func(prev, _ int) {
			if prev == c.Index && bursting() {
				c.DeleteStatMod(fang)
			}
		})
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("razor-a4"), Dur: -1, Stat: attributes.ER, Fn: func() float64 {
				if c.Energy/c.EnergyMax >= 0.5 {
					return 0
				}
				return 0.3
			}})
		}
		s.UtilityDash(c)
		if cons >= 1 {
			c1 := s.Key("razor-c1")
			s.OnParticle(func() {
				if s.Active() == c.Index {
					c.AddStatMod(flat.StatMod{Key: c1, Dur: 8 * 60, Hitlag: true, Stat: attributes.DmgP, Val: 0.1})
				}
			})
		}
		if cons >= 2 && s.ToDeath() {
			weak := func(h *flat.Hit) {
				if s.EnemyHPRatio() < 0.3 {
					h.Stats[attributes.CR] += 0.1
				}
			}
			c.AddAttackMod(s.Key("razor-c2"), -1, false, weak)
			s.OnContribution(weak)
		}
	}
}
