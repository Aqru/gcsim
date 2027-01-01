package emilie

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

func init() { flat.RegisterChar(keys.Emilie, newFlat, "910ca0e22261795e") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 50
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 15, 6
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		travel, src, place int // the case, and which of the two places it stands at
		level, scent       int
		before             int // the level before the burst
		mark, turn         int
		c6                 int
	}{})
	var (
		caseK   = s.Key(lumidouceStatus)
		scentCD = s.Key(lumidouceScentCDKey)
		resetK  = s.Key(lumidouceScentResetKey)
		arkheCD = s.Key(lumidouceArkheCD)
		partICD = s.Key(particleICDKey)
		markK   = s.Key(burstMarkKey)
		c1ICD   = s.Key(c1ScentICDKey)
		c2K     = s.Key(c2ModKey)
		c6K     = s.Key(c6ModKey)
		c6Wait  = s.Key(c6ICDKey)
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k, v := range p {
			if a != action.ActionSkill && a != action.ActionBurst || k != "travel" || v < 0 {
				flat.Refuse("emilie %v[%v=%v]", a, k, v)
			}
		}
	}
	particle := func(*flat.Hit) {
		if !c.StatusIsActive(partICD) {
			c.AddStatus(partICD, particleICD, true)
			s.QueueParticle(1, attributes.Dendro, c.ParticleDelay)
		}
	}
	var c2 flat.CB
	if cons >= 2 {
		c2 = func(h *flat.Hit) {
			if h.Dmg != 0 {
				s.AddResistMod(c2K, c2Duration, attributes.Dendro, -0.3)
			}
		}
	}

	// c6
	oiled := func() bool { return cons >= 6 && c.StatusIsActive(c6K) }
	c6 := func() {
		if cons >= 6 && !c.StatusIsActive(c6Wait) {
			st.c6 = 0
			c.AddStatus(c6K, c6Duration, true)
			c.AddStatus(c6Wait, c6ICD, true)
		}
	}
	c6CB := func(*flat.Hit) {
		st.scent++
		st.c6++
		if st.c6 == 4 {
			c.DeleteStatus(c6K)
		}
	}
	swing := func(ai *[2]flat.Info, mark int) {
		if !oiled() {
			s.QueueAttack(&ai[0], mark, mark)
			return
		}
		ai[1].FlatDmg = c.TotalAtk() * 3
		s.QueueAttack(&ai[1], mark, mark, c6CB)
	}
	both := func(ai flat.Info) [2]flat.Info {
		x := ai
		x.Element, x.IgnoreInfusion = attributes.Dendro, true
		return [2]flat.Info{ai, x}
	}

	// attack
	var normals [normalHitNum][2]flat.Info
	for n := range normals {
		off, box := info.Point{X: attackOffsets[n][0], Y: attackOffsets[n][1]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Target(), off, box[0])
		strike := attacks.StrikeTypeSlash
		if n == 1 {
			strike = attacks.StrikeTypeSpear
			ap = combat.NewBoxHitOnTarget(s.Target(), off, box[0], box[1])
		}
		normals[n] = both(flat.Info{
			Abil:               fmt.Sprintf("Normal %v", n),
			ActorIndex:         c.Index,
			AttackTag:          attacks.AttackTagNormal,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         strike,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               attack[n][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   attackHitlagHaltFrame[n] * 60,
			CanBeDefenseHalted: true,
			At:                 s.Pattern(ap),
		})
	}
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		swing(&normals[n], attackHitmarks[n])
		a := c.NormalAnim(attackFrames, attackHitmarks[n])
		c.AdvanceNormal()
		return a
	}

	// charge
	charges := both(flat.Info{
		ActorIndex:         c.Index,
		Abil:               "Charge",
		AttackTag:          attacks.AttackTagExtra,
		ICDTag:             attacks.ICDTagExtraAttack,
		StrikeType:         attacks.StrikeTypeSlash,
		Element:            attributes.Physical,
		Durability:         25,
		Mult:               charge[c.TalentAttack()],
		HitlagHaltFrames:   0.09 * 60,
		HitlagFactor:       0.01,
		CanBeDefenseHalted: true,
		At:                 s.Pattern(combat.NewBoxHitOnTarget(s.Target(), info.Point{Y: -1.2}, 3.3, 3.5)),
	})
	c.Charge = func(flat.Params) flat.Anim {
		swing(&charges, chargeHitmark)
		return flat.AbilAnim(chargeFrames, chargeHitmark, action.ChargeAttackState)
	}
	// the plunge under the burst of Xianyun
	c.LowPlunge, c.HighPlunge = c.Plunges(flat.AirPlunge{
		Low:     flat.Fall{Frames: lowPlungeFrames, Hitmark: lowPlungeHitmark, CanQueue: lowPlungeFrames[action.ActionBurst], Radius: lowPlungeRadius, Poise: lowPlungePoiseDMG, Mult: lowPlunge[c.TalentAttack()]},
		High:    flat.Fall{Frames: highPlungeFrames, Hitmark: highPlungeHitmark, CanQueue: highPlungeFrames[action.ActionBurst], Radius: highPlungeRadius, Poise: highPlungePoiseDMG, Mult: highPlunge[c.TalentAttack()]},
		Touch:   collision[c.TalentAttack()],
		TouchAt: collisionHitmark,
		TouchY:  1,
	})

	// the case: of the skill at place 0, of the burst at 1
	var smells, inBurst [2]bool
	var areas [2]info.AttackPattern
	for i, y := range [...]float64{2.6, 2.1} {
		pos := info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: y}, s.Player().Direction())
		areas[i] = combat.NewCircleHitOnTarget(pos, nil, burstRadius)
		inBurst[i] = s.Target().IsWithinArea(areas[i])
		smells[i] = s.Target().IsWithinArea(combat.NewCircleHitOnTarget(pos, nil, 20))
	}
	aiA1 := flat.Info{
		ActorIndex: c.Index,
		Abil:       a1Abil,
		AttackTag:  attacks.AttackTagNone,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       6,
		At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 3)),
	}
	var aiCase [2]flat.Info // by level
	for i := range aiCase {
		aiCase[i] = flat.Info{
			ActorIndex: c.Index,
			Abil:       fmt.Sprintf("Lumidouce Case (Level %v)", i+1),
			AttackTag:  attacks.AttackTagElementalArt,
			ICDTag:     attacks.ICDTagEmilieLumidouce,
			ICDGroup:   attacks.ICDGroupEmilieLumidouce,
			StrikeType: attacks.StrikeTypeDefault,
			Element:    attributes.Dendro,
			Durability: 25,
			Mult:       skillLumidouce[i][c.TalentSkill()],
			At:         s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
		}
	}
	stands := func(src int) bool { return st.src == src && c.StatusIsActive(caseK) }
	var collect, shoot, sniff flat.Fn
	collect = func(src int) {
		if !stands(src) {
			return
		}
		if !c.StatusIsActive(resetK) && st.level > 1 {
			st.level, st.scent = 1, 0
		}
		if st.scent >= 2 {
			if st.level < 2 {
				st.level++
				st.scent -= 2
			} else if asc >= 1 {
				st.scent -= 2
				s.QueueAttack(&aiA1, a1Hitmark, a1Hitmark, c2)
			}
		}
		c.QueueTask(collect, src, lumidouceScentInterval)
	}
	shoot = func(src int) {
		if !stands(src) {
			return
		}
		ai := &aiCase[st.level-1]
		s.QueueAttack(ai, lumidouceHitmark+st.travel, lumidouceHitmark+st.travel, particle)
		if st.level == 2 {
			s.QueueAttack(ai, lumidouceHitmarkLevel2+st.travel, lumidouceHitmarkLevel2+st.travel, particle)
		}
		collect(src) // every shot begins one more chain of these
		c.QueueTask(shoot, src, lumidouceTickInterval)
	}
	sniff = func(src int) {
		if !stands(src) {
			return
		}
		if !c.StatusIsActive(scentCD) && smells[st.place] && s.IsBurning() {
			st.scent++
			c.AddStatus(scentCD, lumidouceScentCD, true)
			c.AddStatus(resetK, lumidouceScentResetInterval, true)
		}
		c.QueueTask(sniff, src, lumidouceScentInterval)
	}
	spawn := func(level, place int, afterBurst bool) {
		if c.StatusIsActive(caseK) && st.level == 3 {
			c.AddStatus(resetK, lumidouceScentResetInterval, true)
			return
		}
		st.src, st.place, st.level = s.F, place, level
		c.AddStatus(caseK, skillDuration*60, true)
		c.QueueTask(shoot, s.F, lumidouceTickInterval)
		c.QueueTask(sniff, s.F, lumidouceScentInterval)
		c.QueueTask(collect, s.F, lumidouceScentInterval)
		if !afterBurst {
			st.scent = 0
			c.AddStatus(resetK, lumidouceScentResetInterval, true)
		}
	}
	travelOf := func(p flat.Params) int {
		if v, ok := p["travel"]; ok {
			return v
		}
		return lumidouceAttackTravel
	}

	// skill
	aiSummon := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lumidouce Case (Summon)",
		AttackTag:  attacks.AttackTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       skillDMG[c.TalentSkill()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 2.6}, 4.5)),
	}
	aiThorn := aiSummon
	aiThorn.Abil, aiThorn.Durability, aiThorn.Mult = "Spiritbreath Thorn", 0, skillArke[c.TalentSkill()]
	aiThorn.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), info.Point{Y: 2.6}, 4.5))
	summon := flat.Fn(func(int) {
		spawn(1, 0, false)
		c6()
	})
	c.Skill = func(p flat.Params) flat.Anim {
		st.travel = travelOf(p)
		s.QueueAttack(&aiSummon, lumidouceSummonHitmark, lumidouceSummonHitmark, c2)
		c.QueueTask(summon, 0, lumidouceSpawn)
		if !c.StatusIsActive(arkheCD) {
			c.AddStatus(arkheCD, skillArkeCD*60, true)
			s.QueueAttack(&aiThorn, lumidouceArkheHitmark, lumidouceArkheHitmark, c2)
		}
		c.SetCD(action.ActionSkill, skillCD*60)
		return flat.AbilAnim(skillFrames, skillFrames[action.ActionDash], action.SkillState)
	}

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Lumidouce Case (Level 3)",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalBurst,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Dendro,
		Durability: 25,
		Mult:       burstDMG[c.TalentBurst()],
	}
	onEnemy := s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2.5))
	var strays [4]*flat.Pattern // where the last drops fell that nobody drew in
	for i := range strays {
		strays[i] = s.Pattern(combat.NewCircleHitOnTarget(s.Target().Pos(), nil, 2.5))
	}
	var rain flat.Fn
	rain = func(src int) {
		if !stands(src) {
			return
		}
		if inBurst[st.place] && !s.EnemyStatusIsActive(markK) {
			s.Rand.Intn(1) // which enemy
			s.EnemyStatus(markK, st.mark, true)
			aiBurst.At = onEnemy
		} else {
			st.turn = (st.turn + 1) % len(strays)
			aiBurst.At = strays[st.turn]
			s.MovePattern(aiBurst.At, info.CalcRandomPointFromCenter(areas[st.place].Shape.Pos(), 0.5, burstRadius, s.Rand))
		}
		s.QueueAttack(&aiBurst, burstHitmark, burstHitmark, particle, c2)
		c.QueueTask(rain, src, burstTickInterval)
	}
	const c4Longer = 2 * 60
	open := flat.Fn(func(int) {
		st.before = 1
		if c.StatusIsActive(caseK) {
			st.before = st.level
		}
		dur := int(burstDuration * 60)
		if cons >= 4 {
			dur += c4Longer
		}
		st.src, st.place, st.level = s.F, 1, 3
		c.AddStatus(caseK, dur, true)
		c.AddStatus(resetK, lumidouceScentResetInterval, true)
		c.QueueTask(rain, s.F, burstTickInterval)
		c6()
	})
	closes := flat.Fn(func(int) { spawn(st.before, st.place, true) })
	c.Burst = func(p flat.Params) flat.Anim {
		st.travel = travelOf(p)
		st.mark = burstMarkDuration
		end := burstResetLumidouce
		if cons >= 4 {
			end += c4Longer
			st.mark -= 0.3 * 60
		}
		c.QueueTask(open, 0, burstSpawn)
		c.QueueTask(closes, 0, end)
		c.ConsumeEnergy(9)
		c.SetCD(action.ActionBurst, burstCD*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionWalk], action.BurstState)
	}

	return func() {
		if asc >= 4 {
			c.AddAttackMod(s.Key(a4ModKey), -1, false, func(h *flat.Hit) {
				if s.IsBurning() {
					h.Stats[attributes.DmgP] += min(c.TotalAtk()/1000*0.15, 0.36)
				}
			})
		}
		if cons < 1 {
			return
		}
		if asc >= 1 {
			c.AddAttackMod(s.Key(c1ModKey), -1, false, func(h *flat.Hit) {
				if h.AttackTag == attacks.AttackTagElementalArt || h.Abil == a1Abil {
					h.Stats[attributes.DmgP] += 0.2
				}
			})
		}
		scent := func() {
			if !c.StatusIsActive(c1ICD) {
				c.AddStatus(c1ICD, c1ScentICD, true)
				st.scent++
			}
		}
		s.OnReact(func(*flat.Hit) { scent() }, flat.Burning)
		s.OnEnemyDamage(func(h *flat.Hit) {
			if h.Element == attributes.Dendro && s.IsBurning() {
				scent()
			}
		})
	}
}
