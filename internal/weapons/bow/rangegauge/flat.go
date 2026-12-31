package rangegauge

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RangeGauge, newFlat, "9776a70daf1a9433") }

var newFlat = common.FlatStruggle("range-gauge")
