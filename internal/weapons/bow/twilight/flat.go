package twilight

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FadingTwilight, newFlat, "91e9e8cfa64c38dc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd, cycle := float64(c.Refine), s.Key("twilight-icd"), flat.Keep(s, new(int))
	dmg := [...]float64{0.045 + r*0.015, 0.075 + r*0.025, 0.105 + r*0.035}
	c.AddAttackMod(s.Key("twilight-bonus-dmg"), -1, false, func(h *flat.Hit) { h.Stats[attributes.DmgP] += dmg[*cycle] })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 420, true)
			*cycle = (*cycle + 1) % 3
		}
	})
	return nil
}
