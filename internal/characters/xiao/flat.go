package xiao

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

func init() { flat.RegisterChar(keys.Xiao, newFlat, "0d521c59258dbe70") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 70
	c.NormalHits = normalHitNum
	cons, asc := c.Cons, c.Base.Ascension
	c.SetNumCharges(action.ActionSkill, 2)
	if cons >= 1 {
		c.SetNumCharges(action.ActionSkill, 3)
	}
	type drain struct {
		seq        int32
		start, icd int
		waits      bool
	}
	st := flat.Keep(s, &struct {
		start  int
		jumped bool // high, by the burst
		stacks int
		drains [16]drain // of the last bursts
		casts  int
	}{})
	var (
		q  = s.Key(burstBuffKey)
		a1 = s.Key(a1Key)
		a4 = s.Key(a4BuffKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if k != "collision" || a != action.ActionLowPlunge && a != action.ActionHighPlunge {
				flat.Refuse("xiao %v[%v=%v]", a, k, v)
			}
		}
	}
	bonus := burstBonus[c.TalentBurst()]
	c.InSnapshot = func(ai *flat.Info, stats *attributes.Stats) {
		if !c.StatusIsActive(q) {
			return
		}
		switch ai.AttackTag {
		case attacks.AttackTagNormal:
			if ai.Abil == "Normal 0" {
				ai.HitlagHaltFrames = 0.01 * 60
			}
		case attacks.AttackTagExtra:
			ai.ICDTag = attacks.ICDTagNormalAttack
			ai.HitlagHaltFrames = 0.04 * 60
		case attacks.AttackTagPlunge:
		default:
			return
		}
		ai.Element = attributes.Anemo
		stats[attributes.DmgP] += bonus
	}

	// attack
	var normals [2][normalHitNum][]flat.Info // the burst makes them wider
	for b := range normals {
		for n := range attack {
			for i, mult := range attack[n] {
				off, box := info.Point{X: attackOffsets[n][i][0], Y: attackOffsets[n][i][1]}, attackHitboxes[b][n][i]
				ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n][i])
				if len(box) > 1 {
					ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
				}
				normals[b][n] = append(normals[b][n], flat.Info{
					ActorIndex:         c.Index,
					Abil:               fmt.Sprintf("Normal %v", n),
					AttackTag:          attacks.AttackTagNormal,
					ICDTag:             attacks.ICDTagNormalAttack,
					StrikeType:         attackStrikeTypes[n][i],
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
	}
	hit := flat.Fn(func(arg int) { s.QueueAttack(&normals[arg&1][arg>>1&7][arg>>4], 0, 0) })
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		b := 0
		if c.StatusIsActive(q) {
			b = 1
		}
		for i, m := range attackHitmarks[n] {
			c.QueueTask(hit, i<<4|n<<1|b, m)
		}
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}

	// charge
	aiCharge := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.02 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 3, 200)),
	}
	aiWide := aiCharge
	aiWide.At = s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 3.2, 200))
	c.Charge = func(flat.Params) flat.Anim {
		ai := &aiCharge
		if c.StatusIsActive(q) {
			ai = &aiWide
		}
		s.QueueAttack(ai, chargeHitmark, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}

	// skill
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lemniscatic Wind Cycling",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		ICDGroup:   attacks.ICDGroupXiaoDash,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 0.8)),
	}
	particle := func(*flat.Hit) { s.QueueParticle(3, attributes.Anemo, c.ParticleDelay) }
	dash := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt {
			h.Stats[attributes.DmgP] += float64(st.stacks) * 0.15
		}
	}
	stack := flat.Fn(func(int) {
		if !c.AttackModIsActive(a4) {
			st.stacks = 0
		}
		st.stacks = min(st.stacks+1, 3)
		c.AddAttackMod(a4, 420, true, dash)
	})
	c.Skill = func(flat.Params) flat.Anim {
		var cb flat.CB
		if !c.StatusIsActive(q) {
			cb = particle
		}
		s.QueueAttack(&aiSkill, 0, skillHitmark, cb)
		if asc >= 4 {
			s.After(stack, 0, 15)
		}
		// c6 needs a plunge that hits two enemies
		c.SetCD(action.ActionSkill, 600)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionSkill], action.SkillState)
	}

	// burst
	dmg := flat.StatMod{Key: a1, Dur: 900 + burstStart, Hitlag: true, Stat: attributes.DmgP, Fn: func() float64 {
		return float64(min(1+(s.F-st.start)/180, 5)) * 0.05
	}}
	// gcsim asks every frame of the 15 s whether to drain, here a drain queues the next one
	var bleed flat.Fn
	next := func(i, f int) {
		if d := &st.drains[i]; f < d.start+900+burstStart {
			d.waits = true
			s.AfterAs(d.seq, bleed, i, f-s.F)
		}
	}
	bleed = func(i int) {
		st.drains[i].waits = false
		if c.StatusIsActive(q) {
			st.drains[i].icd = s.F + 60
			s.Drain(c.Index, burstDrain[c.TalentBurst()]*c.HP())
			next(i, s.F+60)
		}
	}
	c.Burst = func(flat.Params) flat.Anim {
		c.AddStatus(q, 900+burstStart, true)
		st.start = s.F
		if asc >= 1 {
			c.AddStatMod(dmg)
		}
		for i := range st.drains[:min(st.casts, len(st.drains))] { // a burst that was cut short drains again
			if d := &st.drains[i]; !d.waits {
				next(i, max(d.icd, d.start+burstStart+60, s.F+1))
			}
		}
		i := st.casts % len(st.drains)
		st.casts++
		st.drains[i] = drain{seq: s.Seq(), start: s.F}
		next(i, s.F+burstStart+60)
		c.SetCDWithDelay(action.ActionBurst, 18*60, 29)
		c.ConsumeEnergy(36)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	// jump
	jump := c.Jump
	removed := func(next action.AnimationState) {
		if next != action.JumpState {
			st.jumped = false
		}
	}
	c.Jump = func(p flat.Params) flat.Anim {
		st.jumped = c.StatusIsActive(q) && !c.Lifted()
		if !st.jumped {
			return jump(p)
		}
		a := flat.AbilAnim(burstJumpFrames, burstJumpFrames[action.ActionLowPlunge], action.JumpState)
		a.OnRemoved = removed
		return a
	}

	// plunge
	level := c.TalentAttack()
	low, high := c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFramesXY, Hitmark: lowPlungeHitmarkXY, CanQueue: lowPlungeFramesXY[action.ActionSkill], Radius: 3, Poise: 100, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFramesXY, Hitmark: highPlungeHitmarkXY, CanQueue: highPlungeFramesXY[action.ActionAttack], Radius: 5, Poise: 150, Mult: highPlunge[level]},
		Touch:   plunge[level],
		TouchAt: collisionHitmarkXY,
		AtFeet:  true,
	})
	aiFall := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Plunge Collision",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeSlash,
		Element:    attributes.Physical,
		Mult:       plunge[level],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 1)),
	}
	errState := errors.New("only plunge after using jump")
	burstPlunge := func(name string, mult, r, poise float64, fr []int, canQueue int, usual func(flat.Params) flat.Anim) func(flat.Params) flat.Anim {
		ai := aiFall
		ai.Abil, ai.StrikeType, ai.PoiseDMG, ai.Durability, ai.Mult = name, attacks.StrikeTypeBlunt, poise, 25, mult
		ai.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, r))
		return func(p flat.Params) flat.Anim {
			if s.State() != action.JumpState {
				s.Fail(errState)
				return flat.Anim{}
			}
			if !st.jumped {
				return usual(p)
			}
			if p["collision"] > 0 {
				s.QueueAttack(&aiFall, collisionHitmarkX, collisionHitmarkX)
			}
			s.QueueAttack(&ai, highPlungeHitmarkX, highPlungeHitmarkX) // of the low one too in gcsim
			return flat.AbilAnim(fr, canQueue, action.PlungeAttackState)
		}
	}
	c.LowPlunge = burstPlunge("Low Plunge", lowPlunge[level], 4, 150, lowPlungeFramesX, lowPlungeFramesX[action.ActionSkill], low)
	c.HighPlunge = burstPlunge("High Plunge", highPlunge[level], 6, 225, highPlungeFramesX, highPlungeFramesX[action.ActionAttack], high)

	return func() {
		s.OnSwap(func(int, int) {
			c.DeleteStatus(q)
			c.DeleteStatMod(a1)
		})
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key("xiao-c2"), Dur: -1, Stat: attributes.ER, Fn: func() float64 {
				if s.Active() != c.Index {
					return 0.25
				}
				return 0
			}})
		}
		if cons >= 4 {
			c.AddStatMod(flat.StatMod{Key: s.Key("xiao-c4"), Dur: -1, Stat: attributes.DEFP, Fn: func() float64 {
				if c.HPRatio() <= 0.5 {
					return 1
				}
				return 0
			}})
		}
	}
}
