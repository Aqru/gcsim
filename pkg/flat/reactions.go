package flat

import (
	"math/bits"

	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const zero = float64(info.ZeroDur)

type aura uint8

// in the order of info.ReactionModKey
const (
	auElectro aura = iota
	auPyro
	auCryo
	auHydro
	auFuel
	auDendro
	auQuicken
	auFrozen  // decays faster and faster, tickFrozen
	auBurning // does not decay
	nAura
)

type auras struct {
	dur   [nAura][maxChars]float64
	decay [nAura]float64
	live  uint16
	owed  int // frames of decay not taken off yet

	ecTick int  // frame the electro-charged started, -1
	ecOn   bool // its damage wanes the auras
	ecAtk  Info
	ecEM   float64
	ecLvl  int

	burnTick int // frame the burning started, -1
	burnAtk  Info
	burnEM   float64
	burnLvl  int

	overloadGCD, shatterGCD, superGCD, crystalGCD int
	swirlGCD                                      [nAura]int
}

func (a *auras) max(m aura) float64 {
	d := &a.dur[m]
	x := d[0]
	for _, y := range d[1:] {
		if y > x {
			x = y
		}
	}
	return x
}

func (a *auras) below(m aura) bool {
	d := &a.dur[m]
	return d[0] < zero && d[1] < zero && d[2] < zero && d[3] < zero
}

func (a *auras) atMost(m aura) bool {
	d := &a.dur[m]
	return d[0] <= zero && d[1] <= zero && d[2] <= zero && d[3] <= zero
}

func (a *auras) set(m aura, dur float64, src int) {
	a.dur[m][src] = dur
	a.live |= 1 << m
}

func (a *auras) remove(m aura) {
	a.dur[m] = [maxChars]float64{}
	a.decay[m] = 0
}

func (a *auras) reduceMod(m aura, amt float64) {
	d := &a.dur[m]
	for i, x := range d { // no min, which costs more than the branch
		if x > amt {
			d[i] = x - amt
		} else {
			d[i] = 0
		}
	}
	a.live |= 1 << m
}

// reduce takes dur*factor off the auras of one element and says how much of dur that took.
func (a *auras) reduce(dur, factor float64, ms ...aura) float64 {
	m, reduced := dur*factor, 0.0
	for _, i := range ms {
		if a.below(i) {
			continue
		}
		red := min(m, a.max(i))
		a.reduceMod(i, red)
		reduced = max(reduced, red)
	}
	return reduced / factor
}

// spend takes the durability a reaction used off the hit.
func (h *Hit) spend(dur float64) {
	h.Durability = max(h.Durability-dur, 0)
	h.Reacted = true
}

func (e *enemy) attachOrRefill(h *Hit) {
	if h.Durability < zero || h.Reacted {
		return
	}
	e.sync()
	switch h.Element {
	case attributes.Electro:
		e.attach(auElectro, h.Durability, h.ActorIndex)
	case attributes.Hydro:
		e.attach(auHydro, h.Durability, h.ActorIndex)
	case attributes.Dendro:
		e.attach(auDendro, h.Durability, h.ActorIndex)
	case attributes.Cryo:
		e.attach(auCryo, h.Durability, h.ActorIndex)
	case attributes.Pyro:
		e.attachRefresh(auPyro, 0.8*h.Durability, 6*h.Durability+420, h.ActorIndex)
	}
}

func (a *auras) attachRefresh(m aura, amt, length float64, src int) {
	if amt < a.max(m) {
		return
	}
	a.set(m, amt, src)
	if amt < a.max(m) {
		return
	}
	a.decay[m] = amt / length
}

func (a *auras) attach(m aura, dur float64, src int) {
	amt := 0.8 * dur
	if a.max(m) > zero {
		if add := max(amt-a.dur[m][src], 0); add > 0 {
			a.set(m, a.dur[m][src]+add, src)
		}
		return
	}
	a.set(m, amt, src)
	a.decay[m] = amt / (6*dur + 420)
}

// sync takes off the decay of the frames since the auras were last looked at. Whatever reads or
// changes them from outside this file's reaction chain has to call it first.
func (e *enemy) sync() {
	n := e.owed
	e.owed = 0
	if n == 0 {
		return
	}
	if e.live&(1<<auFrozen) == 0 && e.decay[auFrozen] > frozenDecay {
		for range n {
			e.thaw()
		}
	}
	if e.live == 0 {
		return
	}
	// the fuel changes the decay of dendro and quicken, everything else goes on its own
	for ; n > 0 && (e.live&(1<<auFuel) != 0 || e.burnTick > -1); n-- {
		e.tickBurning()
	}
	if n > 0 {
		e.tickAuras(n)
	}
	if e.ecTick > -1 && (e.below(auElectro) || e.below(auHydro)) {
		e.ecTick = -1
	}
}

// tickAuras is n frames of decay. It subtracts frame by frame: a product would round differently.
func (a *auras) tickAuras(n int) {
	for w := a.live &^ (1<<auBurning | 1<<auFrozen); w != 0; w &= w - 1 {
		m := aura(bits.TrailingZeros16(w))
		d := &a.dur[m]
		one, more := -1, false
		for i, x := range d {
			if x > 0 {
				more = one >= 0
				one = i
			}
		}
		k := 0
		if one >= 0 && !more {
			x, amt := d[one], a.decay[m]
			if amt != 0 {
				for ; k < n && x > zero; k++ {
					if x <= amt {
						x = 0
						k++
						break
					}
					x -= amt
				}
				d[one] = x
				if x <= zero {
					a.decay[m] = 0
				}
			}
		} else {
			for ; k < n && a.decay[m] != 0 && !a.atMost(m); k++ {
				a.reduceMod(m, a.decay[m])
				if a.atMost(m) {
					a.decay[m] = 0
				}
			}
		}
		if k < n && a.below(m) {
			a.live &^= 1 << m
		}
	}
}

// tickBurning is one frame while there is fuel.
func (a *auras) tickBurning() {
	for m := auElectro; m <= auFuel; m++ {
		if a.decay[m] != 0 && !a.atMost(m) {
			a.reduceMod(m, a.decay[m])
			if a.atMost(m) {
				a.decay[m] = 0
			}
		} else if a.below(m) {
			a.live &^= 1 << m
		}
	}
	if a.burnTick > -1 && a.below(auFuel) {
		a.burnTick = -1
		a.remove(auBurning)
		a.remove(auDendro)
		a.remove(auQuicken)
	}
	for m := auDendro; m <= auQuicken; m++ {
		if a.below(m) {
			a.live &^= 1 << m
			continue
		}
		rate := a.decay[m]
		if !a.atMost(auFuel) {
			rate = a.decay[auFuel]
			if m == auDendro {
				rate = max(rate, a.decay[m]*2)
			}
		}
		a.reduceMod(m, rate)
		if a.atMost(m) {
			a.decay[m] = 0
		}
	}
}

// EnemyAuras is for checks: the largest durability of every aura, in the order of info.ReactionModKey.
func (s *Sim) EnemyAuras() [nAura]float64 {
	s.enemy.sync()
	var x [nAura]float64
	for m := range nAura {
		if d := s.enemy.max(m); d >= zero {
			x[m] = d
		}
	}
	return x
}

// AuraContains tells whether the enemy carries one of the elements.
func (s *Sim) AuraContains(ele ...attributes.Element) bool {
	e := &s.enemy
	e.sync()
	for _, x := range ele {
		on := false
		switch x {
		case attributes.Electro:
			on = e.max(auElectro) > zero
		case attributes.Cryo:
			on = e.max(auCryo) > zero || e.max(auFrozen) > zero
		case attributes.Frozen:
			on = e.max(auFrozen) > zero
		case attributes.Pyro:
			on = e.max(auPyro) > zero || e.max(auBurning) > zero
		case attributes.Hydro:
			on = e.max(auHydro) > zero
		case attributes.Dendro:
			on = e.max(auDendro) > zero || e.max(auFuel) > zero
		case attributes.Quicken:
			on = e.max(auQuicken) > zero
		}
		if on {
			return true
		}
	}
	return false
}

// IsBurning is the enemy's.
func (s *Sim) IsBurning() bool {
	e := &s.enemy
	if e.live&(1<<auFuel) == 0 {
		return false
	}
	e.sync()
	return e.max(auFuel) > zero && e.max(auBurning) > zero
}

func (s *Sim) emit(r React, h *Hit) {
	for _, f := range s.on.react[r] {
		f(h)
	}
}

func (s *Sim) react(h *Hit) {
	s.enemy.sync()
	if s.stellar.records {
		s.applied(h)
	}
	switch h.Element {
	case attributes.Electro:
		s.tryCatalyze(h, Aggravate, 1.15)
		s.tryOverload(h)
		s.tryEC(h)
		s.trySuperconduct(h)
		s.tryQuicken(h)
	case attributes.Pyro:
		s.tryOverload(h)
		s.tryVaporize(h)
		s.tryMelt(h)
		s.tryBurning(h)
	case attributes.Cryo:
		s.trySuperconduct(h)
		s.tryMelt(h)
		s.tryFreeze(h)
	case attributes.Hydro:
		s.tryVaporize(h)
		s.tryFreeze(h)
		s.tryBloom(h)
		s.tryEC(h)
	case attributes.Dendro:
		s.tryCatalyze(h, Spread, 1.25)
		s.tryQuicken(h)
		s.tryBurning(h)
		s.tryBloom(h)
	case attributes.Anemo:
		if s.trySwirl(h, auElectro, SwirlElectro) && h.Durability > zero && s.enemy.max(auHydro) > zero {
			s.trySwirl(h, auHydro, SwirlHydro)
			s.enemy.checkEC()
		}
		s.trySwirl(h, auPyro, SwirlPyro)
		s.trySwirl(h, auHydro, SwirlHydro)
		s.trySwirl(h, auCryo, SwirlCryo)
		s.trySwirl(h, auFrozen, SwirlCryo)
	case attributes.Geo:
		s.tryCrystallize(h, attributes.Electro, CrystallizeElectro, auElectro)
		if s.moon.crystal {
			s.lunarCrystallize(h)
		} else {
			s.tryCrystallize(h, attributes.Hydro, CrystallizeHydro, auHydro)
		}
		s.tryCrystallize(h, attributes.Cryo, CrystallizeCryo, auCryo)
		if s.enemy.max(auPyro) > zero || s.enemy.max(auBurning) > zero {
			s.tryCrystallize(h, attributes.Pyro, CrystallizePyro, auPyro, auBurning)
			s.enemy.burningCheck()
		}
		s.tryCrystallize(h, attributes.Cryo, CrystallizeCryo, auFrozen)
	default:
		panic("flat: element")
	}
}

func (s *Sim) tryOverload(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	if h.Element == attributes.Electro {
		if e.max(auPyro) < zero && e.max(auBurning) < zero {
			return
		}
		h.spend(e.reduce(h.Durability, 1, auPyro, auBurning))
		e.burningCheck()
	} else {
		if e.max(auElectro) < zero {
			return
		}
		h.spend(e.reduce(h.Durability, 1, auElectro))
	}
	s.emit(Overload, h)
	if s.F < e.overloadGCD {
		return
	}
	e.overloadGCD = s.F + 6
	ai := Info{
		ActorIndex:       h.ActorIndex,
		Abil:             string(info.ReactionTypeOverload),
		AttackTag:        attacks.AttackTagOverloadDamage,
		ICDTag:           attacks.ICDTagOverloadDamage,
		ICDGroup:         attacks.ICDGroupReactionB,
		StrikeType:       attacks.StrikeTypeBlunt,
		PoiseDMG:         90,
		Element:          attributes.Pyro,
		IgnoreDefPercent: 1,
		At:               s.near3,
	}
	em := s.reactionInfo(&ai, 2.75)
	s.reactionHit(&ai, em, s.Chars[ai.ActorIndex].Base.Level, 1)
}

// reactionInfo fills in the damage of a transformative reaction and returns the mastery it took.
func (s *Sim) reactionInfo(ai *Info, mult float64) float64 {
	c := s.Chars[ai.ActorIndex]
	em := c.Stat(attributes.EM)
	ai.FlatDmg = mult * c.reactionDmg(ai, em)
	return em
}

func (s *Sim) reactionHit(ai *Info, em float64, lvl, delay int) {
	h := s.newHit(ai, nil)
	h.Stats, h.Lvl = attributes.Stats{attributes.EM: em}, lvl
	s.queueDmg(h, delay)
}

func (s *Sim) tryVaporize(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	if h.Element == attributes.Pyro {
		if e.max(auHydro) < zero || e.max(auFrozen) > zero {
			return
		}
		h.spend(e.reduce(h.Durability, 0.5, auHydro))
		h.AmpMult = 1.5
	} else {
		if e.max(auPyro) < zero && e.max(auBurning) < zero {
			return
		}
		h.spend(e.reduce(h.Durability, 2, auPyro, auBurning))
		h.AmpMult = 2
		e.burningCheck()
	}
	h.Amped, h.AmpType = true, info.ReactionTypeVaporize
	s.emit(Vaporize, h)
}

func (s *Sim) tryEC(h *Hit) {
	e := &s.enemy
	if h.Durability < zero || e.max(auFrozen) > zero {
		return
	}
	own, other := auElectro, auHydro
	if h.Element == attributes.Hydro {
		own, other = auHydro, auElectro
	}
	if e.max(other) < zero {
		return
	}
	if !h.Reacted {
		e.attach(own, h.Durability, h.ActorIndex)
	}
	h.Reacted = true
	if s.moon.charged {
		s.lunarCharge(h)
		return
	}
	s.emit(ElectroCharged, h)
	e.ecAtk = Info{
		ActorIndex:       h.ActorIndex,
		Abil:             string(info.ReactionTypeElectroCharged),
		AttackTag:        attacks.AttackTagECDamage,
		ICDTag:           attacks.ICDTagECDamage,
		ICDGroup:         attacks.ICDGroupReactionB,
		Element:          attributes.Electro,
		IgnoreDefPercent: 1,
	}
	e.ecEM, e.ecLvl = s.reactionInfo(&e.ecAtk, 2.0), s.Chars[h.ActorIndex].Base.Level
	if e.ecTick == -1 {
		e.ecTick = s.F
		s.reactionHit(&e.ecAtk, e.ecEM, e.ecLvl, 10)
		s.After(s.fnECTick, s.F, 70)
		e.ecOn = true
	}
}

func (s *Sim) ecTicker(src int) {
	e := &s.enemy
	e.sync()
	if e.ecTick != src || e.max(auElectro) < zero || e.max(auHydro) < zero {
		return
	}
	s.reactionHit(&e.ecAtk, e.ecEM, e.ecLvl, 0)
	s.After(s.fnECTick, src, 60)
}

func (e *enemy) ecDamage(s *Sim, h *Hit) {
	if !e.ecOn || h.Dmg == 0 {
		return
	}
	e.sync()
	if e.max(auElectro) < zero || e.max(auHydro) < zero {
		e.ecOn = false
		return
	}
	s.After(s.fnWane, 0, 6)
}

func (s *Sim) wane(int) {
	e := &s.enemy
	e.sync()
	e.reduceMod(auElectro, 10)
	e.reduceMod(auHydro, 10)
	e.checkEC()
}

// dendro

func (s *Sim) tryCatalyze(h *Hit, r React, mult float64) {
	if h.Durability < zero || s.enemy.max(auQuicken) < zero {
		return
	}
	s.emit(r, h)
	c := s.Chars[h.ActorIndex]
	em := c.Stat(attributes.EM)
	h.Catalyzed = true
	h.FlatDmg += mult * ((1 + ((5 * em) / (1200 + em)) + c.ReactBonus(&h.Info)) * combat.CalcReactionBaseDmg(c.Base.Level))
}

func (s *Sim) tryQuicken(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	var used float64
	if h.Element == attributes.Dendro {
		if e.max(auElectro) < zero {
			return
		}
		used = e.reduce(h.Durability, 1, auElectro)
	} else {
		if e.max(auDendro) < zero {
			return
		}
		used = e.reduce(h.Durability, 1, auFuel, auDendro)
	}
	h.spend(used)
	s.emit(Quicken, h)
	e.attachRefresh(auQuicken, used, 12*used+360, h.ActorIndex)
	if e.max(auHydro) >= zero {
		s.After(s.fnQuickBloom, int(h.index), 0)
	}
}

func (s *Sim) tryBloom(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	var used float64
	if h.Element == attributes.Hydro {
		if e.max(auDendro) <= zero && e.max(auQuicken) <= zero && e.max(auFuel) <= zero {
			return
		}
		used = e.reduce(h.Durability, 0.5, auFuel, auDendro)
		used = max(used, e.reduce(h.Durability, 0.5, auQuicken))
	} else {
		if e.max(auHydro) < zero {
			return
		}
		used = e.reduce(h.Durability, 2, auHydro)
	}
	h.spend(used)
	s.After(s.fnCore, h.ActorIndex, coreDelay)
	s.emit(s.bloomed(), h)
}

func (s *Sim) quickenBloom(i int) {
	e := &s.enemy
	e.sync()
	if e.max(auQuicken) < zero || e.max(auHydro) < zero {
		return
	}
	h := s.hits[i]
	used := e.reduce(e.max(auQuicken), 2, auHydro)
	e.reduceMod(auQuicken, used)
	s.After(s.fnCore, h.ActorIndex, coreDelay)
	s.emit(s.bloomed(), h)
}

const (
	coreDelay = 30
	coreLife  = 300
	maxCores  = 5
)

type seed struct {
	hitbox *info.Circle
	born   int
	char   int
	life   int
	big    bool  // bountiful: bursts early and reacts to nothing
	dud    bool  // a Seed of Deceit, see PlantSeeds; big too
	self   bool  // the explosion reaches the player
	miss   bool  // and not the enemy
	place  int32 // in the order in which gadgets tick
}

// arg is the one of the explosion for the character who sets it off.
func (c *seed) arg(char int) int {
	if c.self {
		char |= coreSelf
	}
	if c.big {
		char |= coreBig
	}
	if c.miss {
		char |= coreMiss
	}
	return char
}

const (
	coreSelf = 1 << 8
	coreBig  = 1 << 9
	// coreOther is a core that comes from a decoy
	coreOther = 1 << 10
	coreMiss  = 1 << 11
)

func (s *Sim) reactionPatterns() {
	t := s.Target()
	p1 := combat.NewCircleHitOnTarget(t, nil, 1)
	s.near1 = s.Pattern(p1)
	s.near3 = s.Pattern(combat.NewCircleHitOnTarget(t, nil, 3))
	s.around5 = s.Pattern(combat.NewCircleHitOnTarget(t, nil, 5))
	s.around5.miss = true
	s.self1, _ = s.Player().AttackWillLand(p1)
	s.self5 = s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 5))
}

