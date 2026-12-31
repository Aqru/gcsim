package bloodtainted

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BloodtaintedGreatsword, newFlat, "6ba9bad25352df27") }

var newFlat = common.FlatVsAura("bloodtaintedgreatsword", attributes.Pyro, attributes.Electro)
