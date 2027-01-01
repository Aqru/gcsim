package flowerofparadiselost

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.FlowerOfParadiseLost, newFlat, "937fb3ab26c1a3b7") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("flower-2pc"), Dur: -1, Stat: attributes.EM, Val: 80})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ n int }{})
	cd, buff := s.Key(icdKey), s.Key(buffKey)
	bonus := func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagBloom, attacks.AttackTagHyperbloom, attacks.AttackTagBurgeon:
			return 0.4
		case attacks.AttackTagDirectLunarBloom:
			return 0.1
		}
		return 0
	}
	c.AddReactBonusMod(s.Key("flower-4pc"), -1, false, bonus)
	more := func(ai *flat.Info) float64 { return bonus(ai) * float64(st.n) * 0.25 }
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || c.StatusIsActive(cd) {
			return
		}
		c.AddStatus(cd, icd, true)
		if !c.ReactBonusModIsActive(buff) {
			st.n = 0
		}
		st.n = min(st.n+1, 4)
		c.AddReactBonusMod(buff, 10*60, true, more)
	}, flat.Bloom, flat.LunarBloom, flat.Hyperbloom, flat.Burgeon)
	return nil
}