func (s *Sim) addCore(char int) {
	t := s.Target().Shape().(*info.Circle)
	if char&coreOther != 0 {
		char, t = char&^coreOther, s.coreFrom
	}
	r := t.Radius() + 0.5
	p := info.CalcRandomPointFromCenter(t.Pos(), r, r, s.Rand)
	if len(s.cores) == maxCores {
		if !s.cores[0].dud {
			s.After(s.fnBloom, s.cores[0].arg(s.cores[0].char), 1)
		}
		s.removeCore(0)
	}
	life, r, big := coreLife, 5.0, s.Bountiful != nil && s.Bountiful(char)
	if big {
		life, r = 0.4*60, 6.5
	}
	blast := info.AttackPattern{Shape: info.NewCircle(p, r, info.DefaultDirection(), 360)}
	self, _ := s.Player().AttackWillLand(blast)
	hits, _ := s.Target().AttackWillLand(blast)
	s.cores = append(s.cores, seed{info.NewCircle(p, 2, info.DefaultDirection(), 360), s.F, char, life, big, false, self, !hits, s.newGadget()})
	for _, f := range s.on.core {
		f()
	}
}

func (s *Sim) removeCore(i int) { s.cores = append(s.cores[:i], s.cores[i+1:]...) }

func (s *Sim) expireCores() {
	for i := 0; i < len(s.cores); {
		c := &s.cores[i]
		if c.born+c.life > s.F {
			i++
			continue
		}
		if q := &s.gq; q.next <= int32(s.F) && q.t[0].seq < c.place {
			q.step() // of an older gadget
			q.cur = 0
			i = 0
			continue
		}
		if !c.dud {
			s.After(s.fnBloom, c.arg(c.char), 1)
		}
		s.removeCore(i)
	}
}

