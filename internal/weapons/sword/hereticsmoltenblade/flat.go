package hereticsmoltenblade

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff grows with the distance the character walks, and only a script can tell it: such a script is refused.
func init() { flat.RegisterWeapon(keys.HereticsMoltenBlade, newFlat, "2f28dac0348fd806") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd := s.Key(icdKey)
	atk := flat.StatMod{Key: s.Key(buffKey), Dur: 14 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.135 + 0.045*float64(c.Refine)}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 14*60, true)
			c.AddStatMod(atk)
		}
	})
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index {
			c.DeleteStatMod(atk.Key)
		}
	})
	return nil
}
