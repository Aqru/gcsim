package lynette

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

func init() { flat.RegisterChar(keys.Lynette, newFlat, "7e3f42238765bb9a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	if cons >= 4 {
		c.SetNumCharges(action.ActionSkill, 2)
	}
	var (
		partICD = s.Key(particleICDKey)
		bladICD = s.Key(skillAlignedICDKey)
		burstK  = s.Key(burstKey)
		a4      = s.Key("lynette-a4")
		c6K     = s.Key("lynette-c6-infusion")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			switch {
			case a == action.ActionSkill && k == "hold":
			case a == action.ActionBurst && k == "vivid_travel" && v >= 0:
			default:
				flat.Refuse("lynette %v[%v=%v]", a, k, v)
			}
		}
	}
	physical := func(name string, tag attacks.AttackTag, mult float64, ap info.AttackPattern) flat.Info {
		return flat.Info{
			ActorIndex: c.Index,
			Abil:       name,
			AttackTag:  tag,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       mult,
			At:         s.Pattern(ap),
		}
	}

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
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n >= 1 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		for i, mult := range attack[n] {
			ai := physical(fmt.Sprintf("Normal %v", n), attacks.AttackTagNormal, mult[c.TalentAttack()], ap)
			ai.HitlagFactor = 0.01
			ai.HitlagHaltFrames = attackHitlagHaltFrame[n][i] * 60
			ai.CanBeDefenseHalted = attackDefHalt[n][i]
			normals[n] = append(normals[n], ai)
		}
	}
	hit := flat.Fn(func(x int) { s.QueueAttack(&normals[x>>1][x&1], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		marks := attackHitmarks[n]
		for i, f := range marks {
			c.QueueTask(hit, n<<1|i, f)
		}
		a := c.NormalAnim(attackFrames, marks[len(marks)-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	var charges []flat.Info
	for i, mult := range charge {
		charges = append(charges, physical(fmt.Sprintf("Charge %v", i), attacks.AttackTagExtra, mult[c.TalentAttack()],
			combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 0.8}, 2.2)))
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}

	// skill
	aiThrust := flat.Info{
		ActorIndex:         c.Index,
		Abil:               skillAbil,
		AttackTag:          attacks.AttackTagElementalArt,
		StrikeType:         attacks.StrikeTypeSpear,
		Element:            attributes.Anemo,
		Durability:         25,
		Mult:               skill[c.TalentSkill()],
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.5}, 1.8, 4.5)),
	}
	aiHeld := aiThrust
	aiHeld.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.5}, 1.8, 5))
	aiBlade := aiThrust
	aiBlade.Abil, aiBlade.Durability, aiBlade.Mult = "Surging Blade (lynette)", 0, skillAligned[c.TalentSkill()]
	aiBlade.At = s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -0.3}, 1.2, 4.5))
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, true)
			s.QueueParticle(particleCount, attributes.Anemo, c.ParticleDelay)
		}
	}
	var drain flat.Fn
	drain = func(n int) {
		if n == 4 {
			return
		}
		s.Drain(c.Index, 0.06*c.HP())
		c.QueueTask(drain, n+1, 60)
	}
	heal := func(*flat.Hit) {
		s.Heal(c.Index, c.Index, 0.25*c.MaxHP(), c.Stat(attributes.Heal))
		c.QueueTask(drain, 1, 60)
	}
	thrust := flat.Fn(func(held int) {
		ai, delay := &aiThrust, skillPressAlignedHitmark-skillPressHitmark
		if held != 0 {
			ai, delay = &aiHeld, skillHoldEndAlignedHitmark-skillHoldEndHitmark
		}
		s.QueueAttack(ai, 0, 0, particle, heal)
		if !c.StatusIsActive(bladICD) {
			c.AddStatus(bladICD, skillAlignedICD, true)
			s.QueueAttack(&aiBlade, delay, delay)
		}
	})
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	c6Buff := flat.StatMod{Key: s.Key("lynette-c6-buff"), Dur: 384, Hitlag: true, Stat: attributes.AnemoP, Val: 0.2}
	c6 := flat.Fn(func(int) {
		if cons >= 6 {
			c.AddInfusion(c6K, attributes.Anemo, 384, true, tags)
			c.AddStatMod(c6Buff)
		}
	})
	c.Skill = func(p flat.Params) flat.Anim {
		hold := min(p["hold"], 150)
		if hold <= 0 {
			c.QueueTask(thrust, 0, skillPressHitmark)
			c.QueueTask(c6, 0, skillPressC6Start)
			c.SetCDWithDelay(action.ActionSkill, skillCD, skillPressCDStart)
			return flat.AbilAnim(skillPressFrames, skillPressFrames[action.ActionSwap], action.SkillState)
		}
		hold += 34
		c.QueueTask(thrust, 1, hold+skillHoldEndHitmark)
		c.QueueTask(c6, 0, hold+skillHoldEndC6Start)
		c.SetCDWithDelay(action.ActionSkill, skillCD, hold+skillHoldEndCDStart)
		return flat.Anim{
			Fn:     func(next action.Action) int { return hold + skillHoldEndFrames[next] },
			Length: hold + skillHoldEndFrames[action.InvalidAction], CanQueue: hold + skillHoldEndFrames[action.ActionSwap], State: action.SkillState,
		}
	}

	// burst
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 1.8}, s.Player().Direction())
	aiShift := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Magic Trick: Astonishing Shift",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 4.5)),
	}
	aiCat := aiShift
	aiCat.Abil, aiCat.Mult = "Bogglecat Box", bogglecat[c.TalentBurst()]
	aiCat.At = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 6))
	aiShot := aiShift
	aiShot.Abil, aiShot.Mult = "Vivid Shot", vivid[c.TalentBurst()]
	aiShot.ICDTag, aiShot.StrikeType = attacks.ICDTagElementalBurstAnemo, attacks.StrikeTypePierce
	aiShot.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 1))
	if !s.Target().IsWithinArea(combat.NewCircleHitOnTarget(pos, nil, 15)) {
		flat.Refuse("lynette: the enemy is too far")
	}
	vividCount := 1
	if cons >= 2 {
		vividCount = 2
	}
	shot := flat.Fn(func(x int) {
		s.Rand.Intn(1) // which enemy
		ai := aiShot
		ai.Element = attributes.Element(x & 15)
		for range vividCount {
			s.QueueAttack(&ai, 0, x>>4)
		}
	})
	st := flat.Keep(s, &struct{ travel int }{})
	var box *flat.Decoy
	absorb := func(ele attributes.Element) {
		left := burstDuration - box.Ticks()
		for t := burstVividInterval; t <= left; t += burstVividInterval {
			s.After(shot, int(ele)|st.travel<<4, t)
		}
		if asc >= 4 {
			c.AddAttackMod(a4, left, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst {
					h.Stats[attributes.DmgP] += 0.15
				}
			})
		}
		box.Remove()
	}
	box = s.AddDecoy(flat.Decoy{
		Body: info.NewCircle(pos, 1, info.DefaultDirection(), 360),
		Hit: func(_ *flat.Hit, ele attributes.Element) {
			switch ele {
			case attributes.Cryo, attributes.Pyro, attributes.Hydro, attributes.Electro:
				absorb(ele)
			}
		},
	})
	around := s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 0.48))
	var look flat.Fn
	look = func(born int) {
		if !box.Alive() || box.Born() != born {
			return
		}
		if ele := s.Absorb(around, attributes.Cryo, attributes.Pyro, attributes.Hydro, attributes.Electro); ele != attributes.NoElement {
			absorb(ele)
			return
		}
		box.OnTick(look, born, 0.3*60)
	}
	end := flat.Fn(func(born int) {
		if box.Born() == born {
			box.Remove()
		}
	})
	spawn := flat.Fn(func(travel int) {
		c.AddStatus(burstK, burstDuration, false)
		s.QueueAttack(&aiShift, burstHitmark-burstSpawn, burstHitmark-burstSpawn)
		for t := burstFirstTick - burstSpawn; t <= burstDuration; t += burstTickInterval {
			s.QueueAttack(&aiCat, t, t)
		}
		st.travel = travel
		box.Put()
		box.OnTick(look, s.F, 0.3*60)
		box.OnTick(end, s.F, burstDuration)
	})
	a1 := flat.StatMod{Key: s.Key("lynette-a1"), Dur: 10 * 60, Hitlag: true, Stat: attributes.ATKP}
	kinds := map[attributes.Element]bool{}
	for _, x := range s.Ref.Player.Chars() {
		kinds[x.Base.Element] = true
	}
	a1.Val = 0.08 + float64(len(kinds)-1)*0.04
	c.Burst = func(p flat.Params) flat.Anim {
		travel, ok := p["vivid_travel"]
		if !ok {
			travel = 15
		}
		s.After(spawn, travel, burstSpawn)
		c.SetCD(action.ActionBurst, burstCD)
		if asc >= 1 {
			for _, x := range s.Chars {
				x.AddStatMod(a1)
			}
		}
		c.ConsumeEnergy(burstEnergyDelay)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}
	return nil
}
