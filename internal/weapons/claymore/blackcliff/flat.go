package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// a buff after a kill, and the first kill ends the fight
func init() { flat.RegisterWeapon(keys.BlackcliffSlasher, flat.NoEffect, "bec90fdb5ab66524") }
