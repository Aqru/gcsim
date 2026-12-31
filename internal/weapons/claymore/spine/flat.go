package spine

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SerpentSpine, newFlat, "575a12d4bfae7dd3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	st := flat.Keep(s, &struct{ stacks, src int }{stacks: min(c.WeaponParam("stacks"), 5)})
	dmg := 0.05 + float64(c.Refine)*.01
	var check flat.Fn
	check = func(src int) {
		if src != st.src {
			return
		}
		if c.Index == s.Active() && st.stacks < 5 {
			st.stacks++
		}
		c.QueueTask(check, src, 240)
	}
	c.QueueTask(check, st.src, 240)
	icd := s.Key("spine-dmgtaken-icd")
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char != c.Index || !d.External || d.Amount <= 0 || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 60, true)
		delay := 240
		if st.stacks > 0 {
			st.stacks--
		} else {
			delay += 18
		}
		st.src++
		c.QueueTask(check, st.src, delay)
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("spine"), Dur: -1, Stat: attributes.DmgP, Fn: func() float64 {
		return max(float64(st.stacks), 0) * dmg
	}})
	return nil
}
