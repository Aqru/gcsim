package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// selfAura is an element on the player. It can be absorbed or swirled by SwirlSelf.
type selfAura struct {
	dur, decay float64
	at, gcd    int
}

func (s *Sim) selfAura(e attributes.Element) *selfAura {
	a := &s.self[e]
	for ; a.at < s.F && a.dur > zero; a.at++ {
		if a.dur -= a.decay; a.dur <= zero {
			a.dur = 0
		}
	}
	a.at = s.F
	return a
}

// ApplySelfInfusion is gcsim's; only for tasks and actions, which run after the player ticks.
func (s *Sim) ApplySelfInfusion(e attributes.Element, dur float64, frames int) {
	a := s.selfAura(e)
	if a.dur >= dur && a.dur > zero {
		return
	}
	if a.dur <= zero {
		a.decay = dur / float64(frames)
	}
	a.dur = dur
	for _, f := range s.on.worn {
		f()
	}
}

// OnSelfInfusion runs when the player gets more of an element.
func (s *Sim) OnSelfInfusion(f func()) { s.on.worn = append(s.on.worn, f) }

// Wears tells whether the player carries the element.
func (s *Sim) Wears(e attributes.Element) bool {
	return s.self[e].dur > zero && s.selfAura(e).dur > zero
}

// SelfAuras is how many elements the player carries.
func (s *Sim) SelfAuras() int {
	n := 0
	for e := range s.self {
		if s.self[e].dur > zero && s.selfAura(attributes.Element(e)).dur > zero {
			n++
		}
	}
	return n
}

// SwirlSelf is ReactWithSelf of gcsim for an anemo hit: the wearer of the elements is not hurt, but
// the area around takes the swirl.
func (s *Sim) SwirlSelf(char int, dur float64) {
	try := func(r React) {
		w := &swirls[r]
		if dur < zero || s.selfAura(w.ele).dur < zero {
			return
		}
		a := &s.self[w.ele]
		used := min(dur*0.5, a.dur)
		a.dur -= used
		used /= 0.5
		ai := Info{
			ActorIndex:       char,
			Abil:             string(w.name) + " (aoe)",
			AttackTag:        w.tag,
			ICDTag:           w.icd,
			ICDGroup:         attacks.ICDGroupReactionA,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          w.ele,
			IgnoreDefPercent: 1,
			Durability:       1.25*(dur-1) + 25,
			At:               s.self5,
		}
		if used < dur {
			ai.Durability = 1.25*(0.5*used-1) + 25
		}
		dur -= used
		s.worn.Info = Info{ActorIndex: char, Element: attributes.Anemo, Durability: dur}
		s.otherSwirl = w.ele
		s.emit(OtherSwirl, &s.worn)
		if s.F < a.gcd {
			return
		}
		a.gcd = s.F + 6
		em := s.reactionInfo(&ai, 0.6)
		if w.ele == attributes.Hydro {
			ai.FlatDmg = 0
		}
		s.reactionHit(&ai, em, s.Chars[char].Base.Level, 5)
	}
	had := dur
	try(SwirlElectro)
	if dur < had {
		try(SwirlHydro)
	}
	try(SwirlPyro)
	try(SwirlHydro)
	try(SwirlCryo)
}

// Lure is a thing on the ground that carries an element for a while, as Guoba does.
type Lure struct {
	Ele  attributes.Element
	Dur  float64 // of the element
	Body *info.Circle
	From *Pattern // where its swirl hits
	on   int
	gcd  int
}

// AddLure is called while the team is built.
func (s *Sim) AddLure(l Lure) *Lure {
	p := Keep(s, &l)
	s.lures = append(s.lures, p)
	return p
}

// Light turns the element on for a number of frames.
func (s *Sim) Light(l *Lure, frames int) {
	l.on++
	for i := range s.lures {
		if s.lures[i] == l {
			s.After(s.fnDim, i, frames)
		}
	}
}

func (s *Sim) dim(i int) { s.lures[i].on-- }

func (l *Lure) reached(at *Pattern) bool {
	return l.on > 0 && (at.circle != nil && l.Body.IntersectCircle(*at.circle) || at.rect != nil && l.Body.IntersectRectangle(*at.rect))
}

