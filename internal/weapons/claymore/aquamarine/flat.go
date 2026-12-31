package aquamarine

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MakhairaAquamarine, newFlat, "29a83e7261e8b375") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return common.FlatEMToAtk(s, c, "aquamarine")
}
