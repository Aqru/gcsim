package sacrificersstaff

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.SacrificersStaff, newFlat, "a6335ef0ef6abacc") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	each := [...]float64{0.06 + 0.02*r, 0.045 + 0.015*r}
	stacks, buff := flat.Keep(s, new(int)), s.Key(buffKey)
	give := s.StatModsFn(buffKey, 6*60, true, []attributes.Stat{attributes.ATKP, attributes.ER}, func(i int) float64 { return each[i] * float64(*stacks) })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || h.AttackTag != attacks.AttackTagElementalArt && h.AttackTag != attacks.AttackTagElementalArtHold {
			return
		}
		if !c.StatModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		give(c)
	})
	return nil
}
