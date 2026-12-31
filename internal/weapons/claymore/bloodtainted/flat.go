package bloodtainted

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BloodtaintedGreatsword, newFlat, "e8d1416c30bcaa1b") }

var newFlat = common.FlatVsAura("bloodtaintedgreatsword", attributes.Pyro, attributes.Electro)