// Cores calls f for every dendro core, a Seed of Deceit too, oldest first: these are the gadgets that attacks look for.
// A core has the same id as long as it lives, never 0.
func (s *Sim) Cores(f func(id int, body *info.Circle)) {
	for i := range s.cores {
		f(int(s.cores[i].place), s.cores[i].hitbox)
	}
}

// NewestCore is the last of Cores, for OnCore.
func (s *Sim) NewestCore() (id int, body *info.Circle) {
	c := &s.cores[len(s.cores)-1]
	return int(c.place), c.hitbox
}

// OnCoreAlone is the pattern of an attack on a single dendro core.
func OnCoreAlone(id int) Pattern { return Pattern{miss: true, core: int32(id)} }

// OnCore runs after a dendro core has appeared.
func (s *Sim) OnCore(f func()) { s.on.core = append(s.on.core, f) }

// PlantSeeds turns all dendro cores into Seeds of Deceit, which only take their place, for some frames from now on.
func (s *Sim) PlantSeeds(life int) {
	for i := range s.cores {
		if c := &s.cores[i]; !c.dud {
			c.born, c.life, c.big, c.dud = s.F, life, true, true
		}
	}
}

// TakeSeeds removes them and says how many there were.
func (s *Sim) TakeSeeds() (n int) {
	for i := 0; i < len(s.cores); {
		if s.cores[i].dud {
			s.removeCore(i)
			n++
		} else {
			i++
		}
	}
	return n
}

