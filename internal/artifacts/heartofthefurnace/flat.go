package heartofthefurnace

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.HeartOfTheFurnace, newFlat, "9a8192ed6a165e88") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key(setKey2), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	atk := flat.StatMod{Key: s.Key(atkKey), Dur: 12 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.12}
	k := s.Key(reactionKey)
	bonus := func(ai *flat.Info) float64 {
		if ai.AttackTag.IsStellar() {
			return 0.50
		}
		return 0
	}
	give := func(h *flat.Hit) {
		if h.ActorIndex != c.Index {
			return
		}
		c.AddStatMod(atk)
		for _, x := range s.Chars {
			x.AddReactBonusMod(k, 12*60, true, bonus)
		}
	}
	s.OnReact(give, flat.StellarConduct, flat.StellarSwirl)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.AttackTag.IsStellar() {
			give(h)
		}
	})
	return nil
}
