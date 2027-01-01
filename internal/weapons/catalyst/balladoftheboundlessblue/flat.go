package balladoftheboundlessblue

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BalladOfTheBoundlessBlue, newFlat, "ebfd416aa98c679a") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	normal, charged := 0.06+0.02*r, 0.045+0.015*r
	icd, k, stacks := s.Key("ballad-of-the-boundless-blue-icd"), s.Key("ballad-of-the-boundless-blue-dmgp"), flat.Keep(s, new(int))
	buff := func(h *flat.Hit) {
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			h.Stats[attributes.DmgP] += normal * float64(*stacks)
		case attacks.AttackTagExtra:
			h.Stats[attributes.DmgP] += charged * float64(*stacks)
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagNormal && h.AttackTag != attacks.AttackTagExtra ||
			c.StatusIsActive(icd) {
			return
		}
		if !c.AttackModIsActive(k) {
			*stacks = 0
		}
		*stacks = min(*stacks+1, 3)
		c.AddStatus(icd, 0.3*60, true)
		c.AddAttackMod(k, 6*60, true, buff)
	})
	return nil
}
