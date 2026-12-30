package sacrificial

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() {
	flat.RegisterWeapon(keys.SacrificialFragments, common.FlatSacrificial, "f378219cfc48aedf")
}
