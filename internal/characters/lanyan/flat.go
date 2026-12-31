package lanyan

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LanYan, newFlat, "3bf21b23d24533e5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 60
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		balled   bool
		absorbed attributes.Element
	}{})
	leap := s.Key(leapBackStatus)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("lanyan %v[%v=%v]", a, k, v)
			}
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(leap) }

	// rings
	type ringHit struct{ anemo, mix flat.Info }
	mixed := []attributes.Element{attributes.Pyro, attributes.Hydro, attributes.Electro, attributes.Cryo}
	var rings [2]map[attributes.Element]*ringHit // C1 has the second
	for i, name := range []string{"Feathermoon Ring", "Feathermoon Ring (C1)"} {
		x := ringHit{anemo: flat.Info{
			ActorIndex:         c.Index,
			Abil:               name,
			AttackTag:          attacks.AttackTagElementalArt,
			ICDTag:             attacks.ICDTagLanyanRingAttack,
			ICDGroup:           attacks.ICDGroupLanyanRingAttack,
			StrikeType:         attacks.StrikeTypeDefault,
			Element:            attributes.Anemo,
			Durability:         25,
			Mult:               ring[c.TalentSkill()],
			HitlagFactor:       0.01,
			CanBeDefenseHalted: true,
		}}
		rings[i] = map[attributes.Element]*ringHit{attributes.Anemo: &x}
		for _, ele := range mixed {
			y := x
			y.mix = y.anemo
			y.mix.Abil = fmt.Sprintf("%v (%v)", name, ele.String())
			y.mix.ICDTag, y.mix.ICDGroup = attacks.ICDTagLanyanRingAttackMix, attacks.ICDGroupLanyanRingAttackMix
			y.mix.Element = ele
			y.mix.Mult *= 0.5
			rings[i][ele] = &y
		}
	}
	particle := func(*flat.Hit) {
		if !st.balled {
			st.balled = true
			s.QueueParticle(3, attributes.Anemo, c.ParticleDelay)
		}
	}
	throw := func(x *ringHit, marks []int) {
		dmg := 0.0
		if asc >= 4 {
			dmg = c.Stat(attributes.EM) * 3.09
		}
		for _, m := range marks {
			ai := x.anemo
			ai.FlatDmg = dmg
			s.QueueAttack(&ai, m, m, particle)
			if st.absorbed != attributes.Anemo {
				ai = x.mix
				ai.FlatDmg = dmg
				s.QueueAttack(&ai, m, m, particle)
			}
		}
	}
	throwAll := func() flat.Anim {
		c.DeleteStatus(leap)
		throw(rings[0][st.absorbed], ringHitmarks)
		if cons >= 1 && st.absorbed != attributes.Anemo {
			throw(rings[1][st.absorbed], c1Hitmarks)
		}
		return flat.AbilAnim(ringsFrames, ringsFrames[action.ActionAttack], action.SkillState)
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		switch {
		case len(box) == 2:
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		case attackFanAngles[n] > 0:
			ap = combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		}
		for i, mult := range attack[n] {
			ai := flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeDefault,
				Element:            attributes.Anemo,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 s.Pattern(ap),
			}
			if ai.HitlagHaltFrames > 0 {
				ai.HitlagFactor = 0.01
			}
			normals[n] = append(normals[n], ai)
		}
	}
	c.Attack = func(flat.Params) flat.Anim {
		if c.StatusIsActive(leap) {
			return throwAll()
		}
		n := c.NormalCounter
		for i, m := range attackHitmarks[n] {
			s.QueueAttack(&normals[n][i], m, m)
		}
		a := c.NormalAnim(attackFrames, attackCQA[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Charged Attack",
		AttackTag:    attacks.AttackTagExtra,
		ICDTag:       attacks.ICDTagExtraAttack,
		StrikeType:   attacks.StrikeTypeDefault,
		Element:      attributes.Anemo,
		Durability:   25,
		Mult:         charge[c.TalentAttack()],
		IsDeployable: true,
		At:           s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 2.5)),
	}
	c.Charge = func(flat.Params) flat.Anim {
		for _, m := range chargeHitmarks {
			s.QueueAttack(&aiCharge, m, m)
		}
		return flat.AbilAnim(chargeFrames, chargeFrames[action.ActionAttack], action.ChargeAttackState)
	}

	// shield
	shieldHP := func() float64 { return shieldAmt[c.TalentSkill()]*c.TotalAtk() + shieldFlat[c.TalentSkill()] }
	guard := func(ele attributes.Element) {
		s.AddShield(flat.Shield{Type: shield.LanyanShield, Owner: c.Index, Target: -1, Ele: ele, HP: shieldHP(), Expires: s.F + 12.5*60})
	}
	hitGuard := flat.Fn(func(int) { guard(st.absorbed) })
	missGuard := flat.Fn(func(int) {
		if s.ShieldOf(shield.LanyanShield) == nil {
			guard(attributes.Anemo)
		}
	})

	// skill
	aiDetect := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Swallow-Wisp Pinion Dance: Detect",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Physical,
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 0.1, 5)),
	}
	around := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 4.0))
	over := flat.Fn(func(int) {}) // the end of the status makes the skill shorter: a task to look at it then
	leapBack := func(*flat.Hit) {
		c.AddStatus(leap, leapBackDuration, true)
		c.QueueTask(over, 0, leapBackDuration+1)
		st.absorbed = attributes.Anemo
		if asc >= 1 {
			if ele := s.Absorb(around, mixed...); ele != attributes.NoElement {
				st.absorbed = ele
			}
		}
		s.After(hitGuard, 0, hitGenerateShield)
	}
	c.Skill = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(leap) {
			return throwAll()
		}
		hold := min(max(p["hold"], 0), 610)
		st.balled = false
		st.absorbed = attributes.Anemo
		c.DeleteStatus(leap)
		s.QueueAttack(&aiDetect, detectHitmark+hold, detectHitmark+hold, leapBack)
		s.After(missGuard, 0, detectHitmark+hold+missGenerateShield)
		c.SetCDWithDelay(action.ActionSkill, 16*60, 4+hold)
		return flat.Anim{
			Fn: func(next action.Action) int {
				if c.StatusIsActive(leap) {
					return skillHitFrames[next] + hold
				}
				return skillMissFrames[next] + hold
			},
			Length: skillHitFrames[action.InvalidAction] + hold, CanQueue: detectHitmark + hold, State: action.SkillState,
		}
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lustrous Moonrise",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 50,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 6.0)),
	}
	c4 := flat.StatMod{Key: s.Key("lanyan-c4"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 60}
	c.Burst = func(flat.Params) flat.Anim {
		ai := aiBurst
		if asc >= 4 {
			ai.FlatDmg = c.Stat(attributes.EM) * 7.74
		}
		for _, m := range burstHitmarks {
			s.QueueAttack(&ai, m, m)
		}
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(4)
		if cons >= 4 {
			for _, x := range s.Chars {
				x.AddStatMod(c4)
			}
		}
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	c2ICD := s.Key(c2Icd)
	return func() {
		if cons >= 2 {
			s.OnEnemyHit(func(h *flat.Hit) {
				if h.AttackTag != attacks.AttackTagNormal || h.ActorIndex != s.Active() || c.StatusIsActive(c2ICD) {
					return
				}
				old := s.ShieldOf(shield.LanyanShield)
				if old == nil {
					return
				}
				c.AddStatus(c2ICD, 2*60, true)
				x := *old
				full := shieldHP()
				x.HP = min(full*0.4+x.HP, full)
				s.AddShield(x)
			})
		}
		if cons >= 6 {
			c.SetNumCharges(action.ActionSkill, 2)
		}
	}
}
