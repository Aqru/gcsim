package swordofdescension

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/catalog"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
	"github.com/genshinsim/gcsim/pkg/model"
)

func init() { flat.RegisterWeapon(keys.SwordOfDescension, newFlat, "a2a152cdcf0806fd") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	if c.WeaponParam("passive") != 1 {
		return nil
	}
	if catalog.CharacterMap[c.Base.Key].Region == model.AssocType_ASSOC_TYPE_MAINACTOR {
		c.AddStatMod(flat.StatMod{Key: s.Key("swordofdescension"), Dur: -1, Stat: attributes.ATK, Val: 66})
	}
	icd, ai := s.Key(icdKey), common.FlatProc(s, c, "Sword of Descension Proc", 2.00, 1.5)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
			c.StatusIsActive(icd) || s.Rand.Float64() < 0.5 || h.Dmg == 0 {
			return
		}
		c.AddStatus(icd, 600, true)
		s.QueueAttack(ai, 0, 1)
	})
	return nil
}
