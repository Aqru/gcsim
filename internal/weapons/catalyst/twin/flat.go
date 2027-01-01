package twin

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// The buff comes from a kill, and the only enemy that dies ends the fight.
func init() { flat.RegisterWeapon(keys.TwinNephrite, flat.NoEffect, "3059609f6a19e27a") }
