package anemo

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// NewFlat is NewTraveler for the flat engine.
func NewFlat(s *flat.Sim, c *flat.Char, gender int) func() {
	c.EnergyMax = 60
	c.Flies = true // gcsim has no plunge of theirs
	common.FlatStory(s, c)
	cons, asc := c.Cons, c.Base.Ascension
	st := flat.Keep(s, &struct {
		e, q  attributes.Element // absorbed by the skill and the burst
		casts int
		snaps [2][2]attributes.Stats // of the wind and of what it has absorbed
	}{})
	var (
		pressICD = s.Key(pressParticleICDKey)
		holdICD  = s.Key(holdParticleICDKey)
		inBurst  = s.PublicStatus("amcburst")
		absorbs  = [...]attributes.Element{attributes.Cryo, attributes.Pyro, attributes.Hydro, attributes.Electro}
	)
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" && k != "hold_ticks" {
				flat.Refuse("traveleranemo %v[%v]", a, k)
			}
		}
	}

	moves := common.FlatMoves{
		AttackFrames: attackFrames, AttackHitmarks: attackHitmarks, AttackHalt: attackHitlagHaltFrame,
		Hitboxes: attackHitboxes, Offsets: attackOffsets, FanAngles: attackFanAngles, Attack: attack,
		ChargeFrames: chargeFrames, ChargeHitmarks: chargeHitmarks, Charge: charge,
	}
	if asc >= 1 {
		aiA1 := flat.Info{
			ActorIndex:     c.Index,
			Abil:           "Slitting Wind (A1)",
			AttackTag:      attacks.AttackTagNormal,
			ICDGroup:       attacks.ICDGroupPoleExtraAttack,
			StrikeType:     attacks.StrikeTypeSlash,
			Element:        attributes.Anemo,
			Durability:     25,
			Mult:           0.6,
			IgnoreInfusion: true,
			At:             s.Pattern(combat.NewCircleHit(s.Player(), s.Target(), nil, 1)),
		}
		blade := flat.Fn(func(int) { s.QueueAttack(&aiA1, 0, 0) })
		moves.Final = func() { c.QueueTask(blade, 0, a1Hitmark[gender]) }
	}
	// ascension 4 heals after a kill, which ends the fight
	common.FlatTraveler(s, c, gender, moves)

	// skill
	lvl := c.TalentSkill()
	aiStorm := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Palm Vortex (Tap)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagElementalArt,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       skillInitialStorm[lvl],
		At:         s.Pattern(combat.NewCircleHitOnTargetFanAngle(s.Player(), nil, 6, 100)),
	}
	aiCut := aiStorm
	aiCut.AttackTag, aiCut.StrikeType = attacks.AttackTagElementalArtHold, attacks.StrikeTypeSlash
	aiCut.At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.2}, 1.7))
	named := func(ai flat.Info, abil string, mult []float64) flat.Info {
		ai.Abil, ai.Mult = abil, mult[lvl]
		return ai
	}
	// the first ones, then those from the third tick on
	cuts := [2]flat.Info{
		named(aiCut, "Palm Vortex Initial Cutting (Hold)", skillInitialCutting),
		named(aiCut, "Palm Vortex Max Cutting (Hold)", skillMaxCutting),
	}
	storms := [2]flat.Info{
		named(aiStorm, "Palm Vortex Initial Storm (Hold)", skillInitialStorm),
		named(aiStorm, "Palm Vortex Max Storm (Hold)", skillMaxStorm),
	}
	aiCut.StrikeType = attacks.StrikeTypeDefault
	absorbed := [4]flat.Info{
		named(aiCut, "Palm Vortex Initial Cutting Absorbed (Hold)", skillInitialCuttingAbsorb),
		named(aiCut, "Palm Vortex Max Cutting Absorbed (Hold)", skillMaxCuttingAbsorb),
		named(aiStorm, "Palm Vortex Initial Storm Absorbed (Hold)", skillInitialStormAbsorb),
		named(aiStorm, "Palm Vortex Max Storm Absorbed (Hold)", skillMaxStormAbsorb),
	}
	absorbed[1].At = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.2}, 3.6))
	var skillTag, burstTag [attributes.Physical + 1]attacks.ICDTag
	skillTag[attributes.Cryo], burstTag[attributes.Cryo] = attacks.ICDTagElementalArtCryo, attacks.ICDTagElementalBurstCryo
	skillTag[attributes.Pyro], burstTag[attributes.Pyro] = attacks.ICDTagElementalArtPyro, attacks.ICDTagElementalBurstPyro
	skillTag[attributes.Electro], burstTag[attributes.Electro] = attacks.ICDTagElementalArtElectro, attacks.ICDTagElementalBurstElectro
	skillTag[attributes.Hydro], burstTag[attributes.Hydro] = attacks.ICDTagElementalArtHydro, attacks.ICDTagElementalBurstHydro
	strike := flat.Fn(func(i int) {
		if st.e != attributes.NoElement {
			ai := absorbed[i]
			ai.Element, ai.ICDTag = st.e, skillTag[st.e]
			s.QueueAttack(&ai, 0, 0)
		}
	})
	mouth := s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1.2}, 3))
	var look flat.Fn
	look = func(left int) {
		if left == 0 {
			return
		}
		if st.e = s.Absorb(mouth, absorbs[:]...); st.e == attributes.NoElement {
			s.After(look, left-1, 18)
		}
	}
	onPress := func(*flat.Hit) {
		if c.StatusIsActive(pressICD) {
			return
		}
		c.AddStatus(pressICD, 0.6*60, true)
		s.QueueParticle(2, attributes.Anemo, c.ParticleDelay)
	}
	onHold := func(*flat.Hit) {
		if c.StatusIsActive(holdICD) {
			return
		}
		c.AddStatus(holdICD, 0.6*60, true)
		n := 3.0
		if s.Rand.Float64() < 0.33 {
			n = 4
		}
		s.QueueParticle(n, attributes.Anemo, c.ParticleDelay)
	}
	const firstTick = 31
	at := func(tick int) int { // when it hits
		if tick > 1 {
			return firstTick + tick*15 + 5
		}
		return firstTick + tick*15
	}
	var holdFrames [7][]int
	for n := 1; n < len(holdFrames); n++ {
		for _, f := range skillHoldDelayFrames[gender] {
			holdFrames[n] = append(holdFrames[n], f+at(n)-15+5)
		}
	}
	c.Skill = func(p flat.Params) flat.Anim {
		n := 0
		if p["hold"] == 1 {
			n = 6
		}
		if p["hold_ticks"] > 0 {
			n = min(p["hold_ticks"], 6)
		}
		if n == 0 {
			const hitmark = 34
			s.QueueAttack(&aiStorm, hitmark, hitmark, onPress)
			c.SetCDWithDelay(action.ActionSkill, 5*60, hitmark-5)
			return flat.AbilAnim(skillPressFrames[gender], skillPressFrames[gender][action.ActionDash], action.SkillState)
		}
		st.e = attributes.NoElement
		for i := range n {
			kind := 0
			if i > 1 {
				kind = 1
			}
			s.QueueAttack(&cuts[kind], at(i), at(i))
			s.After(strike, kind, at(i))
		}
		hitmark := at(n) - 15 + 5
		kind, cb, cd := 0, onPress, 5*60
		if n >= 2 {
			kind, cb, cd = 1, onHold, 8*60
		}
		c.SetCDWithDelay(action.ActionSkill, cd, hitmark-5)
		s.QueueAttack(&storms[kind], hitmark, hitmark, cb)
		s.After(strike, 2+kind, hitmark)
		s.After(look, hitmark/18, firstTick+1)
		return flat.AbilAnim(holdFrames[n], holdFrames[n][action.ActionDash], action.SkillState)
	}

	// burst
	var onC6 [attributes.Physical + 1]flat.CB
	if cons >= 6 {
		for _, e := range append(absorbs[:], attributes.Anemo) {
			k := s.Key("amc-c6-" + e.String())
			onC6[e] = func(*flat.Hit) { s.AddResistMod(k, 600, e, -0.20) }
		}
	}
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Gust Surge",
		AttackTag:  attacks.AttackTagElementalBurst,
		ICDTag:     attacks.ICDTagElementalArtAnemo,
		StrikeType: attacks.StrikeTypeDefault,
		Element:    attributes.Anemo,
		Durability: 25,
		Mult:       burstDot[c.TalentBurst()],
		At:         s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -1.5}, 3, 3)),
	}
	aiAbsorb := aiBurst
	aiAbsorb.Abil, aiAbsorb.ICDTag, aiAbsorb.Element = "Gust Surge (Absorbed)", attacks.ICDTagNone, attributes.NoElement
	aiAbsorb.Durability, aiAbsorb.Mult = 50, burstAbsorbDot[c.TalentBurst()]
	aiAbsorb.At = s.Pattern(combat.NewBoxHit(s.Player(), s.Target(), info.Point{Y: -1}, 2.5, 2.5))
	eye := s.Pattern(combat.NewBoxHitOnTarget(s.Player(), info.Point{Y: -1.5}, 2.5, 2.5))
	gust := flat.Fn(func(i int) {
		if st.q != attributes.NoElement {
			ai := aiAbsorb
			ai.Element, ai.ICDTag = st.q, burstTag[st.q]
			s.QueueAttackWithSnap(&ai, &st.snaps[i][1], c.Base.Level, 0, onC6[st.q])
		}
	})
	var lookQ flat.Fn
	lookQ = func(left int) {
		if left == 0 {
			return
		}
		if st.q = s.Absorb(eye, absorbs[:]...); st.q == attributes.NoElement {
			s.After(lookQ, left-1, 18)
		}
	}
	dur := burstHitmarks[gender] + 30*8
	c.Burst = func(flat.Params) flat.Anim {
		s.StatusAdd(inBurst, dur)
		st.q = attributes.NoElement
		st.casts++
		cast := st.casts % len(st.snaps)
		c.Snapshot(&aiBurst, &st.snaps[cast][0])
		c.Snapshot(&aiAbsorb, &st.snaps[cast][1])
		for i := range 9 {
			s.QueueAttackWithSnap(&aiBurst, &st.snaps[cast][0], c.Base.Level, 94+30*i, onC6[attributes.Anemo])
			s.After(gust, cast, 94+30*i)
		}
		s.After(lookQ, dur/18, 39)
		c.SetCD(action.ActionBurst, 15*60)
		c.ConsumeEnergy(3)
		return flat.AbilAnim(burstFrames[gender], burstFrames[gender][action.ActionDash], action.BurstState)
	}

	return func() {
		if cons >= 2 {
			c.AddStatMod(flat.StatMod{Key: s.Key("amc-c2"), Dur: -1, Stat: attributes.ER, Val: .16})
		}
	}
}
