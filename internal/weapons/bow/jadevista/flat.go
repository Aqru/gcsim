package jadevista

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.JadeVista, newFlat, "d0dfcc9881b9f2f6") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	return func() {
		same, different := 0, 0
		for _, x := range s.Chars {
			switch {
			case x == c:
			case x.Base.Element == c.Base.Element:
				same++
			default:
				different++
			}
		}
		give := [...]float64{(48 + float64(c.Refine)*16) * float64(same), (0.09 + float64(c.Refine)*0.03) * float64(different)}
		s.StatMods("jade-vista", -1, false, []attributes.Stat{attributes.EM, attributes.ATKP}, func(i int) float64 { return give[i] })(c)
	}
}
