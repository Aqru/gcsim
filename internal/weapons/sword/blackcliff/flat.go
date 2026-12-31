package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff comes from a kill, and the only enemy that dies ends the fight.
func init() { flat.RegisterWeapon(keys.BlackcliffLongsword, flat.NoEffect, "f6fd5d4a9b8b4fda") }
