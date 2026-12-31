package kagura

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KagurasVerity, newFlat, "b393c7b67fc76fab") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	k, buff, stellar, stacks := s.Key("kaguras-verity-stacks"), s.Key("kaguras-verity"), s.Key("kaguras-verity-stellar"), flat.Keep(s, new(int))
	dmg := 0.12 + 0.03*float64(c.Refine-1)
	mod := func(h *flat.Hit) {
		if *stacks == 3 {
			for i := attributes.PyroP; i <= attributes.DendroP; i++ {
				h.Stats[i] += dmg
			}
		}
		if h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold {
			h.Stats[attributes.DmgP] += dmg * float64(*stacks)
		}
	}
	react := func(ai *flat.Info) float64 {
		if ai.AttackTag == attacks.AttackTagDirectStellarConduct {
			return dmg * float64(*stacks)
		}
		return 0
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index {
			return
		}
		if !c.StatusIsActive(k) {
			*stacks = 0
		}
		c.AddStatus(k, 1440, true)
		*stacks = min(*stacks+1, 3)
		c.AddAttackMod(buff, 1440, true, mod)
		c.AddReactBonusMod(stellar, 1440, true, react)
	})
	return nil
}
