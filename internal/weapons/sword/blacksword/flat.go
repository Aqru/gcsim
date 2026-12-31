package blacksword

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheBlackSword, newFlat, "ad1fef5bc58a37ec") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r, icd := float64(c.Refine), s.Key("black-sword-icd")
	dmg, heal := 0.15+0.05*r, 0.5+.1*r
	c.AddAttackMod(s.Key("blacksword"), -1, false, func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagNormal || h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += dmg
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra {
			return
		}
		if s.Active() != c.Index || !h.Crit || c.StatusIsActive(icd) {
			return
		}
		s.Heal(c.Index, s.Active(), heal*h.Stats.TotalATK(), c.Stat(attributes.Heal))
		c.AddStatus(icd, 300, true)
	})
	return nil
}