// coresEnd is when the next core expires, if there is one.
func (s *Sim) coresEnd() int {
	f := s.cores[0].born + s.cores[0].life
	for i := range s.cores {
		f = min(f, s.cores[i].born+s.cores[i].life)
	}
	return f
}

// RuptureCores lets the dendro cores in the area expire in the next frame. Only for tasks, which run after gadgets tick.
func (s *Sim) RuptureCores(at *Pattern) {
	for i := range s.cores {
		if !s.cores[i].big && s.cores[i].hitbox.IntersectCircle(*at.circle) {
			s.cores[i].born = s.F + 1 - coreLife
		}
	}
}

// hitCores is the attack on the dendro cores, after that on the enemy.
func (s *Sim) hitCores(h *Hit) {
	r, fn, delay := Hyperbloom, s.fnHyper, 60
	switch h.Element {
	case attributes.Electro:
	case attributes.Pyro:
		r, fn, delay = Burgeon, s.fnBurgeon, 1
	default:
		return
	}
	for i := 0; i < len(s.cores); {
		c := s.cores[i].hitbox
		if s.cores[i].big {
			i++
			continue
		}
		if h.At.core != 0 && h.At.core == s.cores[i].place || h.At.circle != nil && c.IntersectCircle(*h.At.circle) || h.At.rect != nil && c.IntersectRectangle(*h.At.rect) {
			s.After(fn, s.cores[i].arg(h.ActorIndex), delay)
			s.removeCore(i)
			s.emit(r, h)
			continue
		}
		i++
	}
}

