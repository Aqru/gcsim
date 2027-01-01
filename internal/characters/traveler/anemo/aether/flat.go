package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/anemo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherAnemo, newFlat, "c6040117032e68ee") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return anemo.NewFlat(s, c, 0) }
