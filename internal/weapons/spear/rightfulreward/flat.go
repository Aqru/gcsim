package rightfulreward

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RightfulReward, newFlat, "a2cfe07be484ffbd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, refund := s.Key("rightfulreward-icd"), 6+float64(c.Refine)*2
	s.OnHeal(func(h flat.Healed) {
		if h.Target == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 10*60, true)
			c.AddEnergy(refund)
		}
	})
	return nil
}
