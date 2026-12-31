package toukaboushigure

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ToukabouShigure, newFlat, "bc658705cbb05aaa") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, debuff, v := s.Key(icdKey), s.Key(debuffKey), 0.12+0.04*float64(c.Refine)
	c.AddAttackMod(s.Key("toukaboushigure"), -1, false, func(h *flat.Hit) {
		if s.EnemyStatusIsActive(debuff) {
			h.Stats[attributes.DmgP] += v
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 15*60, true)
		s.EnemyStatus(debuff, 10*60, true)
	})
	return nil
}