var nowhere = &Pattern{miss: true}

func (s *Sim) coreHit(arg int, tag attacks.AttackTag, icd attacks.ICDTag, abil info.ReactionType, mult float64, self bool) {
	char := arg & (coreSelf - 1)
	ai := Info{
		ActorIndex:       char,
		Element:          attributes.Dendro,
		AttackTag:        tag,
		ICDTag:           icd,
		ICDGroup:         attacks.ICDGroupReactionA,
		StrikeType:       attacks.StrikeTypeDefault,
		Abil:             string(abil),
		IgnoreDefPercent: 1,
	}
	if arg&coreMiss != 0 {
		ai.At = nowhere
	}
	em := s.reactionInfo(&ai, mult)
	s.reactionHit(&ai, em, s.Chars[char].Base.Level, 0)
	ai.At = nil
	ai.FlatDmg = 0.02 * ai.FlatDmg
	s.hitPlayer(&ai, self)
}

func (s *Sim) bloom(arg int) {
	icd := attacks.ICDTagBloomDamage
	if arg&coreBig != 0 {
		icd = attacks.ICDTagBountifulCoreDamage
	}
	s.coreHit(arg, attacks.AttackTagBloom, icd, info.ReactionTypeBloom, 2, arg&coreSelf != 0)
}

