package amenoma

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AmenomaKageuchi, newFlat, "58c72d8ebe8bad22") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	seed, icd, seeds := s.Key("amenoma-seed"), s.Key("amenoma-icd"), flat.Keep(s, new(int))
	refund := 4.5 + 1.5*float64(c.Refine)
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		if !c.StatusIsActive(seed) {
			*seeds = 0
		}
		*seeds = min(*seeds+1, 3)
		c.AddStatus(seed, 30*60, true)
		c.AddStatus(icd, 300, true)
	})
	energy := flat.Fn(func(n int) { c.AddEnergy(refund * float64(n)) })
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index && c.StatusIsActive(seed) {
			c.DeleteStatus(seed)
			c.QueueTask(energy, *seeds, 2*60)
		}
	})
	return nil
}
