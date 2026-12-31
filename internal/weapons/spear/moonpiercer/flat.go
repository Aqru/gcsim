package moonpiercer

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Moonpiercer, newFlat, "6f986ae17d54ca31") }

var newFlat = common.FlatLeaf("moonpiercer", buffKey, attributes.ATKP, func(r float64) float64 { return 0.12 + r*0.04 })
