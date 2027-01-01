package masterkey

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MasterKey, newFlat, "7e2446c45cb96eba") }

var newFlat = common.FlatReactEM("masterkey")
