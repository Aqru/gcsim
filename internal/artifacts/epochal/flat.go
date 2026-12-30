package epochal

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterSet(keys.EpochalAdvent, newFlat, "b9be8d22480cd8c3") }

func newFlat(s *flat.Sim, c *flat.Char, count int) func() {
	if count >= 2 {
		c.AddStatMod(flat.StatMod{Key: s.Key("epochal-2pc"), Dur: -1, Stat: attributes.ATKP, Val: 0.18})
	}
	if count < 4 {
		return nil
	}
	st := flat.Keep(s, &struct{ spark, src int }{})
	c.AddAttackMod(s.Key("epochal-4pc"), -1, false, func(h *flat.Hit) {
		if h.Element != attributes.Cryo || st.spark == 0 {
			return
		}
		if h.AttackTag.IsStellar() {
			h.Stats[attributes.CR] += 0.4
		} else {
			h.Stats[attributes.CR] += 0.2
		}
	})
	s.OnContribution(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.Element == attributes.Cryo && st.spark != 0 && h.AttackTag.IsStellarReact() {
			h.Stats[attributes.CR] += 0.4
		}
	})
	var tick flat.Fn
	tick = func(src int) {
		if s.Active() != c.Index || st.src != src {
			return
		}
		st.spark--
		if st.spark > 0 {
			c.QueueTask(tick, src, 3*60)
		}
	}
	start := func() {
		st.src++
		c.QueueTask(tick, st.src, 3*60)
	}
	gain := func() {
		if s.Active() != c.Index {
			return
		}
		if st.spark == 0 {
			start()
		}
		st.spark = min(st.spark+1, 2)
	}
	s.OnUse(action.ActionSkill, gain)
	s.OnUse(action.ActionBurst, gain)
	s.OnUse(action.ActionAttack, gain)
	s.OnSwap(func(_, next int) {
		if next == c.Index && st.spark != 0 {
			start()
		}
	})
	return nil
}