func (s *Sim) hyperbloom(arg int) {
	s.coreHit(arg&^coreMiss, attacks.AttackTagHyperbloom, attacks.ICDTagHyperbloomDamage, info.ReactionTypeHyperbloom, 3, s.self1)
}

func (s *Sim) burgeon(arg int) {
	s.coreHit(arg, attacks.AttackTagBurgeon, attacks.ICDTagBurgeonDamage, info.ReactionTypeBurgeon, 3, arg&coreSelf != 0)
}

// hitPlayer is the part of a reaction that hits the active character.
func (s *Sim) hitPlayer(ai *Info, lands bool) {
	if len(s.on.apply) > 0 {
		h := s.newHit(ai, nil)
		for _, f := range s.on.apply {
			f(h)
		}
		s.drop(h)
	}
	if !lands {
		return
	}
	s.hurtBy = ai.AttackTag
	for _, f := range s.on.playerHit {
		f()
	}
	s.Rand.Float64() // the crit roll, and reactions have no crit rate
	dmg := s.shieldDamage(s.active, ai.FlatDmg*s.playerICD.groupMult(s, ai), ai.Element)
	if dmg > 0 {
		s.drainHP(Drained{Char: s.active, Amount: dmg, External: true})
	}
}

// HurtSelf is damage that c does to itself: a hit without a crit roll that shields can stop.
func (s *Sim) HurtSelf(c *Char, dmg float64, ele attributes.Element) {
	if c.Index == s.active {
		s.hurtBy = attacks.AttackTagNone
		for _, f := range s.on.playerHit {
			f()
		}
	}
	if dmg = s.shieldDamage(c.Index, dmg, ele); dmg > 0 {
		s.drainHP(Drained{Char: c.Index, Amount: dmg, External: true})
	}
}

