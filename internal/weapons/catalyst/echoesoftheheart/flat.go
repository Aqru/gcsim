package echoesoftheheart

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EchoesOfTheHeart, newFlat, "dbb3abbd4c4a83e1") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	common.FlatStellarBuff(s, c, flat.StatMod{Key: s.Key("echoes-of-the-heart-em"), Dur: 12 * 60, Hitlag: true, Stat: attributes.EM, Val: 45 + float64(c.Refine)*15}, "echoes-of-the-heart-stellar")
	return nil
}
