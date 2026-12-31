package kitain

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KitainCrossSpear, newFlat, "2b3ff9b081367fc9") }

var newFlat = common.FlatSkillEnergy("kitain")
