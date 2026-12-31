package whiteiron

import (
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

// a heal after a kill, and the first kill ends the fight
func init() { flat.RegisterWeapon(keys.WhiteIronGreatsword, flat.NoEffect, "6caab5a7b621025e") }
