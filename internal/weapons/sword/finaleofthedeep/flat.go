package finaleofthedeep

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FinaleOfTheDeep, newFlat, "2c165d4eca1e4b8d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct{ collected, bond float64 }{})
	icd := s.Key("finaleofthedeep-icd")
	atk := flat.StatMod{Key: s.Key("finaleofthedeep-atk-boost"), Dur: 15 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.09 + r*0.03}
	bond := flat.StatMod{Key: s.Key("finaleofthedeep-bond-flatatk-boost"), Dur: 15 * 60, Hitlag: true, Stat: attributes.ATK, Fn: func() float64 { return st.bond }}
	part, most := 0.018+r*0.006, 112.5+r*37.5
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 10*60, true)
		c.AddStatMod(atk)
		c.AddDebtRatio(0.25)
	})
	s.OnDebt(func(char int, change float64) {
		if char != c.Index {
			return
		}
		if change < 0 {
			st.collected += -change
		}
		if c.Debt() > 0 || st.collected < 0.0001 {
			return
		}
		st.bond = min(most, st.collected*part)
		st.collected = 0
		c.AddStatMod(bond)
	})
	return nil
}
