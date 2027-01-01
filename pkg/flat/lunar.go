package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/core/player"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

const (
	cloudLife  = 5.5 * 60
	cloudFirst = 9 // frames to the first look for somebody to strike
	cloudNext  = 6
	cloudAgain = 36 // frames to the extra strike

	driftLife   = 9 * 60
	driftTravel = 10
	driftCount  = 3

	dewLife    = 149
	dewPartial = 146
)

// frames of the three hits of a Moondrift Harmony
var driftHits = [...]int{13, 13 + 12, 13 + 12 + 12}

type (
	// lunarRules are which reactions of this team are lunar; its characters decide.
	lunarRules struct {
		charged, bloom, crystal bool

		cloud, struck, harmony Key
		near                   bool // the cloud reaches the enemy
		dewGain                []func() float64
	}

	lunar struct {
		gleam    float64 // of Moonsign: Ascendant Gleam
		gleamSrc int
		cloudSrc int
		owner    int     // of the next strike
		again    float64 // chance of an extra hit, 0 = nobody rolls for it

		driftEnd int // frame in which the moondrifts go; there are three of them or none
		count    int // lunar crystallizes for the next harmony
		who      int // bits of the characters who had a part in them

		dew, moonridge int
		partial        float64
		dewEnd         int // last frame in which verdant dew grows
	}

	// driftHit is a hit of a harmony on its way.
	driftHit struct {
		who, owner int
		stats      [maxChars]attributes.Stats
	}
)

// LunarCharges, LunarBlooms and LunarCrystallizes tell whether the reaction of this team is lunar,
// also while the team is built.
func (s *Sim) LunarCharges() bool      { return s.moon.charged }
func (s *Sim) LunarBlooms() bool       { return s.moon.bloom }
func (s *Sim) LunarCrystallizes() bool { return s.moon.crystal }

// ThunderCloud tells whether the cloud of Lunar-Charged is there.
func (s *Sim) ThunderCloud() bool { return s.StatusDuration(s.moon.cloud) > 0 }

// ExtraLunarHits is the chance of every hit of Lunar-Charged and Lunar-Crystallize to come twice from
// now on. gcsim has one number for both.
func (s *Sim) ExtraLunarHits(chance float64) { s.lunar.again = chance }

// Moondrifts is how many of them there are, always within a few meters of the enemy.
func (s *Sim) Moondrifts() int {
	if s.lunar.driftEnd >= s.F && s.lunar.driftEnd != 0 {
		return driftCount
	}
	return 0
}

// MoondriftPos is where they appear.
func (s *Sim) MoondriftPos() (at [driftCount]info.Point) {
	for i, p := range [driftCount]info.Point{{Y: 1}, {X: 0.866, Y: -0.5}, {X: -0.866, Y: -0.5}} {
		at[i] = s.Target().Pos().Add(p)
	}
	return at
}

// OnHarmony runs before the hits of a Moondrift Harmony.
func (s *Sim) OnHarmony(f func(h *Hit)) { s.on.harmony = append(s.on.harmony, f) }

// TellHarmony is for a harmony that a talent starts, before Harmony: OnHarmony hears of it.
func (s *Sim) TellHarmony(h *Hit) {
	for _, f := range s.on.harmony {
		f(h)
	}
}

func (s *Sim) lunarInit() {
	on := func(k string) bool { _, ok := s.Ref.Flags.Custom[k]; return ok }
	m := &s.moon
	m.charged, m.bloom, m.crystal = on(reactable.LunarChargeEnableKey), on(reactable.LunarBloomEnableKey), on(reactable.LunarCrystallizeEnableKey)
	m.cloud, m.harmony = s.PublicStatus(reactable.LcKey), s.PublicStatus("moondrift-harmony-icd") // scripts ask in any team
	if !m.charged && !m.bloom && !m.crystal {
		return
	}
	m.struck = s.Key("lunarcharged-cloud-icd")
	m.near = s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 8), nil) != nil
	s.fnCloud, s.fnCloudAgain, s.fnDew = s.cloudTick, func(who int) { s.cloudHit(who) }, func(end int) { s.lunar.dewEnd = end }
	s.fnDrift, s.fnDriftHit = s.driftSnap, s.driftLand
	if m.crystal {
		s.drifts = make([]driftHit, 16)
	}
}

