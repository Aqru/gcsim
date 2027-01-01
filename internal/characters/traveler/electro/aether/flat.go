package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/electro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherElectro, newFlat, "c20653dd6580193d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return electro.NewFlat(s, c, 0) }
