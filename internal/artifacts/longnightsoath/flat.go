package longnightsoath

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.LongNightsOath, newFlat, "220b4410a8b849ac") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddAttackMod(s.Key("longnightsoath-2pc"), -1, false, func(h *flat.Hit) {
			if h.AttackTag == attacks.AttackTagPlunge {
				h.Stats[attributes.DmgP] += 0.25
			}
		})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct {
		at, id  [5]int // when a stack came, and its number; 0 is no stack
		last, n int
	}{})
	lose := flat.Fn(func(x int) {
		if i := x & 7; st.id[i] == x>>3 {
			st.id[i] = 0
			st.n--
		}
	})
	add := func() {
		idx := 0
		for i, id := range st.id {
			if id == 0 {
				idx = i
				break
			}
			if st.at[i] < st.at[idx] {
				idx = i
			}
		}
		if st.id[idx] == 0 {
			st.n++
		}
		st.last++
		st.at[idx], st.id[idx] = s.F, st.last
		c.QueueTask(lose, st.last<<3|idx, 6*60)
	}
	icds := map[attacks.AttackTag]flat.Key{}
	for t, x := range attackStackInfo {
		icds[t] = s.Key(x.icdStatus)
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		x, ok := attackStackInfo[h.AttackTag]
		if !ok || c.StatusIsActive(icds[h.AttackTag]) {
			return
		}
		c.AddStatus(icds[h.AttackTag], 1*60, true)
		for range x.stacks {
			add()
		}
	})
	c.AddAttackMod(s.Key("longnightsoath-4pc"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagPlunge {
			h.Stats[attributes.DmgP] += 0.15 * float64(st.n)
		}
	})
	return nil
}
