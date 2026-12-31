package nighttimewhispersintheechoingwoods

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.NighttimeWhispersInTheEchoingWoods, newFlat, "05d79dd7064b75f5") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("nighttimewhispers-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct {
		last, src int
		near      bool // a moondrift, as of the last tick
	}{})
	k := s.Key(buffKey)
	boosted := func() bool { return st.near || s.ShieldOf(shield.Crystallize) != nil }
	m := flat.StatMod{Key: k, Dur: 10 * 60, Hitlag: true, Stat: attributes.GeoP, Fn: func() float64 {
		if s.F <= st.last || s.Active() == c.Index && boosted() {
			return 0.2 * 2.5
		}
		return 0.2
	}}
	var tick flat.Fn
	tick = func(src int) {
		if st.src != src || s.Active() != c.Index || !c.StatModIsActive(k) {
			return
		}
		near := s.Moondrifts() > 0
		if st.near && !near {
			st.last = s.F + 60
		}
		st.near = near
		s.After(tick, src, 60*2)
	}
	look := func() {
		st.src = s.F
		tick(s.F)
	}
	s.OnShieldBreak(func(x *flat.Shield) {
		if x.Type == shield.Crystallize && s.Active() == c.Index {
			st.last = s.F + 60
		}
	})
	s.OnSwap(func(prev, next int) {
		switch c.Index {
		case next:
			look()
		case prev:
			if boosted() {
				st.last = s.F + 60
			}
			st.near = false
		}
	})
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index {
			return
		}
		if !c.StatModIsActive(k) {
			st.near, st.last = false, 0
		}
		c.AddStatMod(m)
		look()
	})
	return nil
}
