package emberwell

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Emberwell, newFlat, "4121ea616100c7ef") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatStellarBuff(s, c, flat.StatMod{Key: s.Key("emberwell-atk"), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.12 + float64(c.Refine)*0.04}, "emberwell-stellar")
	return nil
}
