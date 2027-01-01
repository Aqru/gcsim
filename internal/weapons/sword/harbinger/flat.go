package harbinger

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.HarbingerOfDawn, newFlat, "150cb4bc8d3ad535") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	cr := .105 + .035*float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("harbinger"), Dur: -1, Stat: attributes.CR, Fn: func() float64 {
		if c.HPRatio() >= 0.9 {
			return cr
		}
		return 0
	}})
	return nil
}
