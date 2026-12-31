package sojourner

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ResolutionOfSojourner, newFlat, "14b2860d8b0e3f65") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("sojourner-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	c.AddAttackMod(s.Key("sojourner-4pc"), -1, false, func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagExtra:
			h.Stats[attributes.CR] += 0.3
		}
	})
	return nil
}