// swirlLures lets an anemo hit swirl what the lures carry, with a durability of 50. The damage
// comes from where the lure stands.
func (s *Sim) swirlLures(h *Hit) {
	for _, l := range s.lures {
		if !l.reached(h.At) {
			continue
		}
		s.otherSwirl = l.Ele
		s.emit(OtherSwirl, h)
		if s.F < l.gcd {
			continue
		}
		l.gcd = s.F + 6
		w := &swirls[SwirlPyro]
		ai := Info{
			ActorIndex:       h.ActorIndex,
			Abil:             string(w.name) + " (aoe)",
			AttackTag:        w.tag,
			ICDTag:           w.icd,
			ICDGroup:         attacks.ICDGroupReactionA,
			StrikeType:       attacks.StrikeTypeDefault,
			Element:          w.ele,
			IgnoreDefPercent: 1,
		}
		em := s.reactionInfo(&ai, 0.6)
		used := min(50*0.5, l.Dur) / 0.5
		ai.Durability = 1.25*(50-1) + 25
		if used < 50 {
			ai.Durability = 1.25*(0.5*used-1) + 25
		}
		ai.At = l.From
		s.reactionHit(&ai, em, s.Chars[ai.ActorIndex].Base.Level, 5)
	}
}

// Absorb is AbsorbCheck of gcsim: the first element of the list that the enemy, a lure or the
// player carries inside the area.
func (s *Sim) Absorb(at *Pattern, ele ...attributes.Element) attributes.Element {
	for _, e := range ele {
		if !at.miss && s.AuraContains(e) || at.self && s.selfAura(e).dur > zero {
			return e
		}
		for _, l := range s.lures {
			if l.Ele == e && l.reached(at) {
				return e
			}
		}
	}
	return attributes.NoElement
}

// Decoy is a thing on the ground that attacks hit, as Lynette's box. Any aura is its own business, and it takes no damage.
type Decoy struct {
	Body  *info.Circle
	Hit   func(h *Hit, ele attributes.Element) // with an element that got through the icd of the decoy
	s     *Sim
	on    bool
	born  int
	place int32 // in the order in which gadgets tick
	icd   icds
}

// AddDecoy is called while the team is built.
func (s *Sim) AddDecoy(d Decoy) *Decoy {
	d.s = s
	p := Keep(s, &d)
	s.decoys = append(s.decoys, p)
	return p
}

// Put sets a new one, Remove takes it away.
func (d *Decoy) Put()        { d.on, d.born, d.place, d.icd.n = true, d.s.F, d.s.newGadget(), 0 }
func (d *Decoy) Remove()     { d.on = false }
func (d *Decoy) Born() int   { return d.born }
func (d *Decoy) Alive() bool { return d.on }

// OnTick runs fn when the decoy ticks.
func (d *Decoy) OnTick(fn Fn, arg, delay int) { d.s.gq.addAs(d.place, d.s.F, fn, arg, delay) }

// Ticks is how many ticks it has behind it. The enemy and the older gadgets act before its tick of the frame.
func (d *Decoy) Ticks() int {
	n, s := d.s.F-d.born, d.s
	if s.ticked < s.F || s.gq.cur != 0 && s.gq.cur <= d.place {
		n--
	}
	return n
}

// Quicken, Bloom and Burn are what the reactions of a decoy with a dendro aura do to others. It has no ticks of burning.
func (d *Decoy) Quicken(h *Hit) { d.s.emit(OtherQuicken, h) }

func (d *Decoy) Bloom(h *Hit) {
	s := d.s
	s.coreFrom = d.Body
	s.After(s.fnCore, h.ActorIndex|coreOther, coreDelay)
	if s.bloomed() == LunarBloom {
		s.emit(OtherLunarBloom, h)
	} else {
		s.emit(OtherBloom, h)
	}
}

func (d *Decoy) Burn(h *Hit) {
	d.s.emit(OtherBurning, h)
	ai := burnInfo(h.ActorIndex)
	d.s.reactionInfo(&ai, 0.25) // of no use, but it forgets the bonuses that are over
}

func (s *Sim) hitDecoys(h *Hit, ele attributes.Element, dur float64) {
	for _, d := range s.decoys {
		if d.on && (h.At.circle != nil && d.Body.IntersectCircle(*h.At.circle) || h.At.rect != nil && d.Body.IntersectRectangle(*h.At.rect)) &&
			dur*d.icd.willApply(s, h.ICDTag, h.ICDGroup, h.ActorIndex) > 0 {
			d.Hit(h, ele)
		}
	}
}
