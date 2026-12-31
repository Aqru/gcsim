package snarehook

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SnareHook, newFlat, "717ef759deaec9ff") }

var newFlat = common.FlatReactEM("snarehook")
