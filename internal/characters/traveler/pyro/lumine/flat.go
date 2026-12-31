package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/pyro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LuminePyro, newFlat, "3aae14a17a5bc698") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return pyro.NewFlat(s, c, 1) }
