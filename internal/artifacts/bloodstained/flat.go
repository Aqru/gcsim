package bloodstained

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.BloodstainedChivalry, newFlat, "81f74eabeebfe321") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	// the buff of four needs a killed enemy, and here nobody dies
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("bloodstained-2pc"), Dur: -1, Stat: attributes.PhyP, Val: 0.25})
	}
	return nil
}
