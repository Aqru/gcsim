package fruitfulhook

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FruitfulHook, newFlat, "c81f5833f7129a6b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	val, k := 0.12+0.04*float64(c.Refine), s.Key("fruitful-hook-dmg%")
	plunge := func(h *flat.Hit) bool { return h.AttackTag == attacks.AttackTagPlunge }
	c.AddAttackMod(s.Key("fruitful-hook-cr"), -1, false, common.FlatAdd(attributes.CR, val, plunge))
	bonus := common.FlatAdd(attributes.DmgP, val, func(h *flat.Hit) bool { return common.FlatIsNormalOrExtra(h) || plunge(h) })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && plunge(h) {
			c.AddAttackMod(k, 10*60, true, bonus)
		}
	})
	return nil
}
