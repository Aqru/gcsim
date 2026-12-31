package bell

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/core/player/shield"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheBell, newFlat, "bc43bfd4372c1a29") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("bell-icd")
	hp, dmg := 0.17+r*0.03, 0.09+r*0.03
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char != c.Index || !d.External || d.Amount <= 0 || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 2700, true)
		s.AddShield(flat.Shield{Type: shield.Bell, Owner: c.Index, Target: c.Index, Ele: attributes.NoElement, HP: hp * c.MaxHP(), Expires: s.F + 600})
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("bell"), Dur: -1, Stat: attributes.DmgP, Fn: func() float64 {
		if s.IsShielded(c.Index) {
			return dmg
		}
		return 0
	}})
	return nil
}
