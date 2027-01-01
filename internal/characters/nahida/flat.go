package nahida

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

func init() { flat.RegisterChar(keys.Nahida, newFlat, "b154d9bf4966a927") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 50
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 11, 11
	cons := c.Cons
	st := flat.Keep(s, &struct {
		interval     int
		burstSrc     int
		a1           float64
		a4Dmg, a4CR  float64
		c6Count      int
		markCount    int
		pyro, electr int
		hydro        int
	}{})

	var (
		mark    = s.Key(skillMarkKey)
		icd     = s.Key(skillICDKey)
		partICD = s.Key(triKarmaParticleICD)
		within  = s.Key(withinBurstKey)
		inBurst = s.PublicStatus(burstKey)
		a1Key   = s.Key(a1BuffKey)
		c6On    = s.Key(c6ActiveKey)
		c6ICD   = s.Key(c6ICDKey)
	)

	// c6
	aiC6 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Tri-Karma Purification: Karmic Oblivion",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNahidaC6,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       2,
	}
	var c6CB flat.CB
	if cons >= 6 {
		c6CB = func(*flat.Hit) {
			if !s.EnemyStatusIsActive(mark) || st.c6Count >= 6 || !c.StatusIsActive(c6On) || c.StatusIsActive(c6ICD) {
				return
			}
			c.AddStatus(c6ICD, 0.2*60, true)
			ai := aiC6
			var snap attributes.Stats
			c.Snapshot(&ai, &snap)
			ai.FlatDmg = snap[attributes.EM] * 4
			s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 1)
			st.c6Count++
		}
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		normals[n] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Normal %v", n),
			AttackTag:  attacks.AttackTagNormal,
			ICDTag:     attacks.ICDTagNormalAttack,
			ICDGroup:   attacks.ICDGroupDefault,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       attack[n][c.TalentAttack()],
			At: s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: attackOffsets[n]},
				attackHitboxes[n][0], attackHitboxes[n][1])),
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n], c6CB)
		a := c.NormalAnim(attackFrames, attackFrames[n][action.ActionSwap])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Charge Attack",
		AttackTag:  attacks.AttackTagExtra,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       charge[c.TalentAttack()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -3}, 6, 6)),
	}
	short := make([]int, len(chargeFrames))
	for i, f := range chargeFrames {
		short[i] = f - 10
	}
	c.Charge = func(flat.Params) flat.Anim {
		windup, fr := 0, chargeFrames
		if s.State() == action.NormalAttackState {
			windup, fr = 10, short
		}
		s.QueueAttack(&aiCharge, chargeHitmark-windup, chargeHitmark-windup, c6CB)
		return flat.AbilAnim(fr, fr[action.ActionDash], action.ChargeAttackState)
	}

	// skill
	aiPress := flat.Info{
		ActorIndex: c.Index,
		Abil:       "All Schemes to Know (Press)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skillPress[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.2}, 4.6)),
	}
	aiHold := aiPress
	aiHold.Abil = "All Schemes to Know (Hold)"
	aiHold.Mult = skillHold[c.TalentSkill()]
	aiHold.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 25))
	markCB := func(*flat.Hit) {
		if st.markCount < 8 {
			s.EnemyStatus(mark, 1500, true)
			st.markCount++
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		st.markCount = 0
		if p["hold"] == 0 {
			s.QueueAttack(&aiPress, 0, skillPressHitmark, markCB)
			c.SetCDWithDelay(action.ActionSkill, skillPressCD, 11)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
		}
		hold := max(min(p["hold"], 300), 1) - 1
		s.QueueAttack(&aiHold, 0, hold+3+30, markCB)
		c.SetCDWithDelay(action.ActionSkill, skillHoldCD, hold+30)
		return flat.Anim{
			Fn:       func(next action.Action) int { return hold + skillHoldFrames[next] },
			Length:   hold + skillHoldFrames[action.InvalidAction],
			CanQueue: hold + skillHoldFrames[action.ActionSwap],
			State:    action.SkillState,
		}
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("nahida %v[%v]", a, k)
			}
		}
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 7*60, true)
		s.QueueParticle(3, attributes.Dendro, c.ParticleDelay)
	}
	aiKarma := aiC6
	aiKarma.Abil = triKarmaAbil
	aiKarma.ICDTag = attacks.ICDTagNahidaSkill
	aiKarma.ICDGroup = attacks.ICDGroupNahidaSkill
	aiKarma.Mult = triKarmaAtk[c.TalentSkill()]
	karma := func() {
		if c.StatusIsActive(icd) || !s.EnemyStatusIsActive(mark) {
			return
		}
		c.AddStatus(icd, st.interval, true)
		ai := aiKarma
		var snap attributes.Stats
		c.Snapshot(&ai, &snap)
		ai.FlatDmg = snap[attributes.EM] * triKarmaEM[c.TalentSkill()]
		s.QueueAttackWithSnap(&ai, &snap, c.Base.Level, 3, particle)
	}
	var updateInterval flat.Fn
	updateInterval = func(int) {
		st.interval = 2.5 * 60
		if st.electr > 0 && c.StatusIsActive(within) {
			st.interval -= int(burstTriKarmaCDReduction[st.electr-1][c.TalentBurst()] * 60)
		}
		c.QueueTask(updateInterval, 0, 60)
	}

	// burst
	if !s.Player().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, 20)) {
		flat.Refuse("nahida's burst area")
	}
	pyroBonus := func(h *flat.Hit) {
		if h.Abil == triKarmaAbil {
			h.Stats[attributes.DmgP] += burstTriKarmaDmgBonus[st.pyro-1][c.TalentBurst()]
		}
	}
	a1 := make([]flat.StatMod, len(s.Chars))
	for i := range a1 {
		a1[i] = flat.StatMod{Key: a1Key, Dur: 60, Stat: attributes.EM, Extra: true, Fn: func() float64 {
			if s.Active() == i {
				return st.a1
			}
			return 0
		}}
	}
	burstTick := flat.Fn(func(src int) {
		if src != st.burstSrc {
			return
		}
		c.AddStatus(within, 60, true)
		if st.pyro > 0 {
			c.AddAttackMod(inBurst, 60, true, pyroBonus)
		}
		if c.Base.Ascension >= 1 {
			for i, x := range s.Chars {
				x.AddStatMod(a1[i])
			}
		}
	})
	burstStart := flat.Fn(func(f int) {
		st.burstSrc = s.F
		s.StatusAdd(inBurst, f)
		if c.Base.Ascension >= 1 {
			em := 0.0
			for _, x := range s.Chars {
				em = max(em, x.NonExtraStat(attributes.EM))
			}
			st.a1 = min(0.25*em, 250)
		}
		for i := 30; i <= f; i += 30 {
			s.After(burstTick, s.F, i)
		}
		if cons >= 6 {
			c.AddStatus(c6On, 600, true)
			st.c6Count = 0
			c.DeleteStatus(c6ICD)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		dur := 15.0
		if st.hydro > 0 {
			dur += burstTriKarmaDurationExtend[st.hydro-1][c.TalentBurst()]
		}
		s.After(burstStart, int(dur*60), 66)
		c.ConsumeEnergy(5)
		c.SetCD(action.ActionBurst, 810)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	var a4Tick flat.Fn
	a4Tick = func(int) {
		em := c.Stat(attributes.EM)
		st.a4Dmg, st.a4CR = 0, 0
		if em > 200 {
			em -= 200
			st.a4Dmg = min(em*0.001, 0.8)
			st.a4CR = min(em*0.0003, 0.24)
		}
		s.After(a4Tick, 0, 30)
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			switch h.AttackTag {
			case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
				karma()
			}
		})
		s.OnReact(func(*flat.Hit) { karma() }, flat.EnemyReaction...)
		updateInterval(0)
		for _, x := range s.Chars {
			switch x.Base.Element {
			case attributes.Pyro:
				st.pyro++
			case attributes.Hydro:
				st.hydro++
			case attributes.Electro:
				st.electr++
			}
		}
		if cons >= 1 {
			st.pyro++
			st.hydro++
			st.electr++
		}
		st.pyro, st.hydro, st.electr = min(st.pyro, 2), min(st.hydro, 2), min(st.electr, 2)
		if c.Base.Ascension >= 4 {
			c.AddAttackMod(s.Key(a4BuffKey), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt && (h.Abil == triKarmaAbil || h.Abil == aiC6.Abil) {
					h.Stats[attributes.DmgP] += st.a4Dmg
					h.Stats[attributes.CR] += st.a4CR
				}
			})
			a4Tick(0)
		}
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("nahida-c4"), Dur: -1, Stat: attributes.EM, Fn: func() float64 {
				if s.EnemyStatusIsActive(mark) {
					return 100
				}
				return 0
			}})
		}
		if cons < 2 {
			return
		}
		s.OnEnemyHit(func(h *flat.Hit) {
			if !s.EnemyStatusIsActive(mark) {
				return
			}
			switch h.AttackTag {
			case attacks.AttackTagBurningDamage, attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
				h.Stats[attributes.CR] += 0.2
				h.Stats[attributes.CD] = 1
			}
		})
		shred := s.Key("nahida-c2")
		s.OnReact(func(*flat.Hit) {
			if s.EnemyStatusIsActive(mark) {
				s.AddDefMod(shred, 480, -0.3)
			}
		}, flat.Quicken, flat.Aggravate, flat.Spread)
		for _, x := range s.Chars {
			x.AddAttackMod(s.Key("nahida-c2-lunarbloom"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagDirectLunarBloom && s.EnemyStatusIsActive(mark) {
					h.Stats[attributes.CR] += 0.1
					h.Stats[attributes.CD] += 0.2
				}
			})
		}
	}
}
