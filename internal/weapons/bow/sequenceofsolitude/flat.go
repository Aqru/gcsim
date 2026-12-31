package sequenceofsolitude

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SequenceOfSolitude, newFlat, "f9ffc3cd85d41187") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, hp, proc := s.Key(icdKey), 0.3+float64(c.Refine)*0.1, common.FlatProc(s, c, "Sequence of Solitude Proc", 0, 3)
	common.FlatOnDamage(s, c, nil, func(*flat.Hit) {
		if !c.StatusIsActive(icd) {
			c.AddStatus(icd, 15*60, true)
			ai := *proc
			ai.FlatDmg = c.MaxHP() * hp
			s.QueueAttack(&ai, 0, 1)
		}
	})
	return nil
}
