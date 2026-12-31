package predator

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Predator, newFlat, "b39ec1778d2fe540") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	if c.WeaponParam("passive") != 1 {
		return nil
	}
	if c.Base.Key == keys.Aloy {
		c.AddStatMod(flat.StatMod{Key: s.Key("predator-atk"), Dur: -1, Stat: attributes.ATK, Val: 66})
	}
	on, k, stacks := s.Key("predator-stacks"), s.Key("predator-dmg"), flat.Keep(s, new(int))
	bonus := func(h *flat.Hit) {
		if common.FlatIsNormalOrExtra(h) {
			h.Stats[attributes.DmgP] += .10 * float64(*stacks)
		}
	}
	common.FlatOnDamage(s, c, nil, func(h *flat.Hit) {
		if h.Element != attributes.Cryo || h.Dmg == 0 {
			return
		}
		if !c.StatusIsActive(on) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 2)
		c.AddStatus(on, 360, true)
		c.AddAttackMod(k, 360, true, bonus)
	})
	return nil
}
