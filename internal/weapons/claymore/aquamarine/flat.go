package aquamarine

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MakhairaAquamarine, newFlat, "3f486bf7a5d23f46") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return common.FlatEMToAtk(s, c, "aquamarine")
}
