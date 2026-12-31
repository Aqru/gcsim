package waveridingwhirl

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WaveridingWhirl, newFlat, "ab5fd81258e850fb") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, n := float64(c.Refine), 0
	for _, x := range s.Chars {
		if x.Base.Element == attributes.Hydro {
			n++
		}
	}
	m := flat.StatMod{Key: s.Key(buffKey), Dur: buffDur, Hitlag: true, Stat: attributes.HPP, Val: (0.15 + 0.05*r) + (0.09+0.03*r)*float64(min(2, n))}
	icd := s.Key(buffICD)
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, ICDDur, true)
		c.AddStatMod(m)
	})
	return nil
}
