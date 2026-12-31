package diluc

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

func init() { flat.RegisterChar(keys.Diluc, newFlat, "3e2280197470fc8f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 15
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		step, saved, c2, c6 int
		starting            bool // an attack: what StartingState of gcsim is for
	}{})
	var (
		window  = s.Key(eWindowKey)
		partICD = s.Key(particleICDKey)
		dawn    = s.Key(burstBuffKey)
		c2ICD   = s.Key(c2ICDKey)
		c2Speed = s.Key(c2BuffKey + "-speed")
		c2      = s.Key(c2BuffKey)
		c4      = s.Key(c4BuffKey)
		c6Dmg   = s.Key("diluc-c6-dmg")
		c6Speed = s.Key("diluc-c6-speed")
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("diluc %v with parameters", a)
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(window) }
	// from A4 on it is the buff that lasts: gcsim keeps both under one key
	burning := func() bool {
		if asc >= 4 {
			return c.StatModIsActive(dawn)
		}
		return c.StatusIsActive(dawn)
	}
	c.Infuse = func(ai *flat.Info) {
		if !burning() {
			return
		}
		switch ai.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			ai.Element = attributes.Pyro
		}
	}

	// the plunge under the burst of Xianyun
	level := c.TalentAttack()
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[level]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[level]},
		Touch:   collision[level],
		TouchAt: collisionHitmark,
	})

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 1 || n == 3 {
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
	c.Attack = func(flat.Params) flat.Anim {
		if cons >= 6 && s.State() == action.SkillState {
			c.NormalCounter = st.saved
		}
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		st.starting = true
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		st.starting = false
		c.AdvanceNormal()
		st.saved = c.NormalCounter
		return a
	}

	// skill
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 0.3*60, true)
		count := 1.0
		if s.Rand.Float64() < 0.33 {
			count = 2
		}
		s.QueueParticle(count, attributes.Pyro, c.ParticleDelay)
	}
	var skills [3]flat.Info
	for i := range skills {
		off, box := info.Point{Y: skillOffsets[i]}, skillHitboxes[i]
		var ap info.AttackPattern
		if i == 1 {
			ap = combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], skillFanAngles[i])
		} else {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		skills[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Searing Onslaught %v", i),
			AttackTag:          attacks.AttackTagElementalArt,
			StrikeType:         attacks.StrikeTypeBlunt,
			PoiseDMG:           120,
			Element:            attributes.Pyro,
			Durability:         25,
			Mult:               skill[i][c.TalentSkill()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   skillHitlagStages[i] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		}
	}
	onC4 := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt {
			h.Stats[attributes.DmgP] += 0.4
		}
	}
	giveC4 := flat.Fn(func(int) { c.AddAttackMod(c4, 120, true, onC4) })
	onC6 := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal && st.c6 <= 1 {
			st.c6++
			h.Stats[attributes.DmgP] += 0.3
		}
	}
	speed := func() float64 {
		if !st.starting || st.c6 > 1 {
			return 0
		}
		return 0.3
	}
	c.Skill = func(flat.Params) flat.Anim {
		if !c.StatusIsActive(window) {
			st.step = 0
		}
		if cons >= 6 {
			st.c6 = 0
			c.AddAttackMod(c6Dmg, 360, true, onC6)
			c.AddStatMod(flat.StatMod{Key: c6Speed, Dur: 360, Hitlag: true, Stat: attributes.AtkSpd, Fn: speed})
		}
		i := st.step
		m := skillHitmarks[i]
		s.QueueAttack(&skills[i], m, m, particle)
		if cons >= 4 {
			s.After(giveC4, 0, m+120)
		}
		c.AddStatus(window, 4*60, true)
		st.step++
		switch st.step {
		case 1:
			c.SetCD(action.ActionSkill, 10*60)
		case 3:
			c.DeleteStatus(window)
			st.step = 0
		}
		return flat.AbilAnim(skillFrames[i], skillFrames[i][action.ActionDash], action.SkillState)
	}

	// burst
	aiStrike := flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Dawn (Strike)",
		AttackTag:          attacks.AttackTagElementalBurst,
		ICDTag:             attacks.ICDTagElementalBurst,
		ICDGroup:           attacks.ICDGroupDiluc,
		StrikeType:         attacks.StrikeTypeBlunt,
		PoiseDMG:           100,
		Element:            attributes.Pyro,
		Durability:         50,
		Mult:               burstInitial[c.TalentBurst()],
		HitlagFactor:       0.01,
		HitlagHaltFrames:   0.09 * 60,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1}, 16, 6)),
	}
	pos, dir := s.Player().Pos(), s.Player().Direction()
	var ticks [8]flat.Info
	for i := range ticks {
		ticks[i] = aiStrike
		ai := &ticks[i]
		ai.StrikeType = attacks.StrikeTypeDefault
		ai.Abil = "Dawn (Tick)"
		ai.Mult = burstDOT[c.TalentBurst()]
		ai.HitlagHaltFrames = 0
		ai.CanBeDefenseHalted = false
		ai.At = s.Pattern(combat.NewBoxHit(s.Player(), info.CalcOffsetPoint(pos, info.Point{Y: 1 + 2.8*float64(i)}, dir), info.Point{Y: -5}, 16, 8))
	}
	aiEnd := ticks[0]
	aiEnd.Abil = "Dawn (Explode)"
	aiEnd.Mult = burstExplode[c.TalentBurst()]
	aiEnd.At = s.Pattern(combat.NewBoxHit(s.Player(), info.CalcOffsetPoint(pos, info.Point{Y: 1 + 14*1.7}, dir), info.Point{Y: -6}, 16, 10))
	phoenix := flat.Fn(func(int) {
		s.QueueAttack(&aiStrike, 0, 1)
		for i := range ticks {
			s.QueueAttack(&ticks[i], 0, (i+1)*12)
		}
		s.QueueAttack(&aiEnd, 0, 1.7*60)
	})
	dur := 480
	if asc >= 4 {
		dur += 240
	}
	c.Burst = func(flat.Params) flat.Anim {
		if asc >= 4 {
			c.AddStatMod(flat.StatMod{Key: dawn, Dur: dur, Hitlag: true, Stat: attributes.PyroP, Val: 0.2})
		} else {
			c.AddStatus(dawn, dur, true)
		}
		s.After(phoenix, 0, burstHitmark)
		c.ConsumeEnergy(21)
		c.SetCDWithDelay(action.ActionBurst, 720, 14)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		if cons >= 1 && s.ToDeath() {
			c.AddAttackMod(s.Key("diluc-c1"), -1, false, func(h *flat.Hit) {
				if s.EnemyHPRatio() > 0.5 {
					h.Stats[attributes.DmgP] += 0.15
				}
			})
		}
		if cons >= 2 {
			s.OnPlayerHit(func() {
				if s.Active() != c.Index || c.StatusIsActive(c2ICD) {
					return
				}
				if !c.StatModIsActive(c2) {
					st.c2 = 0
				}
				st.c2 = min(st.c2+1, 3)
				c.AddStatMod(flat.StatMod{Key: c2, Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.1 * float64(st.c2)})
				c.AddStatMod(flat.StatMod{Key: c2Speed, Dur: 600, Hitlag: true, Stat: attributes.AtkSpd, Val: 0.05 * float64(st.c2)})
			})
		}
	}
}
