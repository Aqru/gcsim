package nagamasa

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KatsuragikiriNagamasa, newFlat, "27a13872953cdc84") }

var newFlat = common.FlatSkillEnergy("nagamasa")
