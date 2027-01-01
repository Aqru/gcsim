package lumine

import (
	"github.com/genshinsim/gcsim/internal/characters/traveler/common/anemo"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterChar(keys.LumineAnemo, newFlat, "ff4967c077a7fce7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() { return anemo.NewFlat(s, c, 1) }
