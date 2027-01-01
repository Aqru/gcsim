package raven

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.RavenBow, newFlat, "e653882496e9217a") }

var newFlat = common.FlatVsAura("ravenbow", attributes.Hydro, attributes.Pyro)
