package nocturnes

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.NocturnesCurtainCall, newFlat, "2b886a941c10fb3c") }

// Everything else happens on lunar reactions and lunar damage, and this engine has none: a team that can make them is refused.
func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.AddStatMod(flat.StatMod{Key: s.Key("nocturnes-curtain-call-hp"), Dur: -1, Stat: attributes.HPP, Val: 0.08 + float64(c.Refine)*0.02})
	return nil
}
