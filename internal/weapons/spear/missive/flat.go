package missive

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.MissiveWindspear, newFlat, "660861b52c21688c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	give := s.StatMods("missive", 10*60, true, []attributes.Stat{attributes.ATKP, attributes.EM}, func(i int) float64 {
		return [...]float64{0.09 + r*0.03, 36 + r*12}[i]
	})
	s.OnReact(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && s.Active() == c.Index {
			give(c)
		}
	}, flat.AnyReaction...)
	return nil
}
