package wanderingevenstar

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WanderingEvenstar, newFlat, "c2b6cc4516cc296f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return common.FlatEMToAtk(s, c, "wanderingevenstar")
}
