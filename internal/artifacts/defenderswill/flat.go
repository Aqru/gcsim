package defenderswill

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.DefendersWill, newFlat, "131ecc6e8a3d676c") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("defenderswill-2pc"), Dur: -1, Stat: attributes.DEFP, Val: 0.30})
	}
	return nil
}
