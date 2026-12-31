package bloodsoakedruins

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// all it gives is for Lunar-Charged or after it
func init() { flat.RegisterWeapon(keys.BloodsoakedRuins, newFlat, "a4edafd1163817e6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatNoLunar(s, "bloodsoaked ruins")
	return nil
}
