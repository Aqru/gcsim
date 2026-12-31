package prototype

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrototypeStarglitter, newFlat, "9dda01d01eb38fca") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	per, k, stacks := 0.06+0.02*float64(c.Refine), s.Key("prototype"), flat.Keep(s, new(int))
	bonus := func(h *flat.Hit) {
		if common.FlatIsNormalOrExtra(h) {
			h.Stats[attributes.DmgP] += per * float64(*stacks)
		}
	}
	common.FlatOnUse(s, c, action.ActionSkill, func() {
		if !c.AttackModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		c.AddAttackMod(k, 720, true, bonus)
	})
	return nil
}
