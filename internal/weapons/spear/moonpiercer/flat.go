package moonpiercer

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Moonpiercer, newFlat, "13fd339d4c73000f") }

var newFlat = common.FlatLeaf("moonpiercer", buffKey, attributes.ATKP, func(r float64) float64 { return 0.12 + r*0.04 })