// ascendantGleam is the lunar bonus of two moonsigns from skills and bursts of the others.
func (s *Sim) ascendantGleam() {
	if s.Moonsign() < 2 {
		return
	}
	k, l := s.Key("ascendant-gleam"), &s.lunar
	amt := func(c *Char) float64 {
		of := func(base, percent, flat attributes.Stat) float64 {
			return c.NonExtraStat(base)*(1+c.NonExtraStat(percent)) + c.NonExtraStat(flat)
		}
		switch c.Base.Element {
		case attributes.Electro, attributes.Pyro, attributes.Cryo:
			return of(attributes.BaseATK, attributes.ATKP, attributes.ATK) * 0.009 / 100
		case attributes.Hydro:
			return of(attributes.BaseHP, attributes.HPP, attributes.HP) * 0.006 / 1000
		case attributes.Geo:
			return of(attributes.BaseDEF, attributes.DEFP, attributes.DEF) * 0.01 / 100
		}
		return c.NonExtraStat(attributes.EM) * 0.0225 / 100
	}
	s.fnGleam = func(arg int) {
		c := s.Chars[arg&15]
		if arg>>4 != l.gleamSrc || !c.ReactBonusModIsActive(k) {
			return
		}
		l.gleam = min(amt(c), 0.36)
		s.After(s.fnGleam, arg, 60)
	}
	bonus := func(ai *Info) float64 {
		if ai.AttackTag.IsLunar() {
			return l.gleam
		}
		return 0
	}
	hook := func() {
		c := s.Chars[s.Active()]
		if c.Ref.Moonsign != 0 {
			return
		}
		l.gleamSrc = s.F
		for _, x := range s.Chars {
			x.AddReactBonusMod(k, 20*60, false, bonus)
		}
		s.fnGleam(s.F<<4 | c.Index)
	}
	s.OnUse(action.ActionSkill, hook)
	s.OnUse(action.ActionBurst, hook)
}

// lunar-charged

func (s *Sim) lunarCharge(h *Hit) {
	s.emit(LunarCharged, h)
	l := &s.lunar
	l.owner = h.ActorIndex
	if !s.ThunderCloud() {
		l.cloudSrc = s.F
		s.After(s.fnCloud, s.F, cloudFirst)
	}
	s.StatusAdd(s.moon.cloud, cloudLife)
}

func (s *Sim) cloudTick(src int) {
	l := &s.lunar
	if l.cloudSrc != src || !s.ThunderCloud() {
		return
	}
	if s.moon.near && !s.enemy.dead && !s.EnemyStatusIsActive(s.moon.struck) {
		e := &s.enemy
		e.sync()
		if e.max(auElectro) > zero && e.max(auHydro) > zero {
			s.EnemyStatus(s.moon.struck, 2*60, true)
			who := 0
			for i := range s.Chars {
				if e.dur[auHydro][i] > zero || e.dur[auElectro][i] > zero {
					who |= 1 << i
				}
			}
			s.cloudHit(who, s.lunarWane)
			if l.again > 0 && s.Rand.Float64() < l.again {
				s.After(s.fnCloudAgain, who, cloudAgain)
			}
		}
	}
	s.After(s.fnCloud, src, cloudNext)
}

func (s *Sim) cloudHit(who int, cb ...CB) {
	s.contribute(who, Info{
		ActorIndex:       s.lunar.owner,
		Abil:             string(info.ReactionTypeLunarCharged),
		Mult:             1,
		AttackTag:        attacks.AttackTagReactionLunarCharge,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Electro,
		IgnoreDefPercent: 1,
	}, cb...)
}

func (s *Sim) lunarWane(*Hit) {
	e := &s.enemy
	e.sync()
	e.reduceMod(auElectro, 10)
	e.reduceMod(auHydro, 10)
}

// lunar-crystallize

