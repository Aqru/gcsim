package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/electro"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LumineElectro, newFlat, "2dc36a1bd19ac171") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return electro.NewFlat(s, c, 1) }
