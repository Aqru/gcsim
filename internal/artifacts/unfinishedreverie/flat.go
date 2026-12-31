package unfinishedreverie

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.UnfinishedReverie, newFlat, "edb1346dc91d6aea") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key(unfinishedreverie2pc), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ last, stacks, fall, rise int }{-1, 5, -1, -1})
	near := s.Target().IsWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 10))
	var check flat.Fn
	check = func(int) {
		if near && s.IsBurning() {
			st.last = s.F
		}
		if s.F-st.last >= 6*60 && s.F >= st.fall && st.stacks > 0 {
			st.stacks--
			st.fall = s.F + icd
		} else if s.F == st.last && s.F >= st.rise && st.stacks < 5 {
			st.stacks++
			st.rise = s.F + icd
		}
		c.QueueTask(check, 0, checkInterval)
	}
	c.QueueTask(check, 0, checkInterval)
	c.AddStatMod(flat.StatMod{Key: s.Key(unfinishedreverie4pc), Dur: -1, Stat: attributes.DmgP, Fn: func() float64 { return 0.1 * float64(st.stacks) }})
	return nil
}
