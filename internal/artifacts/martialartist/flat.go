package martialartist

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.MartialArtist, newFlat, "3e8bd675d3e5a8be") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	on := func(v float64) func(*flat.Hit) {
		return func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
				h.Stats[attributes.DmgP] += v
			}
		}
	}
	if count >= 2 {
		c.AddAttackMod(s.Key("martialartist-2pc"), -1, false, on(0.15))
	}
	if count < 4 {
		return nil
	}
	k, more := s.Key("martialartist-4pc"), on(0.25)
	s.OnUse(action.ActionSkill, func() {
		if s.Active() == c.Index {
			c.AddAttackMod(k, 480, true, more)
		}
	})
	return nil
}