func (s *Sim) lunarCrystallize(h *Hit) {
	e, l := &s.enemy, &s.lunar
	if e.max(auHydro) <= zero || h.Durability < zero {
		return
	}
	l.count = min(l.count+1, 6)
	l.who |= 1 << h.ActorIndex
	for i, d := range e.dur[auHydro] {
		if d > zero {
			l.who |= 1 << i
		}
	}
	s.emit(LunarCrystallize, h)
	if s.Moondrifts() == 0 {
		l.driftEnd = s.F + driftLife
		for range driftCount {
			for _, f := range s.on.built {
				f()
			}
		}
	} else if l.count >= 3 && s.StatusDuration(s.moon.harmony) == 0 {
		l.count -= 3
		s.TellHarmony(h)
		s.StatusAdd(s.moon.harmony, driftHits[len(driftHits)-1])
		who := l.who
		s.Harmony(who, h.ActorIndex)
		l.who = 0
		l.driftEnd = s.F + driftLife
	}
	h.spend(e.reduce(h.Durability, 0.5, auHydro))
}

// Harmony is the three hits of a Moondrift Harmony; who has the bits of the characters with a part
// in it. OnHarmony does not hear of it.
func (s *Sim) Harmony(who, owner int) {
	for _, d := range driftHits {
		s.After(s.fnDrift, owner|who<<4, d)
		if s.lunar.again > 0 && s.Rand.Float64() < s.lunar.again {
			s.After(s.fnDrift, owner|who<<4, d)
		}
	}
}

func (s *Sim) driftSnap(arg int) {
	i := s.driftN & (len(s.drifts) - 1)
	s.driftN++
	d := &s.drifts[i]
	d.owner, d.who = arg&15, arg>>4
	ai := driftInfo(d.owner)
	s.snapshots(d.who, &ai, &d.stats)
	s.After(s.fnDriftHit, i, driftTravel)
}

func (s *Sim) driftLand(i int) {
	d := &s.drifts[i]
	s.contributeWithSnap(d.who, driftInfo(d.owner), &d.stats)
}

func driftInfo(owner int) Info {
	return Info{
		ActorIndex:       owner,
		Abil:             string(info.ReactionTypeLunarCrystallize),
		Mult:             1,
		AttackTag:        attacks.AttackTagReactionLunarCrystallize,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Geo,
		IgnoreDefPercent: 1,
	}
}

// dew of lunar-bloom

// bloomed is the reaction that a bloom of this team is.
func (s *Sim) bloomed() React {
	if !s.moon.bloom {
		return Bloom
	}
	s.After(s.fnDew, s.F+dewLife, 1)
	return LunarBloom
}

// OnDewGain makes verdant dew grow faster by the part f gives.
func (s *Sim) OnDewGain(f func() float64) { s.moon.dewGain = append(s.moon.dewGain, f) }

// GainPartialDew is gcsim's GainPartialVerdantDew.
func (s *Sim) GainPartialDew(amt float64) {
	l := &s.lunar
	if l.dew >= player.MaxVerdantDew {
		return
	}
	for _, f := range s.moon.dewGain {
		amt += amt * f()
	}
	l.partial += amt
	if l.partial < dewPartial {
		return
	}
	l.partial -= dewPartial
	if l.dew++; l.dew >= player.MaxVerdantDew {
		l.partial = 0
	}
}

// dewFrames is n frames of growth. Nobody looks at the dew between them.
func (s *Sim) dewFrames(n int) {
	f := s.F
	for ; n > 0 && s.lunar.dewEnd > s.F; n-- {
		s.F++
		s.GainPartialDew(1)
	}
	s.F = f
}

// Dew is all dew there is, verdant and moonridge.
func (s *Sim) Dew() int          { return s.lunar.dew + s.lunar.moonridge }
func (s *Sim) VerdantDew() int   { return s.lunar.dew }
func (s *Sim) MoonridgeDew() int { return s.lunar.moonridge }

func (s *Sim) AddVerdantDew() { s.lunar.dew = min(s.lunar.dew+1, player.MaxVerdantDew) }

func (s *Sim) AddMoonridgeDew() {
	s.lunar.moonridge = min(s.lunar.moonridge+1, player.MaxVerdantDew)
}

// ConsumeDew takes dew, verdant first, and says how much there was.
func (s *Sim) ConsumeDew(n int) int {
	l := &s.lunar
	a := min(n, l.dew)
	b := min(n-a, l.moonridge)
	l.dew -= a
	l.moonridge -= b
	return a + b
}
