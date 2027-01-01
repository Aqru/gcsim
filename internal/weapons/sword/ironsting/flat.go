package ironsting

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.IronSting, newFlat, "69723f5334a0e01d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	st := flat.Keep(s, &struct{ n int }{})
	icd, dmg := s.Key(icdKey), 0.045+0.015*float64(c.Refine)
	buff := flat.StatMod{Key: s.Key(buffKey), Dur: 360, Hitlag: true, Stat: attributes.DmgP, Fn: func() float64 { return dmg * float64(st.n) }}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index || h.Element == attributes.Physical || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 60, true)
		if !c.StatModIsActive(buff.Key) {
			st.n = 0
		}
		st.n = min(st.n+1, 2)
		c.AddStatMod(buff)
	})
	return nil
}
