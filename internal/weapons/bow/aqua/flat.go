package aqua

import (
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/combat"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.AquaSimulacra, newFlat, "0bc93891659b5520") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	c.AddStatMod(flat.StatMod{Key: s.Key("aquasimulacra-hp"), Dur: -1, Stat: attributes.HPP, Val: 0.12 + r*0.04})
	k, dmg := s.Key("aquasimulacra-dmg"), 0.15+r*0.05
	bonus := func(h *flat.Hit) { h.Stats[attributes.DmgP] += dmg }
	near := s.Ref.Combat.EnemiesWithinArea(combat.NewCircleHitOnTarget(s.Player(), nil, 8), nil) != nil
	var check flat.Fn
	check = func(int) {
		if near {
			c.AddAttackMod(k, 72, true, bonus)
		}
		c.QueueTask(check, 0, 30)
	}
	c.QueueTask(check, 0, 30)
	return nil
}
