package exile

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.TheExile, newFlat, "62627e90fb8cb71b") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("exile-2pc"), Dur: -1, Stat: attributes.ER, Val: 0.20})
	}
	if count < 4 {
		return nil
	}
	k := s.Key("exile-4pc")
	give := flat.Fn(func(i int) { s.Chars[i].AddEnergy(2) })
	s.OnUse(action.ActionBurst, func() {
		if s.Active() != c.Index {
			return
		}
		for _, x := range s.Chars {
			if x == c || x.StatusIsActive(k) {
				continue
			}
			x.AddStatus(k, 360, true)
			for i := 120; i <= 360; i += 120 {
				x.QueueTask(give, x.Index, i)
			}
		}
	})
	return nil
}
