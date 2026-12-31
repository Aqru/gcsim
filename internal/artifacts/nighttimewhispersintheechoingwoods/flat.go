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
	// moondrifts come from lunar crystallize, and a team that has it is refused
	st := flat.Keep(s, &struct{ last int }{})
	k := s.Key(buffKey)
	boosted := func() bool { return s.ShieldOf(shield.Crystallize) != nil }
	m := flat.StatMod{Key: k, Dur: 10 * 60, Hitlag: true, Stat: attributes.GeoP, Fn: func() float64 {
		if s.F <= st.last || s.Active() == c.Index && boosted() {
			return 0.2 * 2.5
		}
		return 0.2
	}}
	s.OnShieldBreak(func(x *flat.Shield) {
		if x.Type == shield.Crystallize && s.Active() == c.Index {
			st.last = s.F + 60
		}
	})
	s.OnSwap(func(prev, next int) {
		if next != c.Index && prev == c.Index && boosted() {
			st.last = s.F + 60
		}
	})
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index {
			return
		}
		if !c.StatModIsActive(k) {
			st.last = 0
		}
		c.AddStatMod(m)
	})
	return nil
}
