package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/cryo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LumineCryo, newFlat, "652068c54b03943f") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return cryo.NewFlat(s, c, 1) }
