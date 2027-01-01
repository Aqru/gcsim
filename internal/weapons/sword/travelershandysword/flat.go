package travelershandysword

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() {
	flat.RegisterWeapon(keys.TravelersHandySword, common.FlatParticleHeal, "e53b4954bcb3f510")
}
