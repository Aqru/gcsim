package compound

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CompoundBow, newFlat, "b0bfd3776876b874") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, stacks := float64(c.Refine), flat.Keep(s, new(int))
	per := [...]float64{.03 + r*0.01, 0.009 + r*0.003}
	on, icd := s.Key("compoundbow-stacks"), s.Key("compoundbow-icd")
	give := s.StatModsFn("compoundbow", 360, true, []attributes.Stat{attributes.ATKP, attributes.AtkSpd}, func(i int) float64 { return per[i] * float64(*stacks) })
	common.FlatOnDamage(s, c, common.FlatIsNormalOrExtra, func(*flat.Hit) {
		if c.StatusIsActive(icd) {
			return
		}
		if !c.StatusIsActive(on) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 4)
		c.AddStatus(icd, 18, true)
		c.AddStatus(on, 360, true)
		give(c)
	})
	return nil
}
