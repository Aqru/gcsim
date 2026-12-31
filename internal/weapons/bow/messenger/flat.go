package messenger

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.Messenger, newFlat, "f7a9a276d98fc137") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, ai := s.Key("messenger-icd"), flat.Info{
		ActorIndex:   c.Index,
		Abil:         "Messenger Proc",
		AttackTag:    attacks.AttackTagNone,
		StrikeType:   attacks.StrikeTypePierce,
		Element:      attributes.Physical,
		Durability:   100,
		Mult:         0.75 + float64(c.Refine)*0.25,
		HitWeakPoint: true,
	}
	common.FlatOnDamage(s, c, nil, func(h *flat.Hit) {
		if h.HitWeakPoint && !c.StatusIsActive(icd) {
			c.AddStatus(icd, 10*60, true)
			s.QueueAttack(&ai, 0, 1)
		}
	})
	return nil
}
