package gildeddreams

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.GildedDreams, newFlat, "1f12370fb93e855b") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("gd-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
	}
	if count < 4 {
		return nil
	}
	icd, em, atk := s.Key("gd-4pc-icd"), 0, 0
	for _, x := range s.Chars {
		if x == c {
			continue
		}
		if x.Base.Element != c.Base.Element {
			em++
		} else {
			atk++
		}
	}
	give := s.StatMods("gd-4pc", 8*60, true, []attributes.Stat{attributes.EM, attributes.ATKP}, func(i int) float64 {
		return [...]float64{50 * float64(em), 0.14 * float64(atk)}[i]
	})
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 8*60, true)
			give(c)
		}
	}, flat.AnyReaction...)
	return nil
}
