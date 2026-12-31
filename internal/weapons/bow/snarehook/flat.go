package snarehook

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SnareHook, newFlat, "864cc514d1f4b0d0") }

var newFlat = common.FlatReactEM("snarehook")
