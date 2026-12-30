package prototype

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrototypeCrescent, newFlat, "322da1c5946a79e0") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("prototype-crescent"), Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: 0.27 + float64(c.Refine)*0.09}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index && h.HitWeakPoint {
			c.AddStatMod(m)
		}
	})
	return nil
}
