package songofstillness

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SongOfStillness, newFlat, "1bbb6100231bde24") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	m := flat.StatMod{Key: s.Key("songofstillness-dmg-boost"), Dur: 8 * 60, Hitlag: true, Stat: attributes.DmgP, Val: 0.12 + float64(c.Refine)*0.04}
	s.OnHeal(func(h flat.Healed) {
		if h.Target == c.Index {
			c.AddStatMod(m)
		}
	})
	return nil
}
