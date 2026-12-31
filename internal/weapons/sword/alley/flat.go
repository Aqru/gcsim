package alley

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheAlleyFlash, newFlat, "8bd957c66765bb8a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	k, v := s.Key(lockoutKey), 0.09+0.03*float64(c.Refine)
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char == c.Index && d.Amount > 0 && d.External {
			c.AddStatus(k, 300, true)
		}
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("alleyflash"), Dur: -1, Stat: attributes.DmgP, Fn: func() float64 {
		if c.StatusIsActive(k) {
			return 0
		}
		return v
	}})
	return nil
}
