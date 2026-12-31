package lion

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LionsRoar, newFlat, "e8c6997a6385291c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatAura(s, c, "lionsroar", 0.16+float64(c.Refine)*0.04, attributes.Electro, attributes.Pyro)
	return nil
}
