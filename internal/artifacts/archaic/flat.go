package archaic

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.ArchaicPetra, newFlat, "8476637e538eb733") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("archaic-2pc"), Dur: -1, Stat: attributes.GeoP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	m := flat.StatMod{Key: s.Key("archaic-4pc"), Dur: 10 * 60, Hitlag: true, Val: 0.35}
	give := func(ele attributes.Element) {
		m := m
		m.Stat = attributes.EleToDmgP(ele)
		for _, x := range s.Chars {
			x.AddStatMod(m)
		}
	}
	s.OnShielded(func(x *flat.Shield) {
		if s.Active() == c.Index && x.Type == shield.Crystallize {
			give(x.Ele)
		}
	})
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			give(attributes.Hydro)
		}
	}, flat.LunarCrystallize)
	return nil
}
