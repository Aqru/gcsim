package instructor

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.Instructor, newFlat, "919d7485e26a0a33") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("instructor-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
	}
	if count < 4 {
		return nil
	}
	m := flat.StatMod{Key: s.Key("instructor-4pc"), Dur: 480, Hitlag: true, Stat: attributes.EM, Val: 120}
	s.OnReact(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index {
			return
		}
		for _, x := range s.Chars {
			x.AddStatMod(m)
		}
	}, flat.AnyReaction...)
	return nil
}
