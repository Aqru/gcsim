package masterkey

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MasterKey, newFlat, "5cfc2db8fbe5a2a1") }

var newFlat = common.FlatReactEM("masterkey")
