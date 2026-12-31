package ringofyaxche

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RingOfYaxche, newFlat, "743b3f5988e53d67") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, k := float64(c.Refine), s.Key("ring-of-yaxche")
	by, most := 0.005+0.001*r, 0.12+0.04*r
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += min(most, c.MaxHP()*0.001*by)
		}
	}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			c.AddAttackMod(k, 10*60, false, buff)
		}
	})
	return nil
}
