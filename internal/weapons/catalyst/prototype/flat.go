package prototype

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrototypeAmber, newFlat, "d7c3147408f0d4e5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	e := 3.5 + float64(c.Refine)*0.5
	src := flat.Shared(s, healTag, func() *[4]int { return new([4]int) }) // a new burst of any holder replaces the heal
	energy := flat.Fn(func(int) { c.AddEnergy(e) })
	var heal []flat.Fn
	for i, x := range s.Chars {
		heal = append(heal, func(n int) {
			if src[i] == n {
				s.Heal(c.Index, i, x.MaxHP()*(e/100.0), c.Stat(attributes.Heal))
			}
		})
	}
	s.OnUse(action.ActionBurst, func() {
		if s.Active() != c.Index {
			return
		}
		for i := 120; i <= 360; i += 120 {
			c.QueueTask(energy, 0, i)
		}
		for j, x := range s.Chars {
			src[j]++
			for i := 120; i <= 360; i += 120 {
				x.QueueTask(heal[j], src[j], i)
			}
		}
	})
	return nil
}
