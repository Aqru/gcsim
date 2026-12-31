package hutao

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

func init() { flat.RegisterChar(keys.HuTao, newFlat, "ab6a0afc65e3e775") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 10
	cons := c.Cons
	st := flat.Keep(s, &struct {
		applyA1   bool
		healCount int
		healSrc   float64
		healBonus float64
		prev      int // normal attack before the charged one, -1
	}{})

	var (
		papilio = s.Key(paramitaBuff)
		ballICD = s.Key(paramitaEnergyICD)
		blossom = s.Key(bbDebuff)
		a1Key   = s.Key(a1BuffKey)
		c6ICD   = s.Key(c6ICDKey)
		c6Key   = s.Key("hutao-c6")
	)

	c.Infuse = func(ai *flat.Info) {
		if !c.StatModIsActive(papilio) {
			return
		}
		switch ai.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			ai.Element = attributes.Pyro
		}
	}
	c.Stam = func(a action.Action) float64 {
		if a != action.ActionCharge {
			return -1
		}
		if cons >= 1 && c.StatModIsActive(papilio) {
			return 0
		}
		return 25
	}

	particle := func(*flat.Hit) {
		if !c.StatModIsActive(papilio) || c.StatusIsActive(ballICD) {
			return
		}
		c.AddStatus(ballICD, 5*60, true)
		count := 2.0
		if s.Rand.Float64() < 0.5 {
			count = 3
		}
		s.QueueParticle(count, attributes.Pyro, c.ParticleDelay)
	}

	// blood blossom
	aiBB := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Blood Blossom",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 25,
		Mult:       bb[c.TalentSkill()],
	}
	var bbTick flat.Fn
	bbTick = func(src int) {
		if int(*s.EnemyTag(blossom)) != src || !s.EnemyStatusIsActive(blossom) {
			return
		}
		ai := aiBB
		if cons >= 2 {
			ai.FlatDmg += c.MaxHP() * 0.1
		}
		s.QueueAttack(&ai, 0, 0)
		s.QueueEnemyTask(bbTick, src, 240)
	}
	applyBB := func(*flat.Hit) {
		if !s.EnemyStatusIsActive(blossom) {
			s.QueueEnemyTask(bbTick, s.F, 240)
			*s.EnemyTag(blossom) = int32(s.F)
		}
		s.EnemyStatus(blossom, 570, true)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionAttack], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionAttack], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})
	hotLow, hotHigh := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFramesB, Hitmark: lowPlungeHitmarkB, CanQueue: lowPlungeFramesB[action.ActionAttack], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFramesB, Hitmark: highPlungeHitmarkB, CanQueue: highPlungeFramesB[action.ActionBurst], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmarkB,
		TouchY:  1,
		Edit: func(ai *flat.Info) {
			ai.Element, ai.IgnoreInfusion = attributes.Pyro, true
			if ai.Durability > 0 {
				ai.Abil += " (Paramita Papilio)"
			}
		},
	})
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if c.StatModIsActive(papilio) {
			return hotLow(p)
		}
		return low(p)
	}
	c.HighPlunge = func(p flat.Params) flat.Anim {
		if c.StatModIsActive(papilio) {
			return hotHigh(p)
		}
		return high(p)
	}

	// attack
	type set struct {
		marks  [][]int
		halt   [][]float64
		def    [][]bool
		boxes  [][][]float64
		off    [][][]float64
		angles []float64
	}
	var normals [2][normalHitNum][]flat.Info
	for k, t := range [2]set{
		{attackHitmarks, attackHitlagHaltFrame, attackDefHalt, attackHitboxes, attackOffsets, attackFanAngles},
		{ppAttackHitmarks, ppAttackHitlagHaltFrame, ppAttackDefHalt, ppAttackHitboxes, ppAttackOffsets, ppAttackFanAngles},
	} {
		for n := range attack {
			for i, mult := range attack[n] {
				ai := flat.Info{
					ActorIndex:         c.Index,
					Abil:               fmt.Sprintf("Normal %v", n),
					Mult:               mult[c.TalentAttack()],
					AttackTag:          attacks.AttackTagNormal,
					ICDTag:             attacks.ICDTagNormalAttack,
					ICDGroup:           attacks.ICDGroupDefault,
					StrikeType:         attacks.StrikeTypeSlash,
					Element:            attributes.Physical,
					Durability:         25,
					HitlagFactor:       0.01,
					HitlagHaltFrames:   t.halt[n][i] * 60,
					CanBeDefenseHalted: t.def[n][i],
				}
				if n == 1 {
					ai.StrikeType = attacks.StrikeTypeSpear
				}
				off, box := t.off[n][i], t.boxes[n][i]
				ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{X: off[0], Y: off[1]}, box[0], t.angles[n])
				if n == 1 || (n == 4 && i == 1) {
					ap = combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: off[1]}, box[0], box[1])
				}
				ai.At = s.Pattern(ap)
				normals[k][n] = append(normals[k][n], ai)
			}
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[0][x>>4][x&15], 0, 0) })
	ppHit := flat.Fn(func(x int) { s.QueueAttack(&normals[1][x>>4][x&15], 0, 0, particle) })
	toCharge := func(next action.Action) bool { return next == action.ActionCharge }
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks, fr, fn := attackHitmarks[n], attackFrames, hit
		pp := c.StatModIsActive(papilio)
		if pp {
			marks, fr, fn = ppAttackHitmarks[n], ppAttackFrames, ppHit
		}
		for i, m := range marks {
			c.QueueTask(fn, n<<4|i, m)
		}
		a := c.NormalAnim(fr, marks[len(marks)-1])
		if pp && n == 1 {
			a.Normalized = toCharge
		}
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge Attack",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		ICDGroup:           attacks.ICDGroupPoleExtraAttack,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		IsDeployable:       true,
		At:                 s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	ppCharge := aiCharge
	ppCharge.StrikeType = attacks.StrikeTypeSlash
	ppFrames := func(next action.Action) int {
		if st.prev == -1 || next != action.ActionDash && next != action.ActionJump {
			return ppChargeFrames[next]
		}
		dash := next == action.ActionDash
		switch st.prev {
		case 0:
			if dash {
				return 1
			}
			return 2
		case 1:
			if dash {
				return 4
			}
			return 5
		case 2:
			return 2
		case 3, 4:
			return 3
		}
		return 500
	}
	ppRemoved := func(next action.AnimationState) {
		if next != action.BurstState {
			c.ExtendStatMod(papilio, -1.8*60)
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		if !c.StatModIsActive(papilio) {
			s.QueueAttack(&aiCharge, 0, chargeHitmark)
			return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
		}
		c.ExtendStatMod(papilio, 1.8*60)
		s.QueueAttack(&ppCharge, 0, ppChargeHitmark, particle, applyBB)
		st.prev = -1
		if char, a := s.LastAction(); char == c.Index && a == action.ActionAttack {
			if st.prev = c.NormalCounter - 1; st.prev < 0 {
				st.prev = c.NormalHits - 1
			}
		}
		return flat.Anim{
			Fn:        ppFrames,
			Length:    ppChargeFrames[action.InvalidAction],
			CanQueue:  1,
			State:     action.ChargeAttackState,
			OnRemoved: ppRemoved,
		}
	}

	// skill
	a1 := func() {
		if c.Base.Ascension < 1 || !st.applyA1 {
			return
		}
		st.applyA1 = false
		for i, x := range s.Chars {
			if i != c.Index {
				x.AddStatMod(flat.StatMod{Key: a1Key, Dur: 480, Hitlag: true, Stat: attributes.CR, Val: 0.12})
			}
		}
	}
	a1Task := flat.Fn(func(int) { a1() })
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Paramita (0 dmg)",
		AttackTag:  attacks.AttackTagNone,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 3)),
	}
	c.Skill = func(flat.Params) flat.Anim {
		atk := min(ppatk[c.TalentSkill()]*c.MaxHP(), c.Stat(attributes.BaseATK)*4)
		c.AddStatMod(flat.StatMod{Key: papilio, Dur: 540 + skillStart, Hitlag: true, Stat: attributes.ATK, Extra: true, Val: atk})
		st.applyA1 = true
		c.QueueTask(a1Task, 0, 540+skillStart)
		s.Drain(c.Index, 0.30*c.HP())
		s.QueueAttack(&aiSkill, skillStart, skillStart)
		c.SetCDWithDelay(action.ActionSkill, 960, 14)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionBurst], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagNone,
		ICDGroup:   attacks.ICDGroupDefault,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Pyro,
		Durability: 50,
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	var burstBB flat.CB
	if cons >= 2 {
		burstBB = applyBB
	}
	burstHeal := func(*flat.Hit) {
		if st.healCount == 5 {
			return
		}
		st.healCount++
		s.Heal(c.Index, c.Index, st.healSrc, st.healBonus)
	}
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		ai.Abil, ai.Mult = "Spirit Soother", burst[c.TalentBurst()]
		re := regen[c.TalentBurst()]
		if c.HPRatio() <= 0.5 {
			ai.Abil, ai.Mult = "Spirit Soother (Low HP)", burstLow[c.TalentBurst()]
			re = regenLow[c.TalentBurst()]
		}
		st.healCount = 0
		st.healSrc, st.healBonus = c.MaxHP()*re, c.Stat(attributes.Heal)
		s.QueueAttack(&ai, 0, burstHitmark, burstBB, burstHeal)
		c.ConsumeEnergy(68)
		c.SetCDWithDelay(action.ActionBurst, 900, 62)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			if c.StatModIsActive(papilio) {
				a1()
				c.DeleteStatMod(papilio)
			}
		})
		if c.Base.Ascension >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("hutao-a4"), Dur: -1, Stat: attributes.PyroP, Fn: func() float64 {
				if c.HPRatio() <= 0.5 {
					return 0.33
				}
				return 0
			}})
		}
		// c4 needs an enemy that dies
		if cons < 6 {
			return
		}
		var check flat.Fn
		check = func(atOne int) {
			c.QueueTask(check, 1, 120)
			if c.StatusIsActive(c6ICD) || c.HPRatio() > 0.25 || atOne != 0 && c.HP() >= 2 {
				return
			}
			if c.HPRatio() <= 0 {
				c.SetHP(1)
			}
			c.AddStatMod(flat.StatMod{Key: c6Key, Dur: 600, Hitlag: true, Stat: attributes.CR, Val: 1})
			c.AddStatus(c6ICD, 3600, false)
		}
		s.OnHPDrain(func(d flat.Drained) {
			if d.Amount > 0 {
				check(0)
			}
		})
		s.After(check, 1, 1)
	}
}
