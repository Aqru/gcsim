package deathmatch

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Deathmatch, newFlat, "dd4839a8e00cfcf9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	// there is one enemy, so the buff for several never comes
	c.AddStatMod(flat.StatMod{Key: s.Key("deathmatch"), Dur: -1, Stat: attributes.ATKP, Val: .18 + .06*float64(c.Refine)})
	return nil
}
