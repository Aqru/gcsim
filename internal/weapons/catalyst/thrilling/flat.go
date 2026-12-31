package thrilling

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ThrillingTalesOfDragonSlayers, newFlat, "ad4d937359457f2a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd := s.Key(icdKey)
	m := flat.StatMod{Key: s.Key("ttds"), Dur: 600, Hitlag: true, Stat: attributes.ATKP, Val: .18 + float64(c.Refine)*0.06}
	s.OnSwap(func(prev, next int) {
		if next == c.Index && c.StatusDuration(icd) < icdExt {
			c.DeleteStatus(icd)
		}
		if prev != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, icdDur+icdExt, true)
		if x := s.ActiveChar(); !x.StatModIsActive(m.Key) {
			x.AddStatMod(m)
		}
	})
	return nil
}
