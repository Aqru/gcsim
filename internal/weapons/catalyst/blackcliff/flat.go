package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff comes from a kill, and the only enemy that dies ends the fight.
func init() { flat.RegisterWeapon(keys.BlackcliffAgate, flat.NoEffect, "91ec0e8d2d998270") }
