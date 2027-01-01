package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/geo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LumineGeo, newFlat, "079c2985e91fe137") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return geo.NewFlat(s, c, 1) }
