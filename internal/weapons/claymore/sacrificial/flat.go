package sacrificial

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() {
	flat.RegisterWeapon(keys.SacrificialGreatsword, common.FlatSacrificial, "9394d37ba3a01973")
}
