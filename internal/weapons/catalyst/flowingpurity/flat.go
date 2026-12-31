package flowingpurity

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FlowingPurity, newFlat, "aaa3a9034563c3e2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	st := flat.Keep(s, &struct{ collected, bond float64 }{})
	icd, dmg, part, most := s.Key("flowingpurity-icd"), 0.06+r*0.02, 0.015+r*0.005, 0.09+r*0.03
	giveDmg := common.FlatAllEle(s, "flowingpurity-eledmg-boost", 15*60, func() float64 { return dmg })
	giveBond := common.FlatAllEle(s, "flowingpurity-bond-eledmg-boost", 15*60, func() float64 { return st.bond })
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 10*60, true)
		giveDmg(c)
		c.AddDebtRatio(0.24)
	})
	s.OnDebt(func(char int, change float64) {
		if char != c.Index {
			return
		}
		if change < 0 {
			st.collected -= change
		}
		if c.Debt() > 0 || st.collected < 0.0001 {
			return
		}
		st.bond = min(most, st.collected/1000*part)
		st.collected = 0
		giveBond(c)
	})
	return nil
}
