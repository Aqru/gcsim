package dodoco

import (
	"github.com/genshinsim/gcsim/pkg/core/attacks"
	"github.com/genshinsim/gcsim/pkg/core/attributes"
	"github.com/genshinsim/gcsim/pkg/core/keys"
	"github.com/genshinsim/gcsim/pkg/flat"
)

func init() { flat.RegisterWeapon(keys.DodocoTales, newFlat, "ea2557602bed3be3") }

func newFlat(s *flat.Sim, c *flat.Char, _ int) func() {
	r := float64(c.Refine)
	k, dmg := s.Key("dodoco-ca"), .12+r*.04
	atk := flat.StatMod{Key: s.Key("dodoco-atk"), Dur: 360, Hitlag: true, Stat: attributes.ATKP, Val: .06 + r*0.02}
	buff := func(h *flat.Hit) {
		if h.AttackTag == attacks.AttackTagExtra {
			h.Stats[attributes.DmgP] += dmg
		}
	}
	s.OnEnemyDamage(func(h *flat.Hit) {
		if h.ActorIndex != c.Index || s.Active() != c.Index {
			return
		}
		switch h.AttackTag {
		case attacks.AttackTagNormal:
			c.AddAttackMod(k, 360, true, buff)
		case attacks.AttackTagExtra:
			c.AddStatMod(atk)
		}
	})
	return nil
}
