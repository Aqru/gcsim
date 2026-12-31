package primordial

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrimordialJadeWingedSpear, newFlat, "6474e19dd315340a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, k, icd, stacks := float64(c.Refine), s.Key("primordial"), s.Key("primordial-jade-spear-icd"), flat.Keep(s, new(int))
	per, most := r*0.007+0.025, 0.09+r*0.03
	give := s.StatModsFn("primordial", 6*60, true, []attributes.Stat{attributes.ATKP, attributes.DmgP}, func(i int) float64 {
		switch {
		case i == 0:
			return float64(*stacks) * per
		case *stacks == 7:
			return most
		}
		return 0
	})
	common.FlatOnDamage(s, c, nil, func(*flat.Hit) {
		if c.StatusIsActive(icd) {
			return
		}
		if !c.StatModIsActive(k) {
			*stacks = 0
		}
		c.AddStatus(icd, 18, true)
		*stacks = min(*stacks+1, 7)
		give(c)
	})
	return nil
}
