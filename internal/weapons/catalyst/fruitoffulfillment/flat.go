package fruitoffulfillment

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FruitOfFulfillment, newFlat, "cd34b2bd2b2f29c0") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	st := flat.Keep(s, &struct{ stacks, last int }{})
	icd, em := s.Key("fruitoffulfillment-icd"), 21+float64(c.Refine)*3
	s.StatModsFn("fruitoffulfillment", -1, false, []attributes.Stat{attributes.EM, attributes.ATKP}, func(i int) float64 {
		return [...]float64{em, -0.05}[i] * float64(st.stacks)
	})(c)
	var lose flat.Fn
	lose = func(src int) {
		if st.last != src {
			return
		}
		if st.stacks--; st.stacks > 0 {
			c.QueueTask(lose, src, 360)
		}
	}
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 18, true)
		st.stacks = min(st.stacks+1, 5)
		st.last = s.F
		c.QueueTask(lose, s.F, 360)
	}, flat.AnyReaction...)
	return nil
}
