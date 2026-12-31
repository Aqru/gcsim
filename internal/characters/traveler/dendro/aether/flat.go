package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/dendro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherDendro, newFlat, "cb8ceab44d608b40") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return dendro.NewFlat(s, c, 0) }
