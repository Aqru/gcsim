package wolf

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.WolfsGravestone, newFlat, "c999e45263369a25") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.AddStatMod(flat.StatMod{Key: s.Key("wolf-flat"), Dur: -1, Stat: attributes.ATKP, Val: 0.15 + 0.05*float64(c.Refine)})
	icd, proc, bonus := s.Key("wolf-gravestone-icd"), s.Key("wolf-proc"), 0.3+0.1*float64(c.Refine)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || s.EnemyHPRatio() > 0.3 || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 1800, true)
		for _, x := range s.Chars {
			x.AddStatMod(flat.StatMod{Key: proc, Dur: 720, Hitlag: true, Stat: attributes.ATKP, Val: bonus})
		}
	})
	return nil
}
