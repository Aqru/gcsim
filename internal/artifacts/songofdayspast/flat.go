package songofdayspast

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.SongOfDaysPast, newFlat, "7eb228c317fb7022") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("sodp-2pc"), Dur: -1, Stat: attributes.Heal, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	type waves struct {
		heal, snap float64
		left       int
		heard      bool
	}
	yearning, on := s.PublicStatus(yearningKey), s.Key(wavesOfDaysPastKey)
	st := flat.Shared(s, healStacksKey, func() *waves { return &waves{} })
	start := flat.Fn(func(int) {
		st.snap, st.heal = st.heal, 0
		s.StatusAdd(on, 10*60)
		st.left = 5
	})
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index {
			return
		}
		st.heal = min(st.heal+h.Full, 15000)
		if s.StatusDuration(yearning) == 0 {
			s.StatusAdd(yearning, 6*60)
			s.After(start, 0, 6*60)
		}
	})
	if st.heard {
		return nil // gcsim has one listener for all who wear the set
	}
	st.heard = true
	s.OnEnemyHit(func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagElementalBurst, attacks.AttackTagElementalArt, attacks.AttackTagElementalArtHold,
			attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
		default:
			return
		}
		if s.StatusDuration(on) == 0 || h.ActorIndex != s.Active() {
			return
		}
		if st.left > 0 {
			st.left--
			h.FlatDmg += st.snap * 0.08
		}
		if st.left == 0 {
			s.StatusDelete(on)
		}
	})
	return nil
}
