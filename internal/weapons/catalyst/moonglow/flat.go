package moonglow

import (
	"github.com/genshinsim/gcsim/pkg/core/action"
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.EverlastingMoonglow, newFlat, "47a7a77fa6a1cbb2") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("moonglow-heal-bonus"), Dur: -1, Stat: attributes.Heal, Val: 0.075 + r*0.025})
	hp, buff, icd := 0.005+r*0.005, s.Key("moonglow-postburst"), s.Key("moonglow-energy-icd")
	s.OnEnemyHit(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagNormal {
			h.FlatDmg += c.MaxHP() * hp
		}
	})
	s.OnUse(action.ActionBurst, func() {
		if s.Active() == c.Index {
			c.AddStatus(buff, 720, true)
		}
	})
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && h.AttackTag == attacks.AttackTagNormal && c.StatusIsActive(buff) && !c.StatusIsActive(icd) {
			c.AddEnergy(0.6)
			c.AddStatus(icd, 6, true)
		}
	})
	return nil
}
