package perception

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EyeOfPerception, newFlat, "878f39224752b0b2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	icd, bounce, cd := s.Key("perception-icd"), s.Key(bounceKey), (13-c.Refine)*60
	ai := common.FlatProc(s, c, "Eye of Preception Proc", 2.1+r*0.3, 0.6)
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 8), nil) != nil
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra || c.StatusIsActive(icd) {
			return
		}
		if s.Rand.Float64() >= 0.5 {
			return
		}
		c.AddStatus(icd, cd, true)
		// it can't bounce off the only enemy for the next 36 frames, so there is one hit
		if near && !s.EnemyStatusIsActive(bounce) {
			s.EnemyStatus(bounce, 36, true)
			s.QueueAttack(ai, 0, 10)
		}
	})
	return nil
}
