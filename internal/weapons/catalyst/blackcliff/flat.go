package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff comes from a kill, and the only enemy that dies ends the fight.
func init() { flat.RegisterWeapon(keys.BlackcliffAgate, flat.NoEffect, "688e5e95e39a7331") }
