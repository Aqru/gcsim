package rainbow

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RainbowSerpentsRainBow, newFlat, "e60330686140a249") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("rainbow-serpent-bow"), Dur: 8 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.21 + float64(c.Refine)*0.07}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() != c.Index {
			c.AddStatMod(m)
		}
	})
	return nil
}
