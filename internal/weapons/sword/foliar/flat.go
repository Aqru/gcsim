package foliar

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.LightOfFoliarIncision, newFlat, "779ce26cf4266c02") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("foliar-crit-rate"), Dur: -1, Stat: attributes.CR, Val: 0.03 + r*0.01})
	buff, icd, em, left := s.Key(buffKey), s.Key(icdKey), 0.9+0.3*r, flat.Keep(s, new(int))
	s.OnEnemyHit(func(h *flat.Hit) {
		if s.Active() != c.Index || h.ActorIndex != c.Index ||
			h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		if h.AttackTag == attacks.AttackTagNormal && h.Element != attributes.Physical && !c.StatusIsActive(icd) {
			c.AddStatus(buff, 720, true)
			c.AddStatus(icd, 720, true)
			*left = 28
			return
		}
		if !c.StatusIsActive(buff) {
			return
		}
		h.FlatDmg += c.Stat(attributes.EM) * em
		if *left--; *left <= 0 {
			c.DeleteStatus(buff)
		}
	})
	return nil
}