func (a *auras) burningCheck() {
	if a.max(auBurning) < zero && a.max(auFuel) > zero {
		a.burnTick = -1
		a.remove(auFuel)
	}
}

func (s *Sim) tryBurning(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	dendro := e.max(auDendro)
	if h.Element == attributes.Pyro {
		if dendro < zero && e.max(auQuicken) < zero {
			return
		}
	} else {
		if e.max(auPyro) < zero && e.max(auBurning) < zero {
			return
		}
		dendro = max(dendro, h.Durability*0.8)
	}
	if e.max(auFuel) < zero {
		e.attachFuel(max(dendro, e.max(auQuicken)), 1, h.ActorIndex)
		e.remove(auBurning)
		e.set(auBurning, 50, h.ActorIndex)
		s.emit(Burning, h)
		s.burnDmg(h)
		if e.burnTick == -1 {
			e.burnTick = s.F
			s.QueueEnemyTask(s.fnBurn, s.F<<4|1, 15)
		}
		return
	}
	if h.Element == attributes.Dendro {
		e.attachFuel(h.Durability, 0.8, h.ActorIndex)
	}
	s.burnDmg(h)
}

func (a *auras) attachFuel(dur, mult float64, src int) {
	a.remove(auFuel)
	a.set(auFuel, mult*dur, src)
	a.decay[auFuel] = max(mult*dur/(6*dur+420), 10.0/60.0)
}

func (s *Sim) burnDmg(h *Hit) {
	e := &s.enemy
	e.burnAtk = burnInfo(h.ActorIndex)
	e.burnAtk.At = s.near1
	e.burnEM, e.burnLvl = s.reactionInfo(&e.burnAtk, 0.25), s.Chars[h.ActorIndex].Base.Level
}

func burnInfo(char int) Info {
	return Info{
		ActorIndex:       char,
		Abil:             string(info.ReactionTypeBurning),
		AttackTag:        attacks.AttackTagBurningDamage,
		ICDTag:           attacks.ICDTagBurningDamage,
		ICDGroup:         attacks.ICDGroupBurning,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Pyro,
		Durability:       25,
		IgnoreDefPercent: 1,
	}
}

func (s *Sim) burnTick(arg int) {
	e := &s.enemy
	e.sync()
	src, n := arg>>4, arg&15
	if e.burnTick != src || e.max(auFuel) < zero || e.max(auBurning) < zero {
		return
	}
	if n != 9 {
		ai := e.burnAtk
		s.reactionHit(&ai, e.burnEM, e.burnLvl, 0)
		s.hitPlayer(&ai, s.self1)
	}
	s.QueueEnemyTask(s.fnBurn, src<<4|min(n+1, 15), 15)
}
