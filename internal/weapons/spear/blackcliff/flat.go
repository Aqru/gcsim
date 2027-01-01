package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BlackcliffPole, newFlat, "af2d1a634dccf9ce") }

// the buff needs an enemy that dies, and in the fights flat accepts none does
func newFlat(*flat.Sim, *flat.Char, int) func() { return nil }
