package beacon

import (
	"github.com/genshinsim/gcsim/internal/weapons/common"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.BeaconOfTheReedSea, newFlat, "a722415792c4151c") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	hp := 0.24 + r*.08
	c.AddStatMod(flat.StatMod{Key: s.Key("beacon-of-the-reed-sea-hp"), Dur: -1, Stat: attributes.HPP, Fn: func() float64 {
		if s.IsShielded(c.Index) {
			return 0
		}
		return hp
	}})
	skill := flat.StatMod{Key: s.Key("beacon-of-the-reed-sea-skill"), Dur: 480, Hitlag: true, Stat: attributes.ATKP, Val: .15 + r*.05}
	hurt := skill
	hurt.Key = s.Key("beacon-of-the-reed-sea-damaged")
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex == c.Index && common.FlatIsSkill(h) {
			c.AddStatMod(skill)
		}
	})
	s.OnHPDrain(func(d flat.Drained) {
		if d.Char == c.Index && d.Amount > 0 && d.External {
			c.AddStatMod(hurt)
		}
	})
	return nil
}
