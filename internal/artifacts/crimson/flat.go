package crimson

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.CrimsonWitchOfFlames, newFlat, "14100ebd676f61cf") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("crimson-2pc"), Dur: -1, Stat: attributes.PyroP, Val: 0.15})
	}
	if count < 4 {
		return nil
	}
	k := s.Key(cw4pc)
	st := flat.Keep(s, &struct{ n int }{})
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index {
			return
		}
		if !c.StatModIsActive(k) {
			st.n = 0
		}
		st.n = min(st.n+1, 3)
		c.AddStatMod(flat.StatMod{Key: k, Dur: 10 * 60, Hitlag: true, Stat: attributes.PyroP, Val: 0.15 * 0.5 * float64(st.n)})
	})
	c.AddReactBonusMod(s.Key("crimson-4pc"), -1, false, func(ai *flat.Info) float64 {
		switch ai.AttackTag {
		case attacks.AttackTagOverloadDamage, attacks.AttackTagBurningDamage, attacks.AttackTagBurgeon:
			return 0.4
		}
		if ai.Amped {
			return 0.15
		}
		return 0
	})
	return nil
}
