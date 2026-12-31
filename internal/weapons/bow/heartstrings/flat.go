package heartstrings

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SilvershowerHeartstrings, newFlat, "36f5a4ffa3c75a93") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	bond, skill, healing, cancel := s.Key(bondKey), s.Key(skillKey), s.Key(healingKey), s.Key(burstCRKeyCancel)
	stacks := func() (n int) {
		for _, k := range [...]flat.Key{skill, bond, healing} {
			if c.StatusIsActive(k) {
				n++
			}
		}
		return n
	}
	per, most := 0.09+r*0.03, 0.03+r*0.01
	c.AddStatMod(flat.StatMod{Key: s.Key("heartstrings"), Dur: -1, Stat: attributes.HPP, Fn: func() float64 {
		n := stacks()
		v := per * float64(n)
		if n >= 3 {
			v += most
		}
		return v
	}})
	prev := flat.Keep(s, new(int))
	update := func() {
		n := stacks()
		if *prev == 3 && n < 3 {
			c.AddStatus(cancel, 4*60, true)
		}
		*prev = n
	}
	over := flat.Fn(func(k int) {
		if !c.StatusIsActive(flat.Key(k)) {
			update()
		}
	})
	add := func(k flat.Key, dur int) {
		c.AddStatus(k, dur, true)
		c.QueueTask(over, int(k), dur+1)
		update()
	}
	common.FlatOnUse(s, c, action.ActionSkill, func() { add(skill, 25*60) })
	s.OnDebt(func(char int, change float64) {
		if char == c.Index && change < 0 {
			add(bond, 25*60)
		}
	})
	s.OnHeal(func(h flat.Healed) {
		if h.Caller == c.Index {
			add(healing, 20*60)
		}
	})
	cr := 0.21 + r*0.07
	c.AddAttackMod(s.Key(burstCRKey), -1, false, func(h *flat.Hit) {
		if common.FlatIsBurst(h) && (stacks() >= 3 || c.StatusIsActive(cancel)) {
			h.Stats[attributes.CR] += cr
		}
	})
	return nil
}
