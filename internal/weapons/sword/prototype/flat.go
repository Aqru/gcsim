package prototype

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.PrototypeRancour, newFlat, "b20a395f3c29d3ff") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	icd, buff, stacks := s.Key(icdKey), s.Key(buffKey), flat.Keep(s, new(int))
	per := 0.03 + 0.01*float64(c.Refine)
	give := s.StatModsFn(buffKey, 360, true, []attributes.Stat{attributes.ATKP, attributes.DEFP}, func(int) float64 { return per * float64(*stacks) })
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
			c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 18, true)
		if !c.StatModIsActive(buff) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 4)
		give(c)
	})
	return nil
}
