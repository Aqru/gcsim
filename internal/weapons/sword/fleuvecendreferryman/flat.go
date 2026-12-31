package fleuvecendreferryman

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FleuveCendreFerryman, newFlat, "9897246cfcf640e3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	cr := 0.06 + 0.02*r
	c.AddAttackMod(s.Key("fleuvecendreferryman-cr"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.CR] += cr
		}
	})
	common.FlatBuffOnUse(s, c, flat.StatMod{Key: s.Key("fleuvecendreferryman-er"), Dur: 5 * 60, Hitlag: true, Stat: attributes.ER, Val: 0.12 + 0.04*r}, action.ActionSkill)
	return nil
}
