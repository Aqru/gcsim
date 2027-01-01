package starcallerswatch

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.StarcallersWatch, newFlat, "ffe4d138cb5df74b") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("starcallerswatch-em"), Dur: -1, Stat: attributes.EM, Val: 75.0 + 25.0*r})
	k, icd, on, dmg := s.Key(buffKey), s.Key(ICDKey), s.Key("starcallerswatch"), 0.21+0.07*r
	src := flat.Shared(s, buffKey, func() *int { return new(int) }) // only the latest holder may remove the buff
	end := flat.Fn(func(n int) {
		if *src == n {
			for _, x := range s.Chars {
				x.DeleteAttackMod(k)
			}
		}
	})
	var buff [4]func(h *flat.Hit)
	for i := range s.Chars {
		buff[i] = func(h *flat.Hit) {
			if s.Active() == i {
				h.Stats[attributes.DmgP] += dmg
			}
		}
	}
	s.OnShielded(func(x *flat.Shield) {
		if x.Owner != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, ICDDur, true)
		c.AddStatus(on, buffDur, true)
		*src = s.F
		c.QueueTask(end, s.F, buffDur)
		for i, y := range s.Chars {
			y.AddAttackMod(k, -1, false, buff[i])
		}
	})
	return nil
}
