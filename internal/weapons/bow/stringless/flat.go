package stringless

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheStringless, newFlat, "c605cf997c30a6fe") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	dmg := 0.18 + float64(c.Refine)*0.06
	c.AddAttackMod(s.Key("stringless"), -1, false, func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold, attacks.AttackTagElementalBurst:
			h.Stats[attributes.DmgP] += dmg
		}
	})
	return nil
}
