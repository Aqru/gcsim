package thundering

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ThunderingPulse, newFlat, "00b373ae87a2e9e5") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("thundering-pulse-atk"), Dur: -1, Stat: attributes.ATKP, Val: 0.15 + r*0.05})
	normal, skill, per, most := s.Key("thundering-pulse-normal"), s.Key("thundering-pulse-skill"), 0.09+r*0.03, 0.3+r*0.1
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && common.FlatIsNormal(h) && h.Dmg != 0 {
			c.AddStatus(normal, 300, true)
		}
	})
	common.FlatOnUse(s, c, action.ActionSkill, func() { c.AddStatus(skill, 600, true) })
	c.AddAttackMod(s.Key("thundering-pulse"), -1, false, func(h *flat.Hit) {
		if !common.FlatIsNormal(h) {
			return
		}
		n := 0
		for _, on := range [...]bool{c.Energy < c.EnergyMax, c.StatusIsActive(normal), c.StatusIsActive(skill)} {
			if on {
				n++
			}
		}
		if n == 3 {
			h.Stats[attributes.DmgP] += most
		} else {
			h.Stats[attributes.DmgP] += float64(n) * per
		}
	})
	return nil
}
