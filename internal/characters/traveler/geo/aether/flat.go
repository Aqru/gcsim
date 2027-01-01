package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/geo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherGeo, newFlat, "25aedfeeefa18695") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return geo.NewFlat(s, c, 0) }
