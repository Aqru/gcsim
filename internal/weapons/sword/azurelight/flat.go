package azurelight

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Azurelight, newFlat, "4003126c90f895db") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	atk, cd := 0.18+0.06*r, 0.30+0.10*r
	give := s.StatModsFn(buffKey, 12*60, true, []attributes.Stat{attributes.ATKP, attributes.CD}, func(i int) float64 {
		switch {
		case i == 0 && c.Energy == 0:
			return atk * 2
		case i == 0:
			return atk
		case c.Energy == 0:
			return cd
		}
		return 0
	})
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			give(c)
		}
	})
	return nil
}
