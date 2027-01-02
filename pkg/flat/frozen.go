package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

const (
	frozenRamp  = 2.5 / (60 * 60)
	frozenDecay = 10.0 / 60.0 // the slowest
)

// tickFrozen is one frame of a frozen enemy. It can not wait until somebody looks: the end of
// the freeze is an attack of its own.
func (s *Sim) tickFrozen() {
	e := &s.enemy
	if e.max(auFrozen) > zero {
		e.decay[auFrozen] += frozenRamp
		e.reduceMod(auFrozen, e.decay[auFrozen]/(1.0-e.freezeRes))
		s.checkFreeze()
		return
	}
	if e.below(auFrozen) {
		e.live &^= 1 << auFrozen
	}
	e.thaw()
}

// thaw is one frame of an enemy that was frozen before.
func (a *auras) thaw() {
	if a.decay[auFrozen] > frozenDecay {
		a.decay[auFrozen] = max(a.decay[auFrozen]-frozenRamp*2, frozenDecay)
	}
}

func (s *Sim) checkFreeze() {
	if s.enemy.max(auFrozen) > zero {
		return
	}
	s.QueueAttack(&Info{Abil: "Freeze Broken", SourceIsSim: true}, -1, 0)
}

func (s *Sim) tryFreeze(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	if h.Element == attributes.Hydro {
		var srcs [maxChars]bool
		if e.atMost(auCryo) {
			return
		}
		for i, d := range e.dur[auCryo] {
			srcs[i] = d > zero
		}
		used := min(e.max(auCryo), h.Durability)
		e.freeze(used, srcs)
		e.reduceMod(auCryo, used)
		h.spend(used)
	} else {
		if e.max(auHydro) < zero {
			return
		}
		used := min(e.max(auHydro), h.Durability)
		var srcs [maxChars]bool
		srcs[h.ActorIndex] = true
		e.freeze(used, srcs)
		e.reduceMod(auHydro, used)
		h.Reacted = true // gcsim takes nothing off the hit here
	}
	s.emit(Freeze, h)
}

func (e *enemy) freeze(used float64, srcs [maxChars]bool) {
	if e.freezeRes >= 1 {
		return
	}
	amt := 2 * used
	old := e.max(auFrozen) > zero
	for i, on := range srcs {
		switch {
		case !on:
		case !old:
			e.set(auFrozen, amt, i)
		default:
			if add := max(amt-e.dur[auFrozen][i], 0); add > 0 {
				e.set(auFrozen, e.dur[auFrozen][i]+add, i)
			}
		}
	}
}

// shatter is what a hit does to the ice before anything else.
func (s *Sim) shatter(h *Hit) {
	e := &s.enemy
	blunt := h.StrikeType == attacks.StrikeTypeBlunt
	if e.max(auFrozen) < zero || !blunt && h.Element != attributes.Geo {
		return
	}
	if blunt {
		e.reduceMod(auFrozen, 0.15*h.PoiseDMG)
		s.checkFreeze()
		if e.max(auFrozen) < zero {
			return
		}
	}
	e.reduceMod(auFrozen, 200)
	s.checkFreeze()
	s.emit(Shatter, h)
	if s.F < e.shatterGCD {
		return
	}
	e.shatterGCD = s.F + 12
	ai := Info{
		ActorIndex:       h.ActorIndex,
		Abil:             string(info.ReactionTypeShatter),
		AttackTag:        attacks.AttackTagShatter,
		ICDTag:           attacks.ICDTagShatter,
		ICDGroup:         attacks.ICDGroupReactionA,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Physical,
		IgnoreDefPercent: 1,
	}
	em := s.reactionInfo(&ai, 3.0)
	s.reactionHit(&ai, em, s.Chars[ai.ActorIndex].Base.Level, 0)
}

func (s *Sim) tryMelt(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	if h.Element == attributes.Pyro {
		if e.max(auCryo) < zero && e.max(auFrozen) < zero {
			return
		}
		used := e.reduce(h.Durability, 2, auCryo)
		h.spend(max(used, e.reduce(h.Durability, 2, auFrozen)))
		h.AmpMult = 2
	} else {
		if e.max(auPyro) < zero && e.max(auBurning) < zero {
			return
		}
		e.reduce(h.Durability, 0.5, auPyro, auBurning) // and nothing off the hit
		h.AmpMult = 1.5
		e.burningCheck()
		h.Reacted = true
	}
	h.Amped, h.AmpType = true, info.ReactionTypeMelt
	s.emit(Melt, h)
}

func (s *Sim) trySuperconduct(h *Hit) {
	e := &s.enemy
	if h.Durability < zero {
		return
	}
	switch frozen := e.max(auFrozen) >= zero; {
	case h.Element == attributes.Cryo:
		if frozen || e.max(auElectro) < zero {
			return
		}
		h.spend(e.reduce(h.Durability, 1, auElectro))
	case frozen:
		h.spend(e.reduce(h.Durability, 1, auCryo))
		e.reduce(h.Durability, 1, auFrozen)
		h.Durability = 0
	default:
		if e.max(auCryo) < zero {
			return
		}
		h.spend(e.reduce(h.Durability, 1, auCryo))
	}
	if s.conduct {
		s.emit(StellarConduct, h)
		s.stellarConduct()
		return
	}
	s.emit(Superconduct, h)
	if s.F < e.superGCD {
		return
	}
	e.superGCD = s.F + 6
	ai := Info{
		ActorIndex:       h.ActorIndex,
		Abil:             string(info.ReactionTypeSuperconduct),
		AttackTag:        attacks.AttackTagSuperconductDamage,
		ICDTag:           attacks.ICDTagSuperconductDamage,
		ICDGroup:         attacks.ICDGroupReactionA,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Cryo,
		IgnoreDefPercent: 1,
		At:               s.near3,
	}
	em := s.reactionInfo(&ai, 1.5)
	s.reactionHit(&ai, em, s.Chars[ai.ActorIndex].Base.Level, 1)
}
