package chongyun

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

func init() { flat.RegisterChar(keys.Chongyun, newFlat, "74554fbf6c01b4be") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 18
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		src   int
		snaps [2]attributes.Stats // of A4: of this field and of the one it has replaced
	}{src: -601})
	var (
		field   = s.PublicStatus(skillFieldKey)
		partICD = s.Key(particleICDKey)
		a4K     = s.Key("chongyun-a4")
		c2K     = s.Key("chongyun-c2")
		c4ICD   = s.Key(c4ICDKey)
		iceK    = s.Key("chongyun-ice-weapon")
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			flat.Refuse("chongyun %v[%v]", a, k)
		}
	}
	var c4 flat.CB
	if cons >= 4 {
		c4 = func(*flat.Hit) {
			if s.Active() == c.Index && s.AuraContains(attributes.Cryo) && !c.StatusIsActive(c4ICD) {
				c.AddStatus(c4ICD, 2*60, true)
				c.AddEnergy(1)
			}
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
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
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
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	aiC1 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Chongyun C1",
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       .5,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		m := attackHitmarks[n]
		s.QueueAttack(&normals[n], m, m, c4)
		if cons >= 1 && n == 3 {
			for i := range 3 {
				s.QueueAttack(&aiC1, m+i*5, m+i*5, c4)
			}
		}
		a := c.NormalAnim(attackFrames, m)
		c.AdvanceNormal()
		return a
	}

	// field
	dur := int(infuseDur[c.TalentSkill()] * 60)
	tags := uint64(1)<<attacks.AttackTagNormal | 1<<attacks.AttackTagExtra | 1<<attacks.AttackTagPlunge
	a1 := flat.StatMod{Key: s.Key("chongyun-field"), Dur: dur, Hitlag: true, Stat: attributes.AtkSpd, Fn: func() float64 {
		if s.StartsNormal() {
			return 0.08
		}
		return 0
	}}
	c2 := func(a action.Action) float64 {
		switch a {
		case action.ActionSkill, action.ActionBurst, action.ActionSpecialSkill:
			return -0.15
		}
		return 0
	}
	infuse := func() {
		x := s.ActiveChar()
		if cons >= 2 {
			x.AddCooldownMod(c2K, dur, true, c2)
		}
		switch x.Class {
		case info.WeaponClassClaymore, info.WeaponClassSpear, info.WeaponClassSword:
			x.AddInfusion(iceK, attributes.Cryo, dur, true, tags)
			if asc >= 1 {
				x.AddStatMod(a1)
			}
		}
	}

	// skill
	area := combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.5}, 8)
	aiSkill := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Spirit Blade: Chonghua's Layered Frost",
		AttackTag:        attacks.AttackTagElementalArt,
		ICDTag:           attacks.ICDTagElementalArt,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         150,
		Element:          attributes.Cryo,
		Durability:       50,
		Mult:             skill[c.TalentSkill()],
		HitlagFactor:     0.01,
		HitlagHaltFrames: 0.09 * 60,
		At:               s.Pattern(combat.NewCircleHitOnTarget(area.Shape.Pos(), nil, 2.5)),
	}
	aiA4 := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Spirit Blade: Chonghua's Layered Frost (A4)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   100,
		Element:    attributes.Cryo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(area.Shape.Pos(), nil, 3.5)),
	}
	if s.Target().IsWithinArea(area) {
		aiA4.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	}
	shred := func(*flat.Hit) { s.AddResistMod(a4K, 480, attributes.Cryo, -0.10) }
	a4 := flat.Fn(func(arg int) {
		if arg>>1 == st.src {
			s.QueueAttackWithSnap(&aiA4, &st.snaps[arg&1], c.Base.Level, 0, shred, c4)
		}
	})
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, 0.2*60, true)
			s.QueueParticle(4, attributes.Cryo, c.ParticleDelay)
		}
	}
	start := flat.Fn(func(int) { s.StatusAdd(field, 600) })
	inside := s.Player().IsWithinArea(area)
	tick := flat.Fn(func(src int) {
		if src == st.src && inside {
			infuse()
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		st.src = s.F
		if asc >= 4 && s.StatusDuration(field) > 0 {
			st.snaps[1] = st.snaps[0]
			s.After(a4, s.F<<1|1, skillHitmark+45)
		}
		s.QueueAttack(&aiSkill, 0, skillHitmark, particle, c4)
		c.QueueTask(start, 0, skillHitmark)
		for i := 0; i <= 600; i += 60 {
			s.After(tick, s.F, i+skillHitmark)
		}
		if asc >= 4 {
			ai := aiA4
			c.Snapshot(&ai, &st.snaps[0])
			s.After(a4, s.F<<1, 655)
		}
		c.SetCDWithDelay(action.ActionSkill, 900, 34)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := aiA4
	aiBurst.Abil, aiBurst.AttackTag = "Spirit Blade: Cloud-Parting Star", attacks.AttackTagElementalBurst
	aiBurst.Mult = burst[c.TalentBurst()]
	aiBurst.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.5))
	c.Burst = func(flat.Params) flat.Anim {
		for _, m := range burstHitmarks {
			s.QueueAttack(&aiBurst, m, m, c4)
		}
		if cons >= 6 {
			s.QueueAttack(&aiBurst, burstHitmarkC6, burstHitmarkC6, c4)
		}
		c.SetCD(action.ActionBurst, 720)
		c.ConsumeEnergy(6)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionDash], action.BurstState)
	}

	return func() {
		s.OnSwap(func(int, int) {
			if s.StatusDuration(field) != 0 {
				infuse()
			}
		})
		if cons >= 6 && s.ToDeath() {
			c.AddAttackMod(s.Key("chongyun-c6"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalBurst && s.EnemyHPRatio() < c.HPRatio() {
					h.Stats[attributes.DmgP] += 0.15
				}
			})
		}
	}
}
