package clashofkings

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.ClashOfKings, newFlat, "fe7a1c09cf2e0a79") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	more, icd := s.Key(chargeExtensionKey), s.Key(buffICDKey)
	atk := flat.StatMod{Key: s.Key(buffKey), Dur: 6 * 60, Hitlag: true, Stat: attributes.ATKP, Val: 0.15 + r*0.05}
	em := flat.StatMod{Key: s.Key(buffKey + "#em"), Dur: 6 * 60, Hitlag: true, Stat: attributes.EM, Val: 75 + r*25}
	s.OnUse(action.ActionSkill, func() {
		if s.Active() != c.Index || c.StatusIsActive(icd) {
			return
		}
		c.AddStatus(icd, 12*60, true)
		c.AddStatus(more, 12*60, true)
		c.AddStatMod(atk)
		c.AddStatMod(em)
	})
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index || h.AttackTag != attacks.AttackTagExtra || !c.StatModIsActive(atk.Key) || !c.StatusIsActive(more) {
			return
		}
		c.DeleteStatus(more)
		c.ExtendStatMod(atk.Key, 6*60)
		c.ExtendStatMod(em.Key, 6*60)
	})
	return nil
}
