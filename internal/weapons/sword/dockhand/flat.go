package dockhand

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheDockhandsAssistant, newFlat, "4f00b34dd7ba533c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct{ stacks, used int }{})
	symbol, icd, per, refund := s.Key(symbolKey), s.Key(icdKey), 30+10*r, 1.5+0.5*r
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index && h.Target != c.Index || h.Amount <= 0 {
			return
		}
		if !c.StatusIsActive(symbol) {
			st.stacks = 0
		}
		st.stacks = min(st.stacks+1, 3)
		c.AddStatus(symbol, symbolDuration, true)
	})
	em := flat.StatMod{Key: s.Key(buffKey), Dur: buffDuration, Hitlag: true, Stat: attributes.EM, Fn: func() float64 { return per * float64(st.used) }}
	energy := flat.Fn(func(n int) { c.AddEnergy(refund * float64(n)) })
	use := func() {
		if !c.StatusIsActive(symbol) || c.StatusIsActive(icd) || s.Active() != c.Index {
			return
		}
		c.AddStatus(icd, icdDuration, true)
		c.DeleteStatus(symbol)
		st.used, st.stacks = st.stacks, 0
		c.AddStatMod(em)
		c.QueueTask(energy, st.used, 2*60)
	}
	s.OnUse(action.ActionBurst, use)
	s.OnUse(action.ActionSkill, use)
	return nil
}
