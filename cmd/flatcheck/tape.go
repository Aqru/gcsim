package main

import (
	"fmt"
	"math"

	"github.com/genshinsim/gcsim/pkg/core"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/info"
	"github.com/genshinsim/gcsim/pkg/flat"
	"github.com/genshinsim/gcsim/pkg/reactable"
)

// watcher mixes all that a damage tape is shown, and what it may ask about the attacker, into the record of a fight.
type watcher struct {
	r *record
	// of the attacker: its reaction bonus for this hit, its elemental mastery, stacks of the polestar field
	ask func(ai *info.AttackInfo) (bonus, em float64, stacks int)
}

func (w *watcher) floats(xs ...float64) {
	for _, x := range xs {
		w.r.mix(math.Float64bits(x))
	}
}

func (w *watcher) event(e *info.AttackEvent) {
	a := &e.Info
	flags := 0
	for i, b := range []bool{a.UseHP, a.UseDef, a.UseEM, a.Amped, a.Catalyzed, a.HitWeakPoint, a.SourceIsSim, a.Catalyzed && a.CatalyzedType == info.ReactionTypeSpread} {
		if b {
			flags |= 1 << i
		}
	}
	w.r.mix(uint64(flags)<<32 | uint64(a.AttackTag)<<16 | uint64(a.Element)<<8 | uint64(a.ActorIndex))
	w.floats(a.Mult, a.FlatDmg, a.BaseDmgBonus)
	st := e.Snapshot.Stats
	st[attributes.AtkSpd] = 0 // the flat engine asks for it at the start of a normal attack only, and no damage needs it
	w.floats(st[:]...)
}

func (w *watcher) SpecialReaction(who []info.TapeContrib, mults []float64) {
	for i := range who {
		c := &who[i]
		w.event(c.Event)
		w.floats(c.Event.Info.Elevation, c.ReactBonus, c.Mult, c.Damage, float64(c.Level))
	}
	w.floats(mults...)
}

func (w *watcher) Hit(e *info.AttackEvent, cr, damage float64, crit bool) {
	w.event(e)
	w.floats(cr, damage)
	if crit {
		w.r.mix(1)
	}
	if e.Info.SourceIsSim {
		return
	}
	bonus, em, stacks := w.ask(&e.Info)
	w.floats(bonus, em, float64(stacks))
	if w.r.keep {
		a := &e.Info
		w.r.lines = append(w.r.lines, fmt.Sprintf("  tape  %v  %v  mult %v flat %v base %v  cr %v dmg %v crit %v  bonus %v em %v stacks %v amp %v cata %v", a.Abil, a.Element,
			a.Mult, a.FlatDmg, a.BaseDmgBonus, cr, damage, crit, bonus, em, stacks, a.Amped, a.Catalyzed), fmt.Sprint("  stats ", e.Snapshot.Stats))
	}
}

func watchGcsim(c *core.Core, r *record) {
	c.Tape = &watcher{r, func(ai *info.AttackInfo) (float64, float64, int) {
		x := c.Player.ByIndex(ai.ActorIndex)
		stacks := 0
		if ai.AttackTag.IsStellarDirect() {
			stacks = x.Tags[reactable.PolestarFieldStacksKey]
		}
		return x.ReactBonus(*ai), x.Stat(attributes.EM), stacks
	}}
}

func watchFlat(s *flat.Sim, r *record) {
	s.SetTape(&watcher{r, func(ai *info.AttackInfo) (float64, float64, int) {
		x := s.Chars[ai.ActorIndex]
		stacks := 0
		if ai.AttackTag.IsStellarDirect() {
			stacks = s.FieldStacks()
		}
		return x.ReactBonus(&s.Taped().Info), x.Stat(attributes.EM), stacks
	}})
}
