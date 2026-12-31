package swordofnarzissenkreuz

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SwordOfNarzissenkreuz, newFlat, "077eda2f40133b13") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	c.WeaponParam("arkhe") // changes nothing in gcsim
	if c.Ref.HasArkhe {
		return nil
	}
	k := s.Key(icdKey)
	ai := common.FlatProc(s, c, "Sword of Narzissenkreuz", 1.2+float64(c.Refine)*0.4, 3)
	hit := flat.Fn(func(int) { s.QueueAttack(ai, 0, 0) })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			if !c.StatusIsActive(k) {
				c.AddStatus(k, icd, true)
				c.QueueTask(hit, 0, hitmark)
			}
		}
	})
	return nil
}
