package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// a buff after a kill, and the first kill ends the fight
func init() { flat.RegisterWeapon(keys.BlackcliffWarbow, flat.NoEffect, "1d7d6111f8d89688") }
