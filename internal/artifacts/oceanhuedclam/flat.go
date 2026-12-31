package oceanhuedclam

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.OceanHuedClam, newFlat, "6875c83a91a70d74") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("ohc-2pc"), Dur: -1, Stat: attributes.Heal, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	busy := flat.Shared(s, "OHCActiveChar", func() *int { x := -1; return &x })
	st := flat.Keep(s, &struct {
		heal float64
		icd  int
	}{})
	ai := flat.Info{
		ActorIndex:       c.Index,
		Abil:             "Sea-Dyed Foam",
		AttackTag:        attacks.AttackTagNoneStat,
		StrikeType:       attacks.StrikeTypeDefault,
		Element:          attributes.Physical,
		IgnoreDefPercent: 1,
		At:               s.Pattern(combat.NewCircleHitOnTarget(s.Player(), nil, 6)),
	}
	pop := flat.Fn(func(int) {
		x := ai
		x.FlatDmg = st.heal * .9
		s.QueueAttack(&x, -1, 1)
		*busy = -1
		st.heal = 0
	})
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index || h.Full <= 0 {
			return
		}
		if *busy != -1 && *busy != c.Index || *busy == -1 && st.icd >= s.F {
			return
		}
		st.heal = min(st.heal+h.Full, 30000)
		if st.icd < s.F {
			st.icd = s.F + 3.5*60
			*busy = c.Index
			s.After(pop, 0, 3*60)
		}
	})
	return nil
}
