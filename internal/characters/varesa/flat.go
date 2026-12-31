package varesa

import (
	"errors"
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Varesa, newFlat, "40ffba0dec18ceca") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 34, 4
	flat.Keep(s, &c.N0Xingqiu)
	flat.Keep(s, &c.N0Yelan)
	c.SetNumCharges(action.ActionSkill, 2)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		particles bool
		free      bool // the skill has no cooldown
		leaves    bool // the blessing ends with the animation
		short     bool // the last burst was Volcano Kablam
		windup    int
		atk       float64 // as it was at the last look of a1
		a4        [2]struct{ id, at int }
		a4ID      int
	}{})
	flats := flat.Keep(s, new(flat.Slots))
	var (
		ns     = c.NewNightsoul()
		follow = s.Key(skillStatus)
		apex   = s.Key(apexState)
		crash  = s.Key(a1Status)
		c4     = s.Key(c4Status)
	)
	ns.Max = 40
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionHighPlunge && a != action.ActionLowPlunge || k != "collision" {
				flat.Refuse("varesa %v[%v]", a, k)
			}
		}
	}
	c.Ready = func(a action.Action) bool {
		switch a {
		case action.ActionSkill:
			return st.free && !st.leaves
		case action.ActionBurst:
			return c.StatusIsActive(apex) && c.Energy >= kablamCost
		}
		return false
	}
	c.Blocked = func(a action.Action) bool {
		return a == action.ActionBurst && c.StatusIsActive(apex) && c.Energy < kablamCost
	}
	c.Stam = func(a action.Action) float64 {
		if a == action.ActionCharge && c.StatusIsActive(follow) {
			return 0
		}
		return -1
	}

	// nightsoul
	leave := func() {
		st.free = false
		ns.ExitBlessing()
		c.N0Xingqiu, c.N0Yelan = 34, 4
	}
	ns.Exit = leave
	gather := flat.Fn(func(int) {
		ns.Generate(25)
		if !ns.HasBlessing() && ns.Points() == ns.Max {
			ns.Enter(ns.Points(), 15*60)
			st.free = true
			c.N0Xingqiu, c.N0Yelan = 23, 5
		}
	})
	// removed is called by the next action too: gcsim is not sure that OnRemoved comes before it
	removed := func(next action.AnimationState) {
		if next != action.BurstState && st.leaves {
			leave()
			st.leaves = false
		}
	}
	hit := func(abil string, tag attacks.AttackTag, icd attacks.ICDTag, strike attacks.StrikeType, mult float64, at info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       abil,
			AttackTag:  tag,
			ExtraTag:   attacks.AttackTagNightsoul,
			ICDTag:     icd,
			StrikeType: strike,
			Element:    attributes.Electro,
			Durability: 25,
			Mult:       mult,
			At:         s.Pattern(at),
		}
	}
	at := func(y float64, box []float64) info.AttackPattern {
		if len(box) == 1 {
			return combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: y}, box[0])
		}
		return combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: y}, box[0], box[1])
	}

	// attack
	var normals, fiery [normalHitNum]flat.Info
	var afterNormal, afterFiery [normalHitNum]func(action.Action) int
	for n := range normals {
		normals[n] = hit(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeDefault, attack[n][c.TalentAttack()],
			at(attackOffsets[n], attackHitboxes[n]))
		normals[n].HitlagFactor = attackHitlagFactor[n]
		normals[n].HitlagHaltFrames = attackHitlagHaltFrame[n] * 60
		fiery[n] = hit(fmt.Sprintf("Fiery Passion %v", n), attacks.AttackTagNormal, attacks.ICDTagNormalAttack, attacks.StrikeTypeDefault, fieryAttack[n][c.TalentAttack()],
			at(fieryAttackOffsets[n], fieryAttackHitboxes[n]))
		fiery[n].HitlagFactor = 0.01
		fiery[n].HitlagHaltFrames = 0.03 * 60
		for _, ai := range []*flat.Info{&normals[n], &fiery[n]} {
			ai.ExtraTag = attacks.AttackTagNone
			ai.CanBeDefenseHalted = true
		}
		afterNormal[n] = func(next action.Action) int { return attackFrames[n][next] - st.windup }
		afterFiery[n] = func(next action.Action) int { return fieryAttackFrames[n][next] - st.windup }
	}
	c.Attack = func(p flat.Params) flat.Anim {
		removed(action.NormalAttackState)
		if c.StatusIsActive(follow) {
			return c.Charge(p)
		}
		n, x := c.NormalCounter, s.State()
		c.AdvanceNormal()
		if ns.HasBlessing() {
			st.windup = 6
			switch {
			case x == action.NormalAttackState, x == action.BurstState && st.short:
				st.windup = 0
			case x == action.BurstState:
				st.windup = 4
			}
			m := fieryAttackHitmarks[n] - st.windup
			s.QueueAttack(&fiery[n], m, m)
			return flat.Anim{
				Fn:       afterFiery[n],
				Length:   fieryAttackFrames[n][action.InvalidAction] - st.windup,
				CanQueue: fieryAttackCQA[n] - st.windup,
				State:    action.NormalAttackState,
			}
		}
		st.windup = 0
		if n == 0 {
			st.windup = 6
			if x == action.BurstState && st.short {
				st.windup = 4
			}
		}
		m := attackHitmarks[n] - st.windup
		s.QueueAttack(&normals[n], m, m)
		return flat.Anim{
			Fn:       afterNormal[n],
			Length:   attackFrames[n][action.InvalidAction] - st.windup,
			CanQueue: attackCQA[n] - st.windup,
			State:    action.NormalAttackState,
		}
	}

	// charge: without the blessing and with it, slow and after the skill
	var charges [2][2]flat.Info
	var chargeAnims [2][2]flat.Anim
	for i, x := range []struct {
		abil               string
		mult, poise        float64
		frames             []int
		hitmark, fast, cut int
	}{
		{"Charged Attack", charged[c.TalentAttack()], 80, chargeFrames, chargeHitmark, fastChargeHitmark, fastChargedFrame},
		{"Fiery Passion Charged Attack", fieryCharged[c.TalentAttack()], 120, fieryChargeFrames, fieryChargeHitmark, fastFieryChargeHitmark, fastFieryChargedFrame},
	} {
		ai := hit(x.abil, attacks.AttackTagExtra, attacks.ICDTagVaresaCombatCycle, attacks.StrikeTypeBlunt, x.mult, at(0.7, []float64{3.5}))
		ai.PoiseDMG = x.poise
		ai.HitlagFactor = 0.01
		ai.HitlagHaltFrames = 0.03 * 60
		ai.CanBeDefenseHalted = true
		charges[i][0] = ai
		charges[i][1] = ai
		charges[i][1].Abil += " (Follow-Up Strike)"
		chargeAnims[i][0] = flat.AbilAnim(x.frames, x.hitmark, action.ChargeAttackState)
		chargeAnims[i][1] = flat.AbilAnim(x.frames, x.fast, action.ChargeAttackState)
		chargeAnims[i][1].Fn = quickAbilFunc(x.frames, x.cut)
	}
	c.Charge = func(flat.Params) flat.Anim {
		removed(action.ChargeAttackState)
		i, j := 0, 0
		if ns.HasBlessing() {
			i = 1
		}
		if c.StatusIsActive(follow) {
			j = 1
			c.DeleteStatus(follow)
		}
		a := chargeAnims[i][j]
		s.QueueAttack(&charges[i][j], a.CanQueue, a.CanQueue)
		return a
	}

	// what a1 adds to a plunge
	giveA1 := func() {
		if asc >= 1 {
			c.AddStatus(crash, 5*60, true)
		}
	}
	bonusA1 := func() float64 {
		if asc < 1 || !c.StatusIsActive(crash) {
			return 0
		}
		if cons >= 1 || ns.HasBlessing() {
			return 1.8 * st.atk
		}
		return 0.5 * st.atk
	}
	var look flat.Fn
	look = func(int) {
		// each time in gcsim, but only a plunge a good while after the skill or the last plunge asks for it
		if c.StatusIsActive(crash) || c.StatusIsActive(apex) {
			st.atk = c.TotalAtk()
		}
		c.QueueTask(look, 0, 0.1*60)
	}
	var onA1, onC2, onC4 flat.CB
	if asc >= 1 {
		onA1 = func(*flat.Hit) { c.DeleteStatus(crash) }
	}
	if cons >= 2 {
		onC2 = func(*flat.Hit) { c.AddEnergy(11.5) }
	}
	if cons >= 4 {
		onC4 = func(*flat.Hit) { c.DeleteStatus(c4) }
	}

	// plunge: after a charge, and low and high ones after a jump that Xianyun has made higher; each without the blessing and with it
	type landing struct {
		ai      flat.Info
		hitmark int
		anim    flat.Anim
	}
	plunge := func(abil string, mult, r float64, hitmark int, frames []int) landing {
		x := landing{hit(abil, attacks.AttackTagPlunge, attacks.ICDTagNone, attacks.StrikeTypeDefault, mult, at(1, []float64{r})), hitmark, flat.AbilAnim(frames, frames[action.ActionDash], action.PlungeAttackState)}
		x.ai.HitlagFactor = 0.1
		x.anim.OnRemoved = removed
		return x
	}
	// the walk after it depends on the blessing of that moment
	walks := func(x landing, frames []int, walk int) landing {
		x.anim.Fn = func(next action.Action) int {
			if next == action.ActionWalk && !ns.HasBlessing() {
				return walk
			}
			return frames[next]
		}
		return x
	}
	lvl := c.TalentAttack()
	const low, fieryLow, high, fieryHigh = "Low Plunge", "Fiery Passion Low Plunge", "High Plunge", "Fiery Passion High Plunge"
	afterCharge := [2]landing{
		plunge(high, highPlunge[lvl], highPlungeRadius, highPlungeHitmark, highPlungeFrames),
		plunge(fieryHigh, fieryHighPlunge[lvl], highPlungeRadius, fieryHighPlungeHitmark, fieryHighPlungeFrames),
	}
	fromHigh := [2]landing{
		walks(plunge(high, highPlunge[lvl], highPlungeRadius, xianyunHighPlungeHitmark, xianyunHighPlungeFrames), xianyunHighPlungeFrames, xianyunHighPlungeNonNSWalk),
		plunge(fieryHigh, fieryHighPlunge[lvl], highPlungeRadius, xianyunFieryHighPlungeHitmark, xianyunFieryHighPlungeFrames),
	}
	fromLow := [2]landing{
		walks(plunge(low, lowPlunge[lvl], lowPlungeRadius, xianyunLowPlungeHitmark, xianyunLowPlungeFrames), xianyunLowPlungeFrames, xianyunLowPlungeNonNSWalk),
		plunge(fieryLow, fieryLowPlunge[lvl], lowPlungeRadius, xianyunFieryLowPlungeHitmark, xianyunFieryLowPlungeFrames),
	}
	aiFall := hit("Plunge Collision", attacks.AttackTagPlunge, attacks.ICDTagNone, attacks.StrikeTypeDefault, collision[lvl], combat.NewCircleHitOnTarget(s.Player(), nil, 1))
	aiFall.ExtraTag = attacks.AttackTagNone
	aiFall.Durability = 0
	aiFall.HitlagFactor = 0.02
	spendAll := flat.Fn(func(int) { ns.Consume(ns.Points()) })
	fall := func(p flat.Params, kinds *[2]landing) flat.Anim {
		if p["collision"] > 0 {
			s.QueueAttack(&aiFall, collisionHitmark, collisionHitmark)
		}
		blessed := ns.HasBlessing()
		x := &kinds[0]
		if blessed {
			x = &kinds[1]
		}
		ai := x.ai
		ai.FlatDmg = bonusA1()
		if cons >= 4 && c.StatusIsActive(c4) {
			ai.FlatDmg += min(c.TotalAtk()*5, 20000)
		}
		st.leaves = blessed
		if blessed {
			c.QueueTask(spendAll, 0, 2)
		} else {
			c.QueueTask(gather, 0, x.hitmark)
		}
		if cons >= 2 || blessed {
			c.AddStatus(apex, apexDuration, true)
			if cons >= 6 {
				c.AddEnergy(30)
			}
		}
		s.QueueAttack(&ai, x.hitmark, x.hitmark, onA1, onC2, onC4)
		return x.anim
	}
	c.Flies = true
	errHigh := errors.New("high_plunge can only be used after charge or while airborne")
	c.HighPlunge = func(p flat.Params) flat.Anim {
		switch {
		case s.State() == action.ChargeAttackState:
			return fall(p, &afterCharge)
		case c.Lands():
			return fall(p, &fromHigh)
		}
		s.Fail(errHigh)
		return flat.Anim{}
	}
	errLow := errors.New("low_plunge can only be used while airborne")
	c.LowPlunge = func(p flat.Params) flat.Anim {
		if c.Lands() {
			return fall(p, &fromLow)
		}
		s.Fail(errLow)
		return flat.Anim{}
	}

	// skill
	rushAt := combat.NewBoxHit(s.Player(), s.Target(), nil, 0.1, 2)
	aiSkill := hit("Rush", attacks.AttackTagElementalArt, attacks.ICDTagVaresaCombatCycle, attacks.StrikeTypePierce, rush[c.TalentSkill()], rushAt)
	aiSkill.HitlagFactor = 0.01
	aiSkill.CanBeDefenseHalted = true
	aiFierySkill := aiSkill
	aiFierySkill.Abil = "Fiery Passion Rush"
	aiFierySkill.Mult = fieryRush[c.TalentSkill()]
	particle := func(*flat.Hit) {
		if st.particles {
			return
		}
		st.particles = true
		n := 2.0
		if s.Rand.Float64() < 0.5 {
			n = 3
		}
		s.QueueParticle(n, attributes.Electro, c.ParticleDelay)
	}
	some := flat.Fn(func(int) { ns.Generate(20) })
	c.Skill = func(flat.Params) flat.Anim {
		removed(action.SkillState)
		ai, hitmark, fr := &aiSkill, skillHitmark, skillFrames
		if ns.HasBlessing() {
			ai, hitmark, fr = &aiFierySkill, fierySkillHitmark, fierySkillFrames
		}
		cb := flat.CB(particle)
		if st.free {
			cb = nil
			st.free = false
		} else {
			st.particles = false
			c.SetCD(action.ActionSkill, 9*60)
		}
		s.QueueAttack(ai, hitmark, hitmark, cb)
		giveA1()
		c.QueueTask(some, 0, 5)
		c.AddStatus(follow, 5*60, true)
		c.DeleteStatus(apex)
		return flat.AbilAnim(fr, fr[action.ActionSwap], action.SkillState)
	}

	// burst
	wide := combat.NewCircleHit(s.Player(), s.Target(), info.Point{Y: 1}, 7.5)
	aiKick := hit("Flying Kick", attacks.AttackTagElementalBurst, attacks.ICDTagNone, attacks.StrikeTypeBlunt, kick[c.TalentBurst()], wide)
	aiKick.PoiseDMG = 100
	aiKick.HitlagFactor = 0.1
	aiFieryKick := aiKick
	aiFieryKick.Abil = "Fiery Passion Flying Kick"
	aiFieryKick.PoiseDMG = 150
	aiFieryKick.Mult = fieryKick[c.TalentBurst()]
	aiKablam := hit(kablamAbil, attacks.AttackTagPlunge, attacks.ICDTagVaresaCombatCycle, attacks.StrikeTypeBlunt, kablam[c.TalentBurst()], wide)
	aiKablam.PoiseDMG = 75
	aiKablam.HitlagFactor = 0.1
	fill := flat.Fn(func(int) {
		ns.Generate(ns.Max)
		gather(0)
	})
	blast := flat.Fn(func(i int) {
		ai := aiKablam
		ai.FlatDmg = flats.Get(i)
		s.QueueAttack(&ai, 0, 0, onA1)
		c.DeleteStatus(apex)
	})
	shortOver := func(next action.AnimationState) {
		removed(next)
		st.short = false
	}
	c.Burst = func(flat.Params) flat.Anim {
		if cons >= 4 && !ns.HasBlessing() && !c.StatusIsActive(apex) {
			c.AddStatus(c4, 15*60, true)
		}
		if c.StatusIsActive(apex) {
			if cons >= 1 {
				giveA1()
			}
			s.After(blast, flats.Put(bonusA1()), kablamHitmark)
			c.SpendEnergy(kablamCost)
			st.short = true
			a := flat.AbilAnim(volcanicFrames, volcanicFrames[action.ActionSwap], action.PlungeAttackState)
			a.OnRemoved = shortOver
			return a
		}
		c.QueueTask(fill, 0, 3)
		ai := &aiKick
		if ns.HasBlessing() {
			ai = &aiFieryKick
		}
		s.QueueAttack(ai, burstHitmark, burstHitmark)
		c.ConsumeEnergy(burstEnergyFrame)
		c.SetCD(action.ActionBurst, 18*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if asc >= 1 {
			c.QueueTask(look, 0, 0.1*60)
		}
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("varesa-a4"), Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				n := 0
				for _, x := range st.a4 {
					if x.id != 0 {
						n++
					}
				}
				return 0.35 * float64(n)
			}})
			over := flat.Fn(func(x int) {
				if y := &st.a4[x&1]; y.id == x>>1 {
					y.id = 0
				}
			})
			s.OnNightsoulBurst(func(*flat.Hit) {
				i := 0
				if st.a4[0].id != 0 && (st.a4[1].id == 0 || st.a4[1].at < st.a4[0].at) {
					i = 1
				}
				st.a4ID++
				st.a4[i].id, st.a4[i].at = st.a4ID, s.F
				c.QueueTask(over, st.a4ID<<1|i, 12*60)
			})
		}
		if cons >= 4 {
			c.AddAttackMod(s.Key("varesa-c4"), -1, false, func(h *flat.Hit) {
				if (h.AttackTag == attacks.AttackTagElementalBurst || h.Abil == kablamAbil) && (ns.HasBlessing() || c.StatusIsActive(apex)) {
					h.Stats[attributes.DmgP] += 1.0
				}
			})
		}
		if cons >= 6 {
			c.AddAttackMod(s.Key("varesa-c6"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst || h.AttackTag == attacks.AttackTagPlunge && h.Durability > 0 {
					h.Stats[attributes.CR] += 0.1
					h.Stats[attributes.CD] += 1.0
				}
			})
		}
	}
}
