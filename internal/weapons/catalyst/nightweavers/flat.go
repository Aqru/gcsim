package nightweavers

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The other half starts with a lunar bloom, and a team that has it is refused.
func init() { flat.RegisterWeapon(keys.NightweaversLookingGlass, newFlat, "7472dafd9806a7e4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	em := flat.StatMod{Key: s.Key(prayerKey), Dur: 4.5 * 60, Hitlag: true, Stat: attributes.EM, Val: 45 + float64(c.Refine)*15}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && (h.AttackTag == attacks.AttackTagElementalArt || h.AttackTag == attacks.AttackTagElementalArtHold) &&
			(h.Element == attributes.Hydro || h.Element == attributes.Dendro) {
			c.AddStatMod(em)
		}
	})
	return nil
}
