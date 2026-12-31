package goldenfrostboundoath

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// the buffs of the team need moondrifts, which only lunar reactions make
func init() { flat.RegisterWeapon(keys.GoldenFrostboundOath, newFlat, "419d33c44cf6c02b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatNoLunar(s, "golden frostbound oath")
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key(defBuffKey), Dur: -1, Stat: attributes.DEFP, Val: 0.12 + 0.04*r})
	m := flat.StatMod{Key: s.Key(geoBuffKey), Dur: 6 * 60, Hitlag: true, Stat: attributes.GeoP, Val: 0.3 + 0.1*r}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagElementalArt {
			c.AddStatMod(m)
		}
	})
	return nil
}
