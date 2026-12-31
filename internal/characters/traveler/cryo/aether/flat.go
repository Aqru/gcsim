package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/cryo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherCryo, newFlat, "75ba30ab264263e6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return cryo.NewFlat(s, c, 0) }
