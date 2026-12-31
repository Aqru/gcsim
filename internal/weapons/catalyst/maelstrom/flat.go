package maelstrom

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.HymnOfTheMaelstrom, newFlat, "b1fa0a91c62debf4") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	buff, more := s.Key(buffKey), s.Key(bonusKey)
	st := flat.Keep(s, &struct {
		at [3]int // when each stack came, 0 for none
		id [3]int
		n  int
	}{})
	count := func() (n float64) {
		for _, x := range st.at {
			if x != 0 {
				n++
			}
		}
		return n
	}
	over := flat.Fn(func(id int) {
		for i := range st.at {
			if st.at[i] != 0 && st.id[i] == id {
				st.at[i] = 0
			}
		}
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("maelstrom-heal-bonus"), Dur: -1, Stat: attributes.Heal, Val: 0.03 + r*0.01})
	per := 0.03 + r*0.01
	hp := flat.StatMod{Key: buff, Dur: stackDur, Hitlag: true, Stat: attributes.HPP, Fn: func() float64 {
		if c.StatusIsActive(more) {
			return per * bonus * count()
		}
		return per * count()
	}}
	s.OnHeal(func(h flat.Healed) {
		if h.Caller != c.Index {
			return
		}
		i := 0
		for j, x := range st.at {
			if x == 0 {
				i = j
				break
			}
			if x < st.at[i] {
				i = j
			}
		}
		st.n++
		st.at[i], st.id[i] = s.F+1, st.n
		c.QueueTask(over, st.n, stackDur)
		c.AddStatMod(hp)
	})
	s.OnReact(func(*flat.Hit) { c.AddStatus(more, 5*60, true) }, flat.Freeze, flat.StellarSwirl)
	return func() {
		scale, most := (0.003+r*0.001)/1000, 0.06+r*0.02
		k := s.Key("maelstrom-atkp-bonus-" + c.Base.Key.String())
		for i, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: k, Dur: -1, Stat: attributes.ATKP, Fn: func() float64 {
				if s.Active() != i || !c.StatModIsActive(buff) {
					return 0
				}
				atk := min(scale*max(c.MaxHP()-40000, 0), most) * count()
				if c.StatusIsActive(more) {
					atk *= bonus
				}
				return atk
			}})
		}
	}
}
