package aether

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/pyro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.AetherPyro, newFlat, "c69a6dbb980810d7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return pyro.NewFlat(s, c, 0) }
