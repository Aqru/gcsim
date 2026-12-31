package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/hydro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LumineHydro, newFlat, "c92702d9afb11d5d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return hydro.NewFlat(s, c, 1) }
