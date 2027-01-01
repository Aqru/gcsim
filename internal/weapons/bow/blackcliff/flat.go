package blackcliff

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// a buff after a kill, and the first kill ends the fight
func init() { flat.RegisterWeapon(keys.BlackcliffWarbow, flat.NoEffect, "582ffd34c00ad738") }
