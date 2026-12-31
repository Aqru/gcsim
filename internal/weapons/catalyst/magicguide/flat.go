package magicguide

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MagicGuide, newFlat, "4ad98f5636c24e1a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatAura(s, c, "magic-guide", 0.09+float64(c.Refine)*0.03, attributes.Hydro, attributes.Electro)
	return nil
}
