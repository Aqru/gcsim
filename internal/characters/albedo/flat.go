package albedo

import (
	"fmt"

	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/construct"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.Albedo, newFlat, "112562074bbfff12") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 40
	c.NormalHits = normalHitNum
	c.N0Xingqiu = 9
	hexerei := c.Switch("hexerei")
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		active           int // the elevator stands
		last             int // frame it was built in
		stacks, blossoms int
		bloom, tick      attributes.Stats
	}{})
	var (
		skillICD = s.Key(skillICDKey)
		partICD  = s.Key(particleICDKey)
		c2K      = s.Key(c2key)
		c4K      = s.Key("albedo-c4")
		a4Mod    = flat.StatMod{Key: s.Key("albedo-a4"), Dur: 600, Hitlag: true, Stat: attributes.EM, Val: 125}
		c1Mod    = flat.StatMod{Key: s.Key("albedo-c1"), Dur: 20 * 60, Hitlag: true, Stat: attributes.DEFP, Val: 0.5}
		c6Mod    = flat.StatMod{Key: s.Key("albedo-c6"), Dur: 60, Stat: attributes.DmgP, Val: 0.17}
	)
	c.Check = func(a action.Action, p flat.Params) {
		if len(p) > 0 {
			flat.Refuse("albedo %v%v", a, p)
		}
	}
	c.Fields = map[string]func() int{
		"elevator": func() int { return st.active },
		"c2stacks": func() int { return st.stacks },
	}

	// attack
	var normals [normalHitNum]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTargetFanAngle(s.Player(), off, box[0], attackFanAngles[n])
		if n == 2 || n == 3 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		normals[n] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Normal %v", n),
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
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
		n := c.NormalCounter
		s.QueueAttack(&normals[n], attackHitmarks[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}
	var charges [2]flat.Info
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Charge %v", i),
			AttackTag:  attacks.AttackTagExtra,
			ICDTag:     attacks.ICDTagNormalAttack,
			StrikeType: attacks.StrikeTypeSlash,
			Element:    attributes.Physical,
			Durability: 25,
			Mult:       charge[i][c.TalentAttack()],
			At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), info.Point{Y: 0.3}, 2.2, 270)),
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}
	// the plunge under the burst of Xianyun
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionDash], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionDash], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// skill
	pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: 3}, s.Player().Direction())
	site := s.NewSite(pos, s.Player().Direction())
	area := combat.NewCircleHitOnTarget(pos, nil, 10)
	enemyIn, playerIn := s.Target().IsWithinArea(area), s.Player().IsWithinArea(area)
	driftIn := false // a moondrift is in the area
	for _, at := range s.MoondriftPos() {
		driftIn = driftIn || area.Shape.PointInShape(at)
	}
	aiSkill := flat.Info{
		ActorIndex: c.Index,
		Abil:       skillAbilInitial,
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   50,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       skill[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 5)),
	}
	aiTick := aiSkill
	aiTick.Abil = skillAbilTick
	aiTick.ICDTag = attacks.ICDTagElementalArt
	aiTick.Mult = skillTick[c.TalentSkill()]
	aiTick.UseDef = true
	aiTick.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 3.4))
	c4Buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagPlunge {
			h.Stats[attributes.DmgP] += 0.3
		}
	}
	var c4, c6 flat.Fn
	c4 = func(src int) {
		if st.last != src || st.active == 0 {
			return
		}
		if playerIn {
			s.ActiveChar().AddAttackMod(c4K, 60, true, c4Buff)
		}
		s.After(c4, src, 18)
	}
	c6 = func(src int) {
		if st.last != src || st.active == 0 {
			return
		}
		if playerIn && (s.ShieldOf(shield.Crystallize) != nil || driftIn && s.Moondrifts() > 0) {
			s.ActiveChar().AddStatMod(c6Mod)
		}
		s.After(c6, src, 18)
	}
	gone := flat.Fn(func(int) { st.active = 0 })
	build := flat.Fn(func(int) {
		s.Build(flat.Construct{Type: construct.GeoConstructAlbedoSkill, Key: s.F, Expiry: s.F + 1800, At: site, Over: gone}, true)
		st.last, st.active = s.F, 1
		c.DeleteStatus(skillICD)
		if cons >= 4 {
			s.After(c4, s.F, 18)
		}
		if cons >= 6 {
			s.After(c6, s.F, 18)
		}
	})
	c.Skill = func(flat.Params) flat.Anim {
		if cons >= 1 && hexerei {
			c.AddStatMod(c1Mod)
		}
		c.Snapshot(&aiSkill, &st.bloom)
		s.QueueAttackWithSnap(&aiSkill, &st.bloom, c.Base.Level, skillHitmark)
		c.Snapshot(&aiTick, &st.tick)
		s.After(build, 0, skillHitmark)
		c.SetCDWithDelay(action.ActionSkill, 240, 23)
		return flat.AbilAnim(skillFrames, skillHitmark, action.SkillState)
	}
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 60, false)
		if s.Rand.Float64() < 0.67 {
			s.QueueParticle(1, attributes.Geo, c.ParticleDelay)
		}
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Rite of Progeniture: Tectonic Tide",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   100,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       burst[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 8, 120)),
	}
	const maxBlossoms = 7
	aiBloom := aiBurst
	aiBloom.Abil = "Rite of Progeniture: Tectonic Tide (Blossom)"
	aiBloom.PoiseDMG = 30
	aiBloom.Mult = burstPerBloom[c.TalentBurst()]
	aimed := s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 3))
	var spread [4][maxBlossoms]*flat.Pattern // of the last bursts, whose blossoms may still be on their way
	for i := range spread {
		for j := range spread[i] {
			spread[i][j] = s.Pattern(combat.NewCircleHitOnTarget(pos, nil, 3))
		}
	}
	blossoms := flat.Fn(func(stacks int) {
		if asc >= 4 {
			for _, x := range s.Chars {
				x.AddStatMod(a4Mod)
			}
		}
		if st.active == 0 {
			return
		}
		ai := aiBloom
		ai.FlatDmg = c.TotalDef() * float64(stacks) * 0.3
		aims := &spread[st.blossoms%len(spread)]
		st.blossoms++
		first := 0
		if enemyIn {
			s.Rand.Intn(1) // the order of the enemies
			first = 1
		}
		for i := range maxBlossoms {
			ai.At = aimed
			if i >= first {
				ai.At = aims[i]
				s.MovePattern(ai.At, info.CalcRandomPointFromCenter(pos, 0.5, 9.5, s.Rand))
			}
			s.QueueAttackWithSnap(&ai, &st.bloom, c.Base.Level, fatalBlossomHitmark+i*5)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		ai, stacks := aiBurst, 0
		if cons >= 2 && c.StatusIsActive(c2K) {
			stacks = st.stacks
			st.stacks = 0
			ai.FlatDmg = c.TotalDef() * float64(stacks) * 0.3
		}
		s.QueueAttack(&ai, burstHitmark, burstHitmark)
		s.After(blossoms, stacks, burstHitmark)
		c.SetCDWithDelay(action.ActionBurst, 720, 74)
		c.ConsumeEnergy(77)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		s.OnEnemyDamage(func(h *flat.Hit) {
			if st.active == 0 || c.StatusIsActive(skillICD) || h.Abil == skillAbilInitial || h.Dmg == 0 || !enemyIn {
				return
			}
			c.AddStatus(skillICD, 120, false)
			s.QueueAttackWithSnap(&aiTick, &st.tick, c.Base.Level, 1, particle)
			if cons >= 1 {
				c.AddEnergy(1.2)
			}
			if cons >= 2 {
				if !c.StatusIsActive(c2K) {
					st.stacks = 0
				}
				c.AddStatus(c2K, 1800, true)
				st.stacks = min(st.stacks+1, 4)
			}
		})
		if asc >= 1 && s.ToDeath() {
			c.AddAttackMod(s.Key("albedo-a1"), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt && h.Abil != skillAbilInitial && s.EnemyHPRatio() < .5 {
					h.Stats[attributes.DmgP] += 0.25
				}
			})
		}
	}
}
