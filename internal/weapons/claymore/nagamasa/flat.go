package nagamasa

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KatsuragikiriNagamasa, newFlat, "cd0052675c152781") }

var newFlat = common.FlatSkillEnergy("nagamasa")
