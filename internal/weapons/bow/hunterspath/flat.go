package hunterspath

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.HuntersPath, newFlat, "2ab6979455275e61") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	s.StatMods("hunterspath-dmg-bonus", -1, false, common.AllElements, func(int) float64 { return 0.09 + 0.03*r })(c)
	boost, buff, icd, left := 1.2+0.4*r, s.Key(buffKey), s.Key(icdKey), flat.Keep(s, new(int))
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || !common.FlatIsExtra(h) {
			return
		}
		if !c.StatusIsActive(icd) {
			if s.Active() == c.Index {
				c.AddStatus(buff, 600, true)
				c.AddStatus(icd, 720, true)
				*left = 12
			}
			return
		}
		if !c.StatusIsActive(buff) {
			return
		}
		add := c.Stat(attributes.EM) * boost
		h.FlatDmg += add
		*left--
		if *left <= 0 {
			c.DeleteStatus(buff)
		}
	})
	return nil
}
