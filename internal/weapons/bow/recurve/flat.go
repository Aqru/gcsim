package recurve

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// a heal after a kill, and the first kill ends the fight
func init() { flat.RegisterWeapon(keys.RecurveBow, flat.NoEffect, "f5713a224ff1311a") }
