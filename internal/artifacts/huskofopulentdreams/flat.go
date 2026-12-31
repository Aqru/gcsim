package huskofopulentdreams

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.HuskOfOpulentDreams, newFlat, "6a0297390bda9068") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("husk-2pc"), Dur: -1, Stat: attributes.DEFP, Val: 0.30})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ n, gain, swap int }{gain: -1, swap: -1})
	icd := s.Key("husk-4pc-stack-gain-icd")
	var lose, off flat.Fn
	lose = func(src int) {
		if st.gain != src {
			return
		}
		st.n--
		if st.n > 0 {
			c.QueueTask(lose, src, 360)
		}
	}
	add := func() {
		st.n = min(st.n+1, 4)
	}
	off = func(src int) {
		if s.Active() == c.Index || st.swap != src {
			return
		}
		add()
		s.After(off, src, 180)
		st.gain = s.F
		c.QueueTask(lose, s.F, 360)
	}
	s.OnSwap(func(prev, _ int) {
		if prev == c.Index {
			st.swap = s.F
			s.After(off, s.F, 3*60)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index || c.StatusIsActive(icd) || h.Element != attributes.Geo {
			return
		}
		add()
		c.AddStatus(icd, 18, true)
		st.gain = s.F
		c.QueueTask(lose, s.F, 360)
	})
	v := func() float64 { return 0.06 * float64(st.n) }
	c.AddStatMod(flat.StatMod{Key: s.Key("husk-4pc"), Dur: -1, Stat: attributes.DEFP, Fn: v})
	c.AddStatMod(flat.StatMod{Key: s.Key("husk-4pc#geo"), Dur: -1, Stat: attributes.GeoP, Fn: v})
	return func() {
		if s.Active() != c.Index {
			s.After(off, st.swap, 180)
		}
	}
}
