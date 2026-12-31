package crimsonmoonssemblance

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CrimsonMoonsSemblance, newFlat, "b4e88f33daa0df79") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, r := s.Key(icdKey), float64(c.Refine)
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagExtra || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, icdDuration, true)
		c.AddDebtRatio(0.25)
	})
	c.AddStatMod(flat.StatMod{Key: s.Key("crimsonmoonssemblance-bonus"), Dur: -1, Hitlag: true, Stat: attributes.DmgP, Fn: func() float64 {
		v, debt := 0.0, c.Debt()
		if debt > 0 {
			v += 0.08 + 0.04*r
			if debt >= 0.3*c.MaxHP() {
				v += 0.16 + 0.08*r
			}
		}
		return v
	}})
	return nil
}
