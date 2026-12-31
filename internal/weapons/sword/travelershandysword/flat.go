package travelershandysword

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() {
	flat.RegisterWeapon(keys.TravelersHandySword, common.FlatParticleHeal, "99e9c4f1e403c8b8")
}
