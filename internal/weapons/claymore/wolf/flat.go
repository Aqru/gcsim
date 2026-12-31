package wolf

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WolfsGravestone, newFlat, "4170e015c931e6ec") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	// the other half of the effect wants an enemy with little HP: only in damage mode, which is refused
	c.AddStatMod(flat.StatMod{Key: s.Key("wolf-flat"), Dur: -1, Stat: attributes.ATKP, Val: 0.15 + 0.05*float64(c.Refine)})
	return nil
}
