package chiori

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

func init() { flat.RegisterChar(keys.Chiori, newFlat, "2f801397a7816ff5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.EnergyMax = 50
	c.NormalHits = normalHitNum
	c.N0Xingqiu, c.N0Yelan = 11, 3
	cons, asc := c.Cons, c.Base.Ascension
	const ( // of dolls and of what else ticks; Kinu lives only until its first attack
		tamoto = iota
		rock
		checker
		sewing // makes a Kinu every 3s with C2
		nTicker
	)
	st := flat.Keep(s, &struct {
		id               int
		alive            [nTicker]int // id of the one that ticks, 0 for none
		triggered        bool
		seized, c4Spawns int
	}{})
	var (
		windowK   = s.Key(a1WindowKey)
		seizeK    = s.Key(a1SeizeTheMomentKey)
		seizeICD  = s.Key(a1SeizeTheMomentICDKey)
		infuseK   = s.Key(a1GeoInfusionKey)
		partICD   = s.Key(particleICDKey)
		c4K       = s.Key(c4Key)
		c4Lock    = s.Key(c4Lockout)
		c4ICDK    = s.Key(c4ICDKey)
		a4Mod     = flat.StatMod{Key: s.Key(a4BuffKey), Dur: a4Duration, Hitlag: true, Stat: attributes.GeoP}
		c1Active  bool
		searchAoE = 12.0
	)
	if asc >= 4 {
		a4Mod.Val = 0.20
	}
	c.Check = func(a action.Action, p flat.Params) {
		for k := range p {
			if a != action.ActionSkill || k != "hold" {
				flat.Refuse("chiori %v[%v]", a, k)
			}
		}
	}
	c.Ready = func(a action.Action) bool { return a == action.ActionSkill && c.StatusIsActive(windowK) }

	// every hit of hers but those of the sword grows with her defense too
	lvl := c.TalentSkill()
	strike := func(ai flat.Info, def float64, delay int, cb flat.CB) {
		var x attributes.Stats
		c.Snapshot(&ai, &x)
		ai.FlatDmg = x.TotalDEF()
		ai.FlatDmg *= def
		s.QueueAttackWithSnap(&ai, &x, c.Base.Level, delay, cb)
	}

	// Kinu
	aiSweep := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Fluttering Hasode (Upward Sweep)",
		AttackTag:  attacks.AttackTagElementalArt,
		ICDTag:     attacks.ICDTagChioriSkill,
		ICDGroup:   attacks.ICDGroupChioriSkill,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   50,
		Element:    attributes.Geo,
		Durability: 25,
		Mult:       thrustAtkScaling[lvl],
		At:         s.Pattern(combat.NewBoxHitOnTarget(s.Player(), nil, 5.5, 3.5)),
	}
	aiDoll := aiSweep
	aiDoll.PoiseDMG = 0
	aiDoll.Mult = turretAtkScaling[lvl]
	aiDoll.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, skillDollAoE))
	aiKinu := aiDoll
	aiKinu.Abil = "Fluttering Hasode (Kinu)"
	aiKinu.Mult = turretAtkScaling[lvl] * kinuDmgRatio
	kinuDef := turretDefScaling[lvl] * kinuDmgRatio
	kinuHit := flat.Fn(func(int) { strike(aiKinu, kinuDef, 0, nil) })
	kinuTick := flat.Fn(func(int) { s.After(kinuHit, 0, kinuAttackDelay) })
	if !s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, searchAoE-c4MaxRandom-c2CenterOffset)) {
		flat.Refuse("chiori: the enemy is too far")
	}
	kinu := func(offset, from, to float64) {
		// wherever it stands the enemy is near enough
		info.CalcRandomPointFromCenter(info.CalcOffsetPoint(s.Player().Pos(), info.Point{Y: offset}, s.Player().Direction()), from, to, s.Rand)
		s.After(kinuTick, 0, kinuStartDelay)
	}

	// ascension 1 with constellations 4 and 6
	trigger := func() {
		st.triggered = true
		c.DeleteStatus(windowK)
		if cons >= 4 && !c.StatusIsActive(c4Lock) {
			c.AddStatus(c4Lock, c4LockoutDuration, true)
			st.c4Spawns = 0
			c.DeleteStatus(c4ICDK)
			c.AddStatus(c4K, c4Duration, false)
		}
		if cons >= 6 {
			c.ReduceCD(action.ActionSkill, 12*60)
		}
	}
	tailoring := func() {
		trigger()
		c.AddInfusion(infuseK, attributes.Geo, a1GeoInfusionDuration, true, 1<<attacks.AttackTagNormal|1<<attacks.AttackTagExtra|1<<attacks.AttackTagPlunge)
	}
	tryTailoring := func() {
		if asc >= 1 && c.StatusIsActive(windowK) {
			tailoring()
		}
	}
	closes := flat.Fn(func(int) {
		if !st.triggered {
			tailoring()
		}
	})
	opens := flat.Fn(func(dur int) {
		c.AddStatus(windowK, dur, true)
		st.triggered = false
		c.QueueTask(closes, 0, dur)
	})

	// attack
	var normals [normalHitNum][]flat.Info
	for n := range normals {
		off, box := info.Point{Y: attackOffsets[n]}, attackHitboxes[n]
		ap := combat.NewCircleHitOnTarget(s.Player(), off, box[0])
		if n == 2 {
			ap = combat.NewBoxHitOnTarget(s.Player(), off, box[0], box[1])
		}
		at := s.Pattern(ap)
		for i, mult := range attack[n] {
			normals[n] = append(normals[n], flat.Info{
				ActorIndex:         c.Index,
				Abil:               fmt.Sprintf("Normal %v", n),
				AttackTag:          attacks.AttackTagNormal,
				ICDTag:             attacks.ICDTagNormalAttack,
				StrikeType:         attacks.StrikeTypeSlash,
				Element:            attributes.Physical,
				Durability:         25,
				Mult:               mult[c.TalentAttack()],
				HitlagFactor:       attackHitlagFactor[n][i],
				HitlagHaltFrames:   attackHitlagHaltFrame[n][i] * 60,
				CanBeDefenseHalted: attackDefHalt[n][i],
				At:                 at,
			})
		}
	}
	swing := flat.Fn(func(x int) {
		ai := normals[x/4][x%4]
		if cons >= 6 && asc >= 1 {
			strike(ai, 2.35, 0, nil)
			return
		}
		s.QueueAttack(&ai, 0, 0)
	})
	c.Attack = func(flat.Params) flat.Anim {
		n := c.NormalCounter
		for i, h := range attackHitmarks[n] {
			s.After(swing, n*4+i, h)
		}
		tryTailoring()
		a := c.NormalAnim(attackFrames, attackHitmarks[n][len(attackHitmarks[n])-1])
		c.AdvanceNormal()
		return a
	}
	var charges [2]flat.Info
	for i := range charges {
		charges[i] = flat.Info{
			ActorIndex:         c.Index,
			Abil:               fmt.Sprintf("Charge %v", i),
			AttackTag:          attacks.AttackTagExtra,
			ICDTag:             attacks.ICDTagNormalAttack,
			StrikeType:         attacks.StrikeTypeSlash,
			Element:            attributes.Physical,
			Durability:         25,
			Mult:               charge[i][c.TalentAttack()],
			HitlagFactor:       0.01,
			HitlagHaltFrames:   chargeHitlagHaltFrame[i] * 60,
			CanBeDefenseHalted: chargeDefHalt[i],
			At:                 s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: chargeOffsets[i]}, chargeRadius[i])),
		}
	}
	c.Charge = func(flat.Params) flat.Anim {
		for i := range charges {
			s.QueueAttack(&charges[i], chargeHitmarks[i], chargeHitmarks[i])
		}
		return flat.AbilAnim(chargeFrames, chargeHitmarks[len(chargeHitmarks)-1], action.ChargeAttackState)
	}
	aiPlunge := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Low Plunge Attack",
		AttackTag:  attacks.AttackTagPlunge,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   lowPlungePoiseDMG,
		Element:    attributes.Physical,
		Durability: 25,
		Mult:       lowPlunge[c.TalentAttack()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player(), info.Point{Y: 1}, lowPlungeRadius)),
	}
	errPlunge := errors.New("low_plunge can only be used after hold skill")
	c.Flies = true // no plunge under the burst of Xianyun either
	c.LowPlunge = func(flat.Params) flat.Anim {
		if _, last := s.LastAction(); last != action.ActionSkill || s.LastParams()["hold"] < 1 {
			s.Fail(errPlunge)
			return flat.Anim{}
		}
		tryTailoring()
		s.QueueAttack(&aiPlunge, lowPlungeHitmarkC, lowPlungeHitmarkC)
		return flat.AbilAnim(lowPlungeFramesC, lowPlungeFramesC[action.ActionDash], action.PlungeAttackState)
	}

	// what ticks: a new one takes the place of the old one of its kind
	expire := flat.Fn(func(x int) { // id and kind, as in the argument of all ticks
		if st.alive[x%nTicker] == x/nTicker {
			st.alive[x%nTicker] = 0
		}
	})
	start := func(kind int) int {
		st.id++
		st.alive[kind] = st.id
		return st.id*nTicker + kind
	}
	ticks := func(x int) bool { return st.alive[x%nTicker] == x/nTicker }
	particle := func(*flat.Hit) {
		if c.StatusIsActive(partICD) {
			return
		}
		c.AddStatus(partICD, 3*60, true)
		n := 1.0
		if s.Rand.Float64() < 0.2 {
			n = 2
		}
		s.QueueParticle(n, attributes.Geo, c.ParticleDelay)
	}
	var dolls [2]flat.Info
	for i := range dolls {
		dolls[i] = aiDoll
		dolls[i].Abil = [...]string{tamoto: "Fluttering Hasode (Tamato)", rock: "Fluttering Hasode (Tamato - Construct)"}[i]
	}
	dollHit := flat.Fn(func(kind int) { strike(dolls[kind], turretDefScaling[lvl], 0, particle) })
	var dollTick, check, sew flat.Fn
	dollTick = func(x int) {
		if ticks(x) {
			s.After(dollHit, x%nTicker, skillDollAttackDelay)
			s.After(dollTick, x, skillDollAttackInterval)
		}
	}
	doll := func(kind, delay int) {
		x := start(kind)
		s.After(expire, x, skillDollDuration)
		s.After(dollTick, x, delay)
	}
	check = func(x int) {
		if !ticks(x) {
			return
		}
		if st.alive[rock] == 0 && s.AllConstructs() > 0 {
			doll(rock, skillRockDollStartDelay)
			st.alive[checker] = 0
			return
		}
		s.After(check, x, skillDollConstructCheckInterval)
	}
	sew = func(x int) {
		if ticks(x) {
			kinu(c2CenterOffset, c2MinRandom, c2MaxRandom)
			c.QueueTask(sew, x, c2SpawnInterval)
		}
	}

	// skill
	sweep := flat.Fn(func(int) { strike(aiSweep, thrustDefScaling[lvl], 0, nil) })
	summon := flat.Fn(func(int) {
		doll(tamoto, skillDollStartDelay)
		if c1Active {
			doll(rock, skillRockDollStartDelay)
			c.AddStatMod(a4Mod)
			return
		}
		x := start(checker)
		s.After(expire, x, skillDollDuration)
		check(x)
	})
	next := flat.Fn(func(int) { s.ForceSwap((c.Index + 1) % len(s.Chars)) })
	delay := s.Ref.Player.Delays.Swap
	leave := flat.Anim{Fn: func(action.Action) int { return delay }, Length: delay, CanQueue: delay, State: action.SkillState}
	c.Skill = func(p flat.Params) flat.Anim {
		if c.StatusIsActive(windowK) {
			trigger()
			c.AddStatus(seizeK, a1SeizeTheMomentDuration, true)
			st.seized = 0
			s.After(next, 0, 1)
			return leave
		}
		hold := min(max(p["hold"], 0), 1)
		s.After(sweep, 0, skillHitmarks[hold])
		c.SetCDWithDelay(action.ActionSkill, skillCD, skillCDStarts[hold])
		if asc >= 1 {
			c.QueueTask(opens, skillA1WindowDurations[hold], skillA1WindowStarts[hold])
		}
		s.After(summon, 0, skillCDStarts[hold])
		return flat.AbilAnim(skillFrames[hold], skillFrames[hold][action.ActionSkill], action.SkillState)
	}
	aiSeize := aiSweep
	aiSeize.Abil = "Fluttering Hasode (Seize the Moment)"
	aiSeize.StrikeType = attacks.StrikeTypeSlash
	aiSeize.PoiseDMG = 0
	aiSeize.At = s.Pattern(combat.NewCircleHitOnTarget(s.Target(), nil, 2.5))

	// burst
	aiBurst := flat.Info{
		ActorIndex: c.Index,
		Abil:       "Hiyoku: Twin Blades",
		AttackTag:  attacks.AttackTagElementalBurst,
		StrikeType: attacks.StrikeTypeBlunt,
		PoiseDMG:   200,
		Element:    attributes.Geo,
		Durability: 50,
		Mult:       burstAtkScaling[c.TalentBurst()],
		At:         s.Pattern(combat.NewCircleHitOnTarget(s.Player().Pos(), nil, 12)),
	}
	blades := flat.Fn(func(int) {
		strike(aiBurst, burstDefScaling[c.TalentBurst()], burstHitmark-burstSnapshotTiming, nil)
		if cons >= 2 {
			x := start(sewing)
			c.QueueTask(expire, x, c2Duration)
			c.QueueTask(sew, x, c2SpawnInterval)
		}
	})
	c.Burst = func(flat.Params) flat.Anim {
		s.After(blades, 0, burstSnapshotTiming)
		c.ConsumeEnergy(burstEnergyFrame)
		c.SetCD(action.ActionBurst, 13.5*60)
		return flat.AbilAnim(burstFrames, burstFrames[action.ActionSwap], action.BurstState)
	}

	return func() {
		sword := func(h *flat.Hit) bool {
			switch h.AttackTag {
			case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
				return h.ActorIndex == s.Active()
			}
			return false
		}
		if asc >= 1 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !c.StatusIsActive(seizeK) || c.StatusIsActive(seizeICD) || !sword(h) {
					return
				}
				c.AddStatus(seizeICD, a1SeizeTheMomentICD, true)
				strike(aiSeize, thrustDefScaling[lvl], 1, nil)
				if st.seized++; st.seized == a1SeizeTheMomentAttackLimit {
					c.DeleteStatus(seizeK)
				}
			})
		}
		if asc >= 4 {
			s.OnConstruct(func() { c.AddStatMod(a4Mod) })
		}
		if cons >= 1 {
			geo := 0
			for _, x := range s.Chars {
				if x.Base.Element == attributes.Geo {
					geo++
				}
			}
			c1Active = geo >= 2
		}
		if asc >= 1 && cons >= 4 {
			s.OnEnemyDamage(func(h *flat.Hit) {
				if !c.StatusIsActive(c4K) || c.StatusIsActive(c4ICDK) || !sword(h) {
					return
				}
				c.AddStatus(c4ICDK, c4ICD, true)
				kinu(c4CenterOffset, c4MinRandom, c4MaxRandom)
				if st.c4Spawns++; st.c4Spawns == c4AttackLimit {
					c.DeleteStatus(c4K)
				}
			})
		}
	}
}
