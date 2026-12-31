package flute

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.TheFlute, newFlat, "8901d12e0f0984e9") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, dur, stacks := s.Key(icdKey), s.Key(durationKey), flat.Keep(s, new(int))
	ai := common.FlatProc(s, c, "Flute Proc", 0.75+0.25*float64(c.Refine), 4)
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
			c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 30, true)
		if !c.StatusIsActive(dur) {
			*stacks = 0
		}
		*stacks++
		c.AddStatus(dur, 1800, true)
		if *stacks == 5 {
			*stacks = 0
			c.DeleteStatus(dur)
			s.QueueAttack(ai, 0, 1)
		}
	})
	return nil
}
