package flat

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
)

// tape hands every damage calculation to a gcsim damage tape, in the same order and with the same numbers.
type tape struct {
	to    info.DamageTape
	now   *Hit
	event info.AttackEvent
	parts [maxChars]info.AttackEvent
	who   []info.TapeContrib
}

// SetTape makes t see the damage of the fights from now on; nil stops it.
func (s *Sim) SetTape(t info.DamageTape) {
	if t == nil {
		s.tape = nil
		return
	}
	s.tape = &tape{to: t, who: make([]info.TapeContrib, 0, maxChars)}
}

// Taped is the hit that the tape is looking at. Its info.AttackEvent has only what decides the damage.
func (s *Sim) Taped() *Hit { return s.tape.now }

// FieldStacks are those of the polestar field.
func (s *Sim) FieldStacks() int { return s.stellar.stacks }

func (h *Hit) event(e *info.AttackEvent) {
	a := &e.Info
	a.ActorIndex, a.Abil, a.AttackTag, a.Element = h.ActorIndex, h.Abil, h.AttackTag, h.Element
	a.Mult, a.FlatDmg, a.BaseDmgBonus, a.Elevation = h.Mult, h.FlatDmg, h.BaseDmgBonus, h.Elevation
	a.UseHP, a.UseDef, a.UseEM = h.UseHP, h.UseDef, h.UseEM
	a.Amped, a.Catalyzed, a.HitWeakPoint, a.SourceIsSim = h.Amped, h.Catalyzed, h.HitWeakPoint, h.SourceIsSim
	a.CatalyzedType = info.ReactionTypeAggravate
	if h.Element == attributes.Dendro {
		a.CatalyzedType = info.ReactionTypeSpread
	}
	e.Snapshot.CharLvl = h.Lvl
	e.Snapshot.Stats = h.Stats
}

func (t *tape) hit(h *Hit, cr float64) {
	h.event(&t.event)
	t.now = h
	t.to.Hit(&t.event, cr, h.Dmg, h.Crit)
}

// add is one character's part of a stellar reaction, special all of them.
func (t *tape) add(h *Hit, c *Char, mult, dmg float64) {
	e := &t.parts[len(t.who)]
	h.event(e)
	t.who = append(t.who, info.TapeContrib{Event: e, Level: c.Base.Level, ReactBonus: c.ReactBonus(&h.Info), Mult: mult, Damage: dmg})
}

func (t *tape) special() {
	t.to.SpecialReaction(t.who, contribMult[:])
	t.who = t.who[:0]
}
