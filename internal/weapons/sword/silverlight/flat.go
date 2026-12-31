package silverlight

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SilverLight, newFlat, "1d22cf8bb957a859") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, n, em := s.Key(stackGainICDKey), flat.Keep(s, new(int)), 39+13*float64(c.Refine)
	m := [2]flat.StatMod{
		{Key: s.Key("silver-light-em-1"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: em},
		{Key: s.Key("silver-light-em-2"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: em},
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index && !c.StatusIsActive(icd) {
			c.AddStatMod(m[*n])
			c.AddStatus(icd, 0.2*60, true)
			*n = 1 - *n
		}
	})
	return nil
}
