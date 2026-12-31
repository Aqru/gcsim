package maiden

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.MaidenBeloved, newFlat, "4f8939c7bc9914fc") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("maiden-2pc"), Dur: -1, Stat: attributes.Heal, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	k := s.Key("maiden-4pc")
	f := func() {
		if s.Active() != c.Index {
			return
		}
		for _, x := range s.Chars {
			x.AddHealBonusMod(k, 600, true, func() float64 { return 0.2 })
		}
	}
	s.OnUse(action.ActionBurst, f)
	s.OnUse(action.ActionSkill, f)
	return nil
}
