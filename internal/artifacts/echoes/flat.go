package echoes

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.EchoesOfAnOffering, newFlat, "71d39860250c1ac6") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("echoes-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct {
		prob     float64
		icd, end int
	}{prob: 0.36})
	s.OnEnemyHit(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal {
			return
		}
		if s.F < st.end {
			h.FlatDmg += c.TotalAtk() * 0.7
			return
		}
		if s.F < st.icd {
			return
		}
		st.icd = s.F + 12
		if s.Rand.Float64() > st.prob {
			st.prob += 0.2
			return
		}
		h.FlatDmg += c.TotalAtk() * 0.7
		st.end = s.F + 3
		st.prob = 0.36
	})
	return nil
}
