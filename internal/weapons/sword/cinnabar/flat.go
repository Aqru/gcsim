package cinnabar

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.CinnabarSpindle, newFlat, "df9d72c869fae04a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, window, def := s.Key(icdKey), s.Key(durationKey), .3+float64(c.Refine)*.1
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		if !c.StatusIsActive(window) {
			if c.StatusIsActive(icd) {
				return
			}
			c.AddStatus(icd, 1.5*60, false)
			c.AddStatus(window, 0.1*60, false)
		}
		h.FlatDmg += c.TotalDef() * def
	})
	return nil
}
