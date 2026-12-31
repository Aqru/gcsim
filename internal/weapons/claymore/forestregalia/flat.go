package forestregalia

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ForestRegalia, newFlat, "fb2be6b06247b481") }

var newFlat = common.FlatLeaf("forestregalia", buffKey, attributes.EM, func(r float64) float64 { return 45 + r*15 })
