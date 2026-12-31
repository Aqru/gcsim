package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/hydro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherHydro, newFlat, "906f53a826ea6c99") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return hydro.NewFlat(s, c, 0) }
