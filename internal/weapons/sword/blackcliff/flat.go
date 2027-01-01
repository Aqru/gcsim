package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff comes from a kill, and the only enemy that dies ends the fight.
func init() { flat.RegisterWeapon(keys.BlackcliffLongsword, flat.NoEffect, "47045df957712ee9") }
