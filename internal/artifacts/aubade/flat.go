package aubade

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.AubadeOfMorningstarAndMoon, newFlat, "42f1a3fbdb6e1aec") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count < 2 {
		return nil
	}
	return func() {
		// the bonus of four is for lunar reactions, and a team that has them is refused
		c.AddStatMod(flat.StatMod{Key: s.Key("aubade-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
	}
}
