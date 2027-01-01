package haran

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.HaranGeppakuFutsu, newFlat, "7ae165d07d6acea7") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	base, per := 0.09+r*0.03, 0.15+r*0.05
	common.FlatAllEle(s, "haran-ele-bonus", -1, func() float64 { return base })(c)
	st := flat.Keep(s, &struct{ stacks, used int }{})
	icd, k := s.Key(icdKey), s.Key("ripping-upheaval")
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal {
			h.Stats[attributes.DmgP] += per * float64(st.used)
		}
	}
	s.OnUse(action.ActionSkill, func() {
		switch {
		case s.Active() != c.Index:
			if !c.StatusIsActive(icd) {
				st.stacks = min(st.stacks+1, maxWavespikeStacks)
				c.AddStatus(icd, 18, true)
			}
		case st.stacks > 0:
			st.used, st.stacks = st.stacks, 0
			c.AddAttackMod(k, 480, true, buff)
		}
	})
	return nil
}
