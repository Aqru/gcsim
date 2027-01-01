package sacrificialjade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SacrificialJade, newFlat, "bb1f31c5cfd944b3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct {
		on       bool
		lastSwap int
	}{on: c.WeaponParam("stacks") == 1})
	give := [...]float64{0.24 + 0.08*r, 30 + 10*r}
	s.StatModsFn("sacrificial-jade", -1, false, []attributes.Stat{attributes.HPP, attributes.EM}, func(i int) float64 {
		if st.on {
			return give[i]
		}
		return 0
	})(c)
	get := flat.Fn(func(src int) {
		if st.lastSwap == src && s.Active() != c.Index {
			st.on = true
		}
	})
	lose := flat.Fn(func(src int) {
		if st.lastSwap == src && s.Active() == c.Index {
			st.on = false
		}
	})
	s.OnSwap(func(prev, next int) {
		switch c.Index {
		case prev:
			st.lastSwap = s.F
			s.After(get, s.F, 5*60)
		case next:
			st.lastSwap = s.F
			s.After(lose, s.F, 10*60)
		}
	})
	return func() {
		st.lastSwap = s.F
		if s.Active() == c.Index {
			s.After(lose, s.F, 10*60)
		} else {
			s.After(get, s.F, 5*60)
		}
	}
}
