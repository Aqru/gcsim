package fangofthemountainking

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.FangOfTheMountainKing, newFlat, "6dad0ca7fa005a88") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	st := flat.Keep(s, &struct {
		at [6]int // when each stack came and which it was, 0 for none
		id [6]int
		n  int
	}{})
	over := flat.Fn(func(id int) {
		for i := range st.id {
			if st.id[i] == id {
				st.id[i] = 0
			}
		}
	})
	favor, per := s.Key(canopyFavorKey), 0.10+float64(c.Refine-1)*0.025
	bonus := func(h *flat.Hit) {
		if !common.FlatIsSkill(h) && !common.FlatIsBurst(h) {
			return
		}
		n := 0
		for _, id := range st.id {
			if id != 0 {
				n++
			}
		}
		h.Stats[attributes.DmgP] += per * float64(n)
	}
	add := func(num int) {
		for range num {
			i := 0
			for j, id := range st.id {
				if id == 0 {
					i = j
					break
				}
				if st.at[j] < st.at[i] {
					i = j
				}
			}
			st.n++
			st.at[i], st.id[i] = s.F, st.n
			c.QueueTask(over, st.n, stackDuration)
		}
		c.AddAttackMod(favor, stackDuration, true, bonus)
	}
	react, skill := s.Key(reactIcdKey), s.Key(skillIcdKey)
	s.OnReact(func(*flat.Hit) {
		if !c.StatusIsActive(react) {
			c.AddStatus(react, 2*60, true)
			add(3)
		}
	}, flat.Burning, flat.Burgeon)
	common.FlatOnDamage(s, c, common.FlatIsSkill, func(*flat.Hit) {
		if !c.StatusIsActive(skill) {
			c.AddStatus(skill, .5*60, false)
			add(1)
		}
	})
	return nil
}
