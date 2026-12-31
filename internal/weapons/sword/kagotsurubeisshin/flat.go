package kagotsurubeisshin

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.KagotsurubeIsshin, newFlat, "90eb95b9da36335d") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd := s.Key(icdKey)
	atk := flat.StatMod{Key: s.Key("kagotsurube-isshin"), Dur: 480, Hitlag: true, Stat: attributes.ATKP, Val: 0.15}
	ai := common.FlatProc(s, c, "Kagotsurube Isshin Proc", 1.8, 3)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal, attacks.AttackTagExtra, attacks.AttackTagPlunge:
			c.AddStatMod(atk)
			s.QueueAttack(ai, 0, 1)
			c.AddStatus(icd, 480, true)
		}
	})
	return nil
}
