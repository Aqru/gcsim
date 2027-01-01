package kitain

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KitainCrossSpear, newFlat, "11d28dac8ad2de98") }

var newFlat = common.FlatSkillEnergy("kitain")
